package provider

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/jianyuan/go-utils/ptr"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
	rootly "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
)

func init() {
	resource.AddTestSweepers("rootly_alerts_source", &resource.Sweeper{
		Name: "rootly_alerts_source",
		F: func(region string) error {
			ctx := context.Background()

			params := &rootly.ListAlertsSourcesParams{
				PageNumber: ptr.Ptr(1),
			}

			for {
				httpResp, err := acctest.SharedClient.ListAlertsSourcesWithResponse(ctx, params)
				if err != nil {
					return fmt.Errorf("Error getting alerts sources, got error: %s", err)
				} else if httpResp.StatusCode() != http.StatusOK {
					return fmt.Errorf("Error getting alerts sources, got status code: %d", httpResp.StatusCode())
				} else if httpResp.ApplicationvndApiJSON200 == nil {
					return fmt.Errorf("Error getting alerts sources, got empty response")
				}

				for _, alertSource := range httpResp.ApplicationvndApiJSON200.Data {
					if strings.HasPrefix(alertSource.Attributes.Name, "tf-") {
						httpResp, err := acctest.SharedClient.DeleteAlertsSourceWithResponse(ctx, alertSource.Id)
						if err != nil {
							return fmt.Errorf("Error deleting alerts source: %s", err)
						} else if httpResp.StatusCode() != http.StatusOK {
							return fmt.Errorf("Error deleting alerts source, got status code: %d", httpResp.StatusCode())
						}

						log.Printf("[INFO] Deleted alerts source %s", alertSource.Attributes.Name)
					}
				}

				if httpResp.ApplicationvndApiJSON200.Links.Next == nil {
					break
				}

				params.PageNumber = ptr.Ptr(ptr.Value(params.PageNumber) + 1)
			}

			return nil
		},
	})
}

func TestAccResourceAlertsSource_Basic(t *testing.T) {
	resName := "rootly_alerts_source.test"
	teamName := acctest.RandomWithPrefix("tf-team")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					source_type = "generic_webhook"

					deduplicate_alerts_by_key = true
					deduplication_key_path = "$.id"

					alert_source_urgency_rules_attributes {
						alert_urgency_id = rootly_alert_urgency.test.id
						json_path = "test"
						operator = "is"
						value = "P1"
					}

					sourceable_attributes {
						auto_resolve  = false
						resolve_state = "$.status"
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("name"), knownvalue.StringExact(alertsSourceName)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_urgency_rules_attributes"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"alert_urgency_id": knownvalue.NotNull(),
							"json_path":        knownvalue.StringExact("test"),
							"operator":         knownvalue.StringExact("is"),
							"value":            knownvalue.StringExact("P1"),
						}),
					})),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("sourceable_attributes"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"auto_resolve":  knownvalue.Bool(false),
							"resolve_state": knownvalue.StringExact("$.status"),
						}),
					})),
				},
			},
			// Remove alert_source_urgency_rules_attributes
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName+"-updated", `
					source_type = "generic_webhook"

					sourceable_attributes {
						auto_resolve  = false
						resolve_state = "$.status"
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("name"), knownvalue.StringExact(alertsSourceName+"-updated")),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_urgency_rules_attributes"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("sourceable_attributes"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"auto_resolve":  knownvalue.Bool(false),
							"resolve_state": knownvalue.StringExact("$.status"),
						}),
					})),
				},
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceAlertsSource_WithAlertSourceFieldsAttributes(t *testing.T) {
	resName := "rootly_alerts_source.test"
	teamName := acctest.RandomWithPrefix("tf-team")
	alertFieldName := acctest.RandomWithPrefix("tf-alert-field")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
					resource "rootly_alert_field" "field_1" {
						name = "%[1]s-1"
					}

					resource "rootly_alert_field" "field_2" {
						name = "%[1]s-2"
					}

					resource "rootly_alert_field" "field_3" {
						name = "%[1]s-3"
					}

					resource "rootly_alert_field" "field_4" {
						name = "%[1]s-4"
					}

					resource "rootly_alert_field" "field_5" {
						name = "%[1]s-5"
					}
				`, alertFieldName) + testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_1.id
						template_body = "1"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_2.id
						template_body = "2"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_3.id
						template_body = "3"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_4.id
						template_body = "4"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_5.id
						template_body = "5"
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("name"), knownvalue.StringExact(alertsSourceName)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_fields_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("1")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("2")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("3")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("4")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("5")}),
					})),
				},
			},
			// Add two alert_source_fields_attributes (title and custom), rename one, and swap order to test reordering and updates
			{
				Config: fmt.Sprintf(`
					data "rootly_alert_field" "title_field" {
						kind = "title"
					}

					resource "rootly_alert_field" "field_2" {
						name = "%[1]s-2"
					}

					resource "rootly_alert_field" "field_3" {
						name = "%[1]s-3"
					}

					resource "rootly_alert_field" "field_4" {
						name = "%[1]s-4"
					}

					resource "rootly_alert_field" "field_5" {
						name = "%[1]s-5"
					}

					resource "rootly_alert_field" "field_6" {
						name = "%[1]s-6"
					}
				`, alertFieldName) + testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					alert_source_fields_attributes {
						alert_field_id = data.rootly_alert_field.title_field.id
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_6.id
						template_body = "6"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_5.id
						template_body = "5"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_4.id
						template_body = "4"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_3.id
						template_body = "3"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_2.id
						template_body = "2"
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("name"), knownvalue.StringExact(alertsSourceName)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_fields_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("2")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("3")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("4")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("5")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("6")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("")}), // title field
					})),
				},
			},
		},
	})
}

func TestAccResourceAlertsSource_AlertSourceFieldsAttributesOmitted(t *testing.T) {
	resName := "rootly_alerts_source.test"
	teamName := acctest.RandomWithPrefix("tf-team")
	alertFieldName := acctest.RandomWithPrefix("tf-alert-field")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create alert source with explicit alert_source_fields_attributes
			{
				Config: fmt.Sprintf(`
					resource "rootly_alert_field" "field_1" {
						name = "%[1]s-1"
					}

					resource "rootly_alert_field" "field_2" {
						name = "%[1]s-2"
					}
				`, alertFieldName) + testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_1.id
						template_body = "1"
					}

					alert_source_fields_attributes {
						alert_field_id = rootly_alert_field.field_2.id
						template_body = "2"
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_fields_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("1")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("2")}),
					})),
				},
			},
			// Remove alert_source_fields_attributes from config (omit it entirely)
			// This should still show the custom fields as computed values
			{
				Config: fmt.Sprintf(`
					resource "rootly_alert_field" "field_1" {
						name = "%[1]s-1"
					}

					resource "rootly_alert_field" "field_2" {
						name = "%[1]s-2"
					}
				`, alertFieldName) + testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, ``),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_fields_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("1")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("2")}),
					})),
				},
			},
			// Apply the same config again (another refresh) to verify fields are still present
			// This tests that GetRawConfig properly detects omitted fields vs stored state
			{
				Config: fmt.Sprintf(`
					resource "rootly_alert_field" "field_1" {
						name = "%[1]s-1"
					}

					resource "rootly_alert_field" "field_2" {
						name = "%[1]s-2"
					}
				`, alertFieldName) + testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, ``),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("alert_source_fields_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("1")}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"template_body": knownvalue.StringExact("2")}),
					})),
				},
			},
		},
	})
}

func TestAccResourceAlertsSource_AlertTemplateAttributesErrorWhenAlertFieldsEnabled(t *testing.T) {
	teamName := acctest.RandomWithPrefix("tf-team")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Conflicts with alert_source_fields_attributes
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					source_type = "generic_webhook"

					alert_template_attributes {
						title = "alert title"
						description = "alert description"
						external_url = "https://example.com"
					}

					alert_source_fields_attributes {
						alert_field_id = "alert-field-id"
						template_body = "alert-template-id"
					}
				`),
				ExpectError: regexp.MustCompile(`"alert_source_fields_attributes": conflicts with alert_template_attributes`),
			},
			// alert_template_attributes are now auto-converted to alert_source_fields
			// when alert fields are enabled (backward compatibility), so no error expected
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					source_type = "generic_webhook"

					alert_template_attributes {
						title = "alert title"
						description = "alert description"
						external_url = "https://example.com"
					}
				`),
			},
		},
	})
}

func TestAccResourceAlertsSource_SecretGenerated(t *testing.T) {
	resName := "rootly_alerts_source.test"
	teamName := acctest.RandomWithPrefix("tf-team")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")

	// The default source type is email, which has no secret.
	webhook := `source_type = "generic_webhook"`
	// The secret must survive a skip_secret round trip unchanged.
	sameSecret := statecheck.CompareValue(compare.ValuesSame())

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					secret = "secret"
				`),
				ExpectError: acctest.ExpectLiteralErrors(`Can't configure a value for "secret": its value will be decided automatically based on the result of applying this configuration.`),
			},
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, webhook),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("secret"), knownvalue.StringRegexp(regexp.MustCompile(`^.+$`))),
					sameSecret.AddStateValue(resName, tfjsonpath.New("secret")),
				},
			},
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
					skip_secret = true
				`+webhook),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("secret"), knownvalue.StringExact("")),
				},
			},
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, webhook),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("secret"), knownvalue.StringRegexp(regexp.MustCompile(`^.+$`))),
					sameSecret.AddStateValue(resName, tfjsonpath.New("secret")),
				},
			},
		},
	})
}

func TestAccResourceAlertsSource_WithResolutionRulePayloadDedup(t *testing.T) {
	resName := "rootly_alerts_source.test"
	teamName := acctest.RandomWithPrefix("tf-team")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertFieldName := acctest.RandomWithPrefix("tf-alert-field")

	config := fmt.Sprintf(`
		resource "rootly_alert_field" "test" {
			name = "%s"
		}
	`, alertFieldName) + testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `
		source_type = "generic_webhook"

		deduplicate_alerts_by_key = true
		deduplication_key_kind = "payload"
		deduplication_key_path = "$.ticket.key"

		resolution_rule_attributes {
			condition_type = "all"
			identifier_json_path = "$.ticket.key"
			identifier_reference_kind = "payload"

			conditions_attributes {
				field = "$.status"
				operator = "is"
				value = "resolved"
			}
		}
	`)
	configStateChecks := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(resName, tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue(resName, tfjsonpath.New("name"), knownvalue.StringExact(alertsSourceName)),
		statecheck.ExpectKnownValue(resName, tfjsonpath.New("deduplication_key_kind"), knownvalue.StringExact("payload")),
		statecheck.ExpectKnownValue(resName, tfjsonpath.New("deduplication_key_path"), knownvalue.StringExact("$.ticket.key")),
		statecheck.ExpectKnownValue(resName, tfjsonpath.New("resolution_rule_attributes"), knownvalue.ListExact([]knownvalue.Check{
			knownvalue.ObjectPartial(map[string]knownvalue.Check{
				"enabled":                   knownvalue.Bool(true),
				"condition_type":            knownvalue.StringExact("all"),
				"identifier_matchable_type": knownvalue.StringExact(""),
				"identifier_matchable_id":   knownvalue.StringExact(""),
				"identifier_reference_kind": knownvalue.StringExact("payload"),
				"identifier_json_path":      knownvalue.StringExact("$.ticket.key"),
				"identifier_value_regex":    knownvalue.StringExact(""),
				"conditions_attributes": knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectExact(map[string]knownvalue.Check{
						"field":              knownvalue.StringExact("$.status"),
						"operator":           knownvalue.StringExact("is"),
						"value":              knownvalue.StringExact("resolved"),
						"conditionable_type": knownvalue.StringExact(""),
						"conditionable_id":   knownvalue.StringExact(""),
						"kind":               knownvalue.StringExact("payload"),
					}),
				}),
			}),
		})),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            config,
				ConfigStateChecks: configStateChecks,
			},
			// Apply the same config again to verify no perpetual diff
			{
				Config:            config,
				ConfigStateChecks: configStateChecks,
			},
		},
	})
}

func testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, extra string) string {
	return testAccResourceTeamConfig(teamName, "") + testAccResourceAlertUrgencyConfig(alertUrgencyName, alertUrgencyName+" description") + fmt.Sprintf(`
resource "rootly_alerts_source" "test" {
	depends_on = [rootly_alert_urgency.test]

	name            = "%s"
	owner_group_ids = [rootly_team.test.id]

	%s
}
`, alertsSourceName, extra)
}
