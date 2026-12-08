package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/jianyuan/go-utils/ptr"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
	rootly "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
)

func init() {
	resource.AddTestSweepers("rootly_alert_route", &resource.Sweeper{
		Name: "rootly_alert_route",
		F: func(region string) error {
			ctx := context.Background()

			params := &rootly.ListAlertRoutesParams{
				PageNumber: ptr.Ptr(1),
			}

			for {
				httpResp, err := acctest.SharedClient.ListAlertRoutesWithResponse(ctx, params)
				if err != nil {
					return fmt.Errorf("Error getting alert routes, got error: %s", err)
				} else if httpResp.StatusCode() != http.StatusOK {
					return fmt.Errorf("Error getting alert routes, got status code: %d", httpResp.StatusCode())
				} else if httpResp.ApplicationvndApiJSON200 == nil {
					return fmt.Errorf("Error getting alert routes, got empty response")
				}

				for _, alertRoute := range httpResp.ApplicationvndApiJSON200.Data {
					if strings.HasPrefix(alertRoute.Attributes.Name, "tf-") {
						httpResp, err := acctest.SharedClient.DeleteAlertRouteWithResponse(ctx, alertRoute.Id)
						if err != nil {
							return fmt.Errorf("Error deleting alert route: %s", err)
						} else if httpResp.StatusCode() != http.StatusOK {
							return fmt.Errorf("Error deleting alert route, got status code: %d", httpResp.StatusCode())
						}

						log.Printf("[INFO] Deleted alert route %s", alertRoute.Attributes.Name)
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

// TER-227: removing `property_field_name` from a condition must clear it.
// Rules are recreated on every apply, so a stale value here means the provider
// is re-sending the removed attribute.
func TestAccResourceAlertRoute_RemovePropertyFieldName(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConditionConfig(rName, `
					property_field_type   = "payload"
					property_field_name   = "$.team"
					property_field_values = ["infra"]
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("property_field_type"), knownvalue.StringExact("payload")),
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("property_field_name"), knownvalue.StringExact("$.team")),
				},
				Check: testAccCheckAlertRouteFirstCondition(resName, func(c alertRouteCondition) error {
					if c.PropertyFieldName != "$.team" {
						return fmt.Errorf("expected API property_field_name %q, got %q", "$.team", c.PropertyFieldName)
					}
					return nil
				}),
			},
			// Switch to the alert_field form and drop property_field_name entirely.
			{
				Config: testAccResourceAlertRouteConditionConfig(rName, `
					property_field_type   = "alert_field"
					conditionable_type    = "AlertField"
					conditionable_id      = data.rootly_alert_field.test.id
					property_field_values = ["infra"]
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("property_field_type"), knownvalue.StringExact("alert_field")),
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("conditionable_type"), knownvalue.StringExact("AlertField")),
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("property_field_name"), knownvalue.StringExact("")),
				},
				Check: testAccCheckAlertRouteFirstCondition(resName, func(c alertRouteCondition) error {
					if c.PropertyFieldName != "" {
						return fmt.Errorf("expected API property_field_name to be cleared, got %q", c.PropertyFieldName)
					}
					return nil
				}),
			},
		},
	})
}

// Same shape as TER-227 in the opposite direction: switching from the
// alert_field form back to payload must clear conditionable_type/conditionable_id.
func TestAccResourceAlertRoute_RemoveConditionable(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConditionConfig(rName, `
					property_field_type   = "alert_field"
					conditionable_type    = "AlertField"
					conditionable_id      = data.rootly_alert_field.test.id
					property_field_values = ["infra"]
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("conditionable_type"), knownvalue.StringExact("AlertField")),
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("conditionable_id"), knownvalue.NotNull()),
				},
			},
			// Switch to the payload form and drop conditionable_type/conditionable_id.
			{
				Config: testAccResourceAlertRouteConditionConfig(rName, `
					property_field_type   = "payload"
					property_field_name   = "$.team"
					property_field_values = ["infra"]
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("property_field_type"), knownvalue.StringExact("payload")),
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("conditionable_type"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resName, testAccAlertRouteFirstConditionPath("conditionable_id"), knownvalue.StringExact("")),
				},
				Check: testAccCheckAlertRouteFirstCondition(resName, func(c alertRouteCondition) error {
					if c.ConditionableType != nil {
						return fmt.Errorf("expected API conditionable_type to be cleared, got %q", *c.ConditionableType)
					}
					if c.ConditionableId != nil {
						return fmt.Errorf("expected API conditionable_id to be cleared, got %q", c.ConditionableId.String())
					}
					return nil
				}),
			},
		},
	})
}

func TestAccResourceAlertRoute_DynamicDestinations(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")
	uuidPattern := regexp.MustCompile(`^[0-9a-f-]{36}$`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteRulesConfig(rName, `
					rules {
						name = "Owning catalog entity"

						destinations {
							target_type  = "dynamic"
							catalog_type = "CatalogEntity"
							catalog_id   = rootly_catalog.test.id

							match_keys {
								property_ref = "builtin:name"
								source_kind  = "payload"
								source_ref   = "$.service"
							}
						}

						destinations {
							target_type = "EscalationPolicy"
							target_id   = rootly_escalation_policy.test.id
						}

						condition_groups {
							conditions {
								property_field_condition_type = "is_one_of"
								property_field_type           = "payload"
								property_field_name           = "$.team"
								property_field_values         = ["infra"]
							}
						}
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey("destinations"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"target_type":          knownvalue.StringExact("dynamic"),
							"target_id":            knownvalue.StringExact(""),
							"catalog_type":         knownvalue.StringExact("CatalogEntity"),
							"catalog_id":           knownvalue.StringRegexp(uuidPattern),
							"fallback_target_type": knownvalue.StringExact(""),
							"fallback_target_id":   knownvalue.StringExact(""),
							"match_keys": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"property_ref":      knownvalue.StringExact("builtin:name"),
									"source_kind":       knownvalue.StringExact("payload"),
									"source_ref":        knownvalue.StringExact("$.service"),
									"ignore_case":       knownvalue.Bool(true),
									"ignore_whitespace": knownvalue.Bool(true),
									"strip_prefix":      knownvalue.StringExact(""),
									"strip_suffix":      knownvalue.StringExact(""),
								}),
							}),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"target_type":          knownvalue.StringExact("EscalationPolicy"),
							"target_id":            knownvalue.StringRegexp(uuidPattern),
							"catalog_type":         knownvalue.StringExact(""),
							"catalog_id":           knownvalue.StringExact(""),
							"fallback_target_type": knownvalue.StringExact(""),
							"fallback_target_id":   knownvalue.StringExact(""),
							"match_keys":           knownvalue.ListExact([]knownvalue.Check{}),
						}),
					})),
				},
			},
			{
				Config: testAccResourceAlertRouteRulesConfig(rName, `
					rules {
						name = "Owning service"

						destinations {
							target_type  = "dynamic"
							catalog_type = "Service"

							match_keys {
								property_ref = "builtin:name"
								source_kind  = "attribute"
								source_ref   = "summary"
							}
						}

						condition_groups {
							conditions {
								property_field_condition_type = "is_one_of"
								property_field_type           = "payload"
								property_field_name           = "$.team"
								property_field_values         = ["infra"]
							}
						}
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey("destinations"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"target_type":          knownvalue.StringExact("dynamic"),
							"target_id":            knownvalue.StringExact(""),
							"catalog_type":         knownvalue.StringExact("Service"),
							"catalog_id":           knownvalue.StringExact(""),
							"fallback_target_type": knownvalue.StringExact(""),
							"fallback_target_id":   knownvalue.StringExact(""),
							"match_keys": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"property_ref":      knownvalue.StringExact("builtin:name"),
									"source_kind":       knownvalue.StringExact("attribute"),
									"source_ref":        knownvalue.StringExact("summary"),
									"ignore_case":       knownvalue.Bool(true),
									"ignore_whitespace": knownvalue.Bool(true),
									"strip_prefix":      knownvalue.StringExact(""),
									"strip_suffix":      knownvalue.StringExact(""),
								}),
							}),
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

func TestAccResourceAlertRoute_StaticCatalogEntityDestination(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")
	uuidPattern := regexp.MustCompile(`^[0-9a-f-]{36}$`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteRulesConfig(rName, `
					rules {
						fallback_rule = true

						destinations {
							target_type = "CatalogEntity"
							target_id   = rootly_catalog_entity.test.id
						}
					}
				`) + fmt.Sprintf(`
resource "rootly_catalog_entity" "test" {
	catalog_id           = rootly_catalog.test.id
	name                 = "%[1]s"
	escalation_policy_id = rootly_escalation_policy.test.id
}
`, rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey("destinations"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"target_type":          knownvalue.StringExact("CatalogEntity"),
							"target_id":            knownvalue.StringRegexp(uuidPattern),
							"catalog_type":         knownvalue.StringExact(""),
							"catalog_id":           knownvalue.StringExact(""),
							"fallback_target_type": knownvalue.StringExact(""),
							"fallback_target_id":   knownvalue.StringExact(""),
							"match_keys":           knownvalue.ListExact([]knownvalue.Check{}),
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

func TestAccResourceAlertRoute_NonPaging(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteRulesConfig(rName, `
					rules {
						name       = "Test alerts"
						non_paging = true

						condition_groups {
							conditions {
								property_field_condition_type = "is_one_of"
								property_field_type           = "payload"
								property_field_name           = "$.environment"
								property_field_values         = ["test"]
							}
						}
					}

					rules {
						fallback_rule = true
						non_paging    = true
					}
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey("non_paging"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey("destinations"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(1).AtMapKey("fallback_rule"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(1).AtMapKey("non_paging"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("rules").AtSliceIndex(1).AtMapKey("destinations"), knownvalue.ListExact([]knownvalue.Check{})),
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

func TestAccResourceAlertRoute_UpgradeWithStaticDestinations(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-alert-route")
	config := testAccResourceAlertRouteRulesConfig(rName, `
		rules {
			name = "Infra alerts"

			destinations {
				target_type = "EscalationPolicy"
				target_id   = rootly_escalation_policy.test.id
			}

			condition_groups {
				conditions {
					property_field_condition_type = "is_one_of"
					property_field_type           = "payload"
					property_field_name           = "$.team"
					property_field_values         = ["infra"]
				}
			}
		}

		rules {
			fallback_rule = true

			destinations {
				target_type = "Group"
				target_id   = rootly_team.test.id
			}
		}
	`)

	resource.Test(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"rootly": {
						Source:            "rootlyhq/rootly",
						VersionConstraint: "5.24.0",
					},
				},
				Config: config,
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccResourceAlertRoute_UpdateKeepsUntouchedRules(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")
	ruleIDs := map[string]string{}
	sources := "alerts_source_ids = [rootly_alerts_source.second.id]"
	config := func(paymentsTeam, ruleSources string) string {
		return testAccResourceAlertRouteTwoSourcesConfig(rName, fmt.Sprintf(`
			rules {
				name     = "Owning service"
				position = 1
				%s

				destinations {
					target_type          = "dynamic"
					catalog_type         = "Service"
					fallback_target_type = "EscalationPolicy"
					fallback_target_id   = rootly_escalation_policy.fallback.id

					match_keys {
						property_ref = "builtin:name"
						source_kind  = "payload"
						source_ref   = "$.service"
						ignore_case  = false
						strip_prefix = "svc-"
					}
				}

				condition_groups {
					conditions {
						property_field_condition_type = "is_one_of"
						property_field_type           = "payload"
						property_field_name           = "$.team"
						property_field_values         = ["infra"]
					}
				}
			}

			rules {
				name     = "Payments"
				position = 2

				destinations {
					target_type = "EscalationPolicy"
					target_id   = rootly_escalation_policy.test.id
				}

				condition_groups {
					conditions {
						property_field_condition_type = "is_one_of"
						property_field_type           = "payload"
						property_field_name           = "$.team"
						property_field_values         = ["%s"]
					}
				}
			}
		`, ruleSources, paymentsTeam))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("payments", sources),
				Check:  testAccRecordAlertRouteRuleIDs(resName, ruleIDs),
			},
			{
				Config: config("billing", sources),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertRouteRuleIDsKept(resName, ruleIDs),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.fallback_target_type", "EscalationPolicy"),
					resource.TestCheckResourceAttrPair(resName, "rules.0.destinations.0.fallback_target_id", "rootly_escalation_policy.fallback", "id"),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.match_keys.0.ignore_case", "false"),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.match_keys.0.strip_prefix", "svc-"),
					resource.TestCheckResourceAttrPair(resName, "rules.0.alerts_source_ids.0", "rootly_alerts_source.second", "id"),
					resource.TestCheckResourceAttr(resName, "rules.1.condition_groups.0.conditions.0.property_field_values.0", "billing"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config("billing", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertRouteRuleIDsKept(resName, ruleIDs),
					resource.TestCheckResourceAttr(resName, "rules.0.alerts_source_ids.#", "0"),
				),
			},
		},
	})
}

func TestAccResourceAlertRoute_TwoMatchKeysAndClearedSettings(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")
	ruleIDs := map[string]string{}
	sources := "alerts_source_ids = [rootly_alerts_source.second.id]"
	fallback := `fallback_target_type = "EscalationPolicy"
					fallback_target_id   = rootly_escalation_policy.fallback.id`
	config := func(ruleSources, ruleFallback string) string {
		return testAccResourceAlertRouteTwoSourcesConfig(rName, fmt.Sprintf(`
			rules {
				name     = "Owning service in region"
				position = 1
				%s

				destinations {
					target_type  = "dynamic"
					catalog_type = "Service"
					%s

					match_keys {
						property_ref = "builtin:name"
						source_kind  = "payload"
						source_ref   = "$.service"
					}

					match_keys {
						property_ref = "builtin:external_id"
						source_kind  = "payload"
						source_ref   = "$.region"
					}
				}

				condition_groups {
					conditions {
						property_field_condition_type = "is_one_of"
						property_field_type           = "payload"
						property_field_name           = "$.team"
						property_field_values         = ["infra"]
					}
				}
			}
		`, ruleSources, ruleFallback))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(sources, fallback),
				Check: resource.ComposeTestCheckFunc(
					testAccRecordAlertRouteRuleIDs(resName, ruleIDs),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.match_keys.#", "2"),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.fallback_target_type", "EscalationPolicy"),
					resource.TestCheckResourceAttr(resName, "rules.0.alerts_source_ids.#", "1"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config("", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertRouteRuleIDsKept(resName, ruleIDs),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.match_keys.#", "2"),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.fallback_target_type", ""),
					resource.TestCheckResourceAttr(resName, "rules.0.destinations.0.fallback_target_id", ""),
					resource.TestCheckResourceAttr(resName, "rules.0.alerts_source_ids.#", "0"),
				),
			},
		},
	})
}

func TestAccResourceAlertRoute_ReorderRules(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")
	ruleIDs := map[string]string{}
	config := func(names ...string) string {
		return testAccResourceAlertRouteNamedRulesConfig(rName, true, names...)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("alpha", "beta"),
				Check: resource.ComposeTestCheckFunc(
					testAccRecordAlertRouteRuleIDs(resName, ruleIDs),
					testAccCheckAlertRoutePositions(resName, map[string]int{"alpha": 1, "beta": 2}),
				),
			},
			{
				Config: config("gamma", "alpha", "beta"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertRouteRuleIDsKept(resName, ruleIDs),
					testAccCheckAlertRoutePositions(resName, map[string]int{"gamma": 1, "alpha": 2, "beta": 3}),
				),
			},
			{
				Config: config("beta", "alpha", "gamma"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertRouteRuleIDsKept(resName, ruleIDs),
					testAccCheckAlertRoutePositions(resName, map[string]int{"beta": 1, "alpha": 2, "gamma": 3}),
				),
			},
			{
				Config:   config("beta", "alpha", "gamma"),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_RulesFollowConfigOrder(t *testing.T) {
	resName := "rootly_alert_route.test"
	rName := acctest.RandomWithPrefix("tf-alert-route")
	ruleIDs := map[string]string{}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteNamedRulesConfig(rName, false, "alpha", "beta"),
				Check:  testAccRecordAlertRouteRuleIDs(resName, ruleIDs),
			},
			{
				Config: testAccResourceAlertRouteNamedRulesConfig(rName, false, "alpha", "beta", "gamma"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertRouteRuleIDsKept(resName, ruleIDs),
					testAccCheckAlertRoutePositions(resName, map[string]int{"alpha": 1, "beta": 2, "gamma": 3}),
				),
			},
			{
				Config: testAccResourceAlertRouteNamedRulesConfig(rName, false, "alpha", "delta", "gamma"),
				Check:  testAccCheckAlertRoutePositions(resName, map[string]int{"alpha": 1, "delta": 2, "gamma": 3}),
			},
		},
	})
}

func TestAccResourceAlertRoute_UpgradeWithDynamicDestinations(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-alert-route")
	config := testAccResourceAlertRouteRulesConfig(rName, `
		rules {
			name = "Owning service"

			destinations {
				target_type  = "dynamic"
				catalog_type = "Service"

				match_keys {
					property_ref = "builtin:name"
					source_kind  = "payload"
					source_ref   = "$.service"
				}
			}

			condition_groups {
				conditions {
					property_field_condition_type = "is_one_of"
					property_field_type           = "payload"
					property_field_name           = "$.team"
					property_field_values         = ["infra"]
				}
			}
		}

		rules {
			fallback_rule = true

			destinations {
				target_type = "Group"
				target_id   = rootly_team.test.id
			}
		}
	`)

	resource.Test(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"rootly": {
						Source:            "rootlyhq/rootly",
						VersionConstraint: "5.28.0",
					},
				},
				Config: config,
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func testAccAlertRouteRules(s *terraform.State, resName string) ([]map[string]interface{}, error) {
	rs, ok := s.RootModule().Resources[resName]
	if !ok {
		return nil, fmt.Errorf("not found: %s", resName)
	}

	httpResp, err := acctest.SharedClient.GetAlertRouteWithResponse(context.Background(), rs.Primary.ID, nil)
	if err != nil {
		return nil, fmt.Errorf("Error getting alert route, got error: %s", err)
	} else if httpResp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("Error getting alert route, got status code: %d", httpResp.StatusCode())
	}

	var body struct {
		Data struct {
			Attributes struct {
				Rules []map[string]interface{} `json:"rules"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(httpResp.Body, &body); err != nil {
		return nil, fmt.Errorf("Error decoding alert route: %s", err)
	}
	return body.Data.Attributes.Rules, nil
}

func testAccRecordAlertRouteRuleIDs(resName string, ids map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rules, err := testAccAlertRouteRules(s, resName)
		if err != nil {
			return err
		}
		for _, rule := range rules {
			if rule["fallback_rule"] != true {
				ids[fmt.Sprint(rule["name"])] = fmt.Sprint(rule["id"])
			}
		}
		return nil
	}
}

func testAccCheckAlertRouteRuleIDsKept(resName string, ids map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rules, err := testAccAlertRouteRules(s, resName)
		if err != nil {
			return err
		}
		current := map[string]string{}
		for _, rule := range rules {
			current[fmt.Sprint(rule["name"])] = fmt.Sprint(rule["id"])
		}
		for name, id := range ids {
			if current[name] != id {
				return fmt.Errorf("expected rule %q to keep ID %s, got %q", name, id, current[name])
			}
		}
		return nil
	}
}

func testAccCheckAlertRoutePositions(resName string, positions map[string]int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rules, err := testAccAlertRouteRules(s, resName)
		if err != nil {
			return err
		}
		for _, rule := range rules {
			name := fmt.Sprint(rule["name"])
			want, ok := positions[name]
			if !ok {
				continue
			}
			if got, _ := rule["position"].(float64); int(got) != want {
				return fmt.Errorf("expected rule %q at position %d, got %v", name, want, rule["position"])
			}
		}
		return nil
	}
}

func testAccAlertRouteFirstConditionPath(attr string) tfjsonpath.Path {
	return tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey("condition_groups").AtSliceIndex(0).AtMapKey("conditions").AtSliceIndex(0).AtMapKey(attr)
}

type alertRouteCondition struct {
	PropertyFieldName string
	ConditionableType *rootly.AlertRouteRulesConditionGroupsConditionsConditionableType
	ConditionableId   fmt.Stringer
}

// testAccCheckAlertRouteFirstCondition reads the alert route straight from the
// API, bypassing provider state, and checks the first rule's first condition.
func testAccCheckAlertRouteFirstCondition(resName string, check func(alertRouteCondition) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resName]
		if !ok {
			return fmt.Errorf("not found: %s", resName)
		}

		httpResp, err := acctest.SharedClient.GetAlertRouteWithResponse(context.Background(), rs.Primary.ID, nil)
		if err != nil {
			return fmt.Errorf("Error getting alert route, got error: %s", err)
		} else if httpResp.StatusCode() != http.StatusOK {
			return fmt.Errorf("Error getting alert route, got status code: %d", httpResp.StatusCode())
		} else if httpResp.ApplicationvndApiJSON200 == nil {
			return fmt.Errorf("Error getting alert route, got empty response")
		}

		rules := httpResp.ApplicationvndApiJSON200.Data.Attributes.Rules
		if rules == nil || len(*rules) == 0 || len((*rules)[0].ConditionGroups) == 0 || len((*rules)[0].ConditionGroups[0].Conditions) == 0 {
			return fmt.Errorf("expected alert route %s to have at least one condition", rs.Primary.ID)
		}

		c := (*rules)[0].ConditionGroups[0].Conditions[0]
		cond := alertRouteCondition{
			PropertyFieldName: c.PropertyFieldName,
			ConditionableType: c.ConditionableType,
		}
		if c.ConditionableId != nil {
			cond.ConditionableId = c.ConditionableId
		}
		return check(cond)
	}
}

func testAccResourceAlertRouteConditionConfig(name, condition string) string {
	return testAccResourceTeamConfig(name, "") + testAccResourceAlertUrgencyConfig(name, name+" description") + fmt.Sprintf(`
# Use a built-in alert field: route rule conditions are removed asynchronously,
# so deleting a custom alert field right after the route fails with a 422.
data "rootly_alert_field" "test" {
	kind = "title"
}

resource "rootly_escalation_policy" "test" {
	name      = "%[1]s"
	group_ids = [rootly_team.test.id]
}

resource "rootly_alerts_source" "test" {
	depends_on = [rootly_alert_urgency.test]

	name            = "%[1]s"
	source_type     = "generic_webhook"
	owner_group_ids = [rootly_team.test.id]
}

resource "rootly_alert_route" "test" {
	name              = "%[1]s"
	alerts_source_ids = [rootly_alerts_source.test.id]

	rules {
		name = "%[1]s-rule"

		destinations {
			target_type = "EscalationPolicy"
			target_id   = rootly_escalation_policy.test.id
		}

		condition_groups {
			conditions {
				property_field_condition_type = "is_one_of"
				%[2]s
			}
		}
	}
}
`, name, condition)
}

func testAccResourceAlertRouteRulesConfig(name, rules string) string {
	return testAccResourceTeamConfig(name, "") + testAccResourceAlertUrgencyConfig(name, name+" description") + fmt.Sprintf(`
resource "rootly_catalog" "test" {
	name = "%[1]s"
}

resource "rootly_escalation_policy" "test" {
	name      = "%[1]s"
	group_ids = [rootly_team.test.id]
}

resource "rootly_alerts_source" "test" {
	depends_on = [rootly_alert_urgency.test]

	name            = "%[1]s"
	source_type     = "generic_webhook"
	owner_group_ids = [rootly_team.test.id]
}

resource "rootly_alert_route" "test" {
	name              = "%[1]s"
	alerts_source_ids = [rootly_alerts_source.test.id]

	%[2]s
}
`, name, rules)
}

func testAccResourceAlertRouteTwoSourcesConfig(name, rules string) string {
	return testAccResourceTeamConfig(name, "") + testAccResourceAlertUrgencyConfig(name, name+" description") + fmt.Sprintf(`
resource "rootly_escalation_policy" "test" {
	name      = "%[1]s"
	group_ids = [rootly_team.test.id]
}

resource "rootly_escalation_policy" "fallback" {
	name      = "%[1]s-fallback"
	group_ids = [rootly_team.test.id]
}

resource "rootly_alerts_source" "test" {
	depends_on = [rootly_alert_urgency.test]

	name            = "%[1]s"
	source_type     = "generic_webhook"
	owner_group_ids = [rootly_team.test.id]
}

resource "rootly_alerts_source" "second" {
	depends_on = [rootly_alert_urgency.test]

	name            = "%[1]s-second"
	source_type     = "generic_webhook"
	owner_group_ids = [rootly_team.test.id]
}

resource "rootly_alert_route" "test" {
	name              = "%[1]s"
	alerts_source_ids = [rootly_alerts_source.test.id, rootly_alerts_source.second.id]

	%[2]s
}
`, name, rules)
}

func testAccResourceAlertRouteNamedRulesConfig(name string, withPositions bool, names ...string) string {
	rules := ""
	for i, ruleName := range names {
		position := ""
		if withPositions {
			position = fmt.Sprintf("position = %d", i+1)
		}
		rules += fmt.Sprintf(`
		rules {
			name = "%[1]s"
			%[2]s

			destinations {
				target_type = "EscalationPolicy"
				target_id   = rootly_escalation_policy.test.id
			}

			condition_groups {
				conditions {
					property_field_condition_type = "is_one_of"
					property_field_type           = "payload"
					property_field_name           = "$.team"
					property_field_values         = ["%[1]s"]
				}
			}
		}
		`, ruleName, position)
	}
	return testAccResourceAlertRouteRulesConfig(name, rules+`
		rules {
			fallback_rule = true

			destinations {
				target_type = "Group"
				target_id   = rootly_team.test.id
			}
		}
	`)
}
