package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccResourceAlertRoute(t *testing.T) {
	resName := "rootly_alert_route.test"
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          owning_team_ids = [rootly_team.test_1.id]

          rules {
            name = "High Priority Rule"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_name = "$.severity"
                property_field_type = "payload"
                property_field_values = ["critical"]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "enabled", "true"),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttr(resName, "rules.#", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.name", "High Priority Rule"),
					resource.TestCheckResourceAttr(resName, "rules.0.position", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.fallback_rule", "false"),
				),
			},
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName+"-updated", `
          owning_team_ids = [rootly_team.test_1.id]

          rules {
            name = "Updated High Priority Rule"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "contains"
                property_field_name = "$.title"
                property_field_type = "payload"
                property_field_value = "error"
                alert_urgency_ids = [rootly_alert_urgency.test.id]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName+"-updated"),
					resource.TestCheckResourceAttr(resName, "enabled", "true"),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttr(resName, "rules.#", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.name", "Updated High Priority Rule"),
					resource.TestCheckResourceAttr(resName, "rules.0.position", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.fallback_rule", "false"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_validation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			// Empty rule, can validate
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Empty rule"
            }
          }
        `,
				ExpectError: regexp.MustCompile("Either `fallback_rule` or `condition_groups` must be specified"),
			},
			// Fallback rule, can validate
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Empty rule"
              fallback_rule = true
              condition_groups {
                position = 1
              }
            }
          }
        `,
				ExpectError: regexp.MustCompile("`fallback_rule` and `condition_groups` cannot be specified at the same time"),
			},
			// Unknown rules, cannot validate
			{
				Config: `
          resource "terraform_data" "rules" {
            input = [
              {
                name = "Empty rule"
                condition_groups = [
                  {
                    position = 1
                  }
                ]
              },
              {
                name = "Fallback rule"
                fallback_rule = true
              }
            ]
          }

          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            dynamic "rules" {
              for_each = terraform_data.rules.output
              content {
                name = rules.value.name
                fallback_rule = rules.value.fallback_rule
                dynamic "condition_groups" {
                  for_each = rules.value.condition_groups
                  content {
                    position = condition_groups.value.position
                  }
                }
              }
            }
          }
        `,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			// Unknown rules, cannot validate
			{
				Config: `
          resource "terraform_data" "name" {
            input = "Empty rule"
          }

          resource "terraform_data" "fallback_rule" {
            input = true
          }

          resource "terraform_data" "condition_groups" {
            input = []
          }

          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = terraform_data.name.output
              fallback_rule = terraform_data.fallback_rule.output
              dynamic "condition_groups" {
                for_each = terraform_data.condition_groups.output
                content {
                }
              }
            }
          }
        `,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Static destination with a catalog"
              fallback_rule = true

              destinations {
                target_type  = "EscalationPolicy"
                target_id    = "escalation-policy-id"
                catalog_type = "Service"
              }
            }
          }
        `,
				ExpectError: regexp.MustCompile("`catalog_type`, `catalog_id` and `match_keys` can only be set on a `dynamic`"),
			},
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Dynamic destination with a target"
              fallback_rule = true

              destinations {
                target_type  = "dynamic"
                target_id    = "escalation-policy-id"
                catalog_type = "Service"

                match_keys {
                  property_ref = "builtin:name"
                  source_kind  = "payload"
                  source_ref   = "$.service"
                }
              }
            }
          }
        `,
				ExpectError: regexp.MustCompile("`target_id` can't be set on a `dynamic` destination"),
			},
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Static destination with a fallback"
              fallback_rule = true

              destinations {
                target_type          = "EscalationPolicy"
                target_id            = "escalation-policy-id"
                fallback_target_type = "EscalationPolicy"
                fallback_target_id   = "fallback-escalation-policy-id"
              }
            }
          }
        `,
				ExpectError: regexp.MustCompile("`fallback_target_type` and `fallback_target_id` can only be set on a\\s+`dynamic` destination"),
			},
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Dynamic destination with half a fallback"
              fallback_rule = true

              destinations {
                target_type          = "dynamic"
                catalog_type         = "Service"
                fallback_target_type = "EscalationPolicy"

                match_keys {
                  property_ref = "builtin:name"
                  source_kind  = "payload"
                  source_ref   = "$.service"
                }
              }
            }
          }
        `,
				ExpectError: regexp.MustCompile("`fallback_target_type` and `fallback_target_id` must be set together"),
			},
			{
				Config: `
          resource "rootly_alert_route" "test" {
            name              = "Test Alert Route"
            alerts_source_ids = ["alert-source-id"]

            rules {
              name = "Static catalog entity destination"
              fallback_rule = true

              destinations {
                target_type = "CatalogEntity"
                target_id   = "catalog-entity-id"
              }
            }
          }
        `,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_withMultipleTeams(t *testing.T) {
	resName := "rootly_alert_route.test"
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          owning_team_ids = [rootly_team.test_1.id, rootly_team.test_2.id]
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "enabled", "true"),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttr(resName, "owning_team_ids.#", "2"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_disabled(t *testing.T) {
	resName := "rootly_alert_route.test"
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          enabled = false
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "enabled", "false"),
					resource.TestCheckResourceAttrSet(resName, "id"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_withMultipleRules(t *testing.T) {
	resName := "rootly_alert_route.test"
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          rules {
            name = "Critical Rule"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_name = "$.severity"
                property_field_type = "payload"
                property_field_values = ["critical"]
              }
            }
          }

          rules {
            name = "Warning Rule"
            position = 2
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_2.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_name = "$.severity"
                property_field_type = "payload"
                property_field_values = ["warning"]
              }
            }
          }

          rules {
            position = 3
            fallback_rule = true

            destinations {
              target_type = "Group"
              target_id = rootly_team.test_1.id
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "enabled", "true"),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttr(resName, "rules.#", "3"),
					resource.TestCheckResourceAttr(resName, "rules.0.name", "Critical Rule"),
					resource.TestCheckResourceAttr(resName, "rules.1.name", "Warning Rule"),
					resource.TestCheckResourceAttr(resName, "rules.2.name", "Fallback Rule for "+alertRouteName),
					resource.TestCheckResourceAttr(resName, "rules.2.fallback_rule", "true"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_rulesUpdate(t *testing.T) {
	resName := "rootly_alert_route.test"
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          owning_team_ids = [rootly_team.test_1.id]

          rules {
            name = "Initial Rule"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_name = "$.severity"
                property_field_type = "payload"
                property_field_values = ["critical"]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "rules.#", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.name", "Initial Rule"),
				),
			},
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          owning_team_ids = [rootly_team.test_1.id]

          rules {
            name = "Updated Rule 1"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "contains"
                property_field_name = "$.title"
                property_field_type = "payload"
                property_field_value = "error"
              }
            }
          }

          rules {
            name = "New Rule 2"
            position = 2
            fallback_rule = false

            destinations {
              target_type = "Group"
              target_id = rootly_team.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_name = "$.severity"
                property_field_type = "payload"
                property_field_values = ["warning"]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "rules.#", "2"),
					resource.TestCheckResourceAttr(resName, "rules.0.name", "Updated Rule 1"),
					resource.TestCheckResourceAttr(resName, "rules.1.name", "New Rule 2"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceAlertRoute_conditionTypes(t *testing.T) {
	resName := "rootly_alert_route.test"
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			// Test payload condition
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          rules {
            name = "Payload Condition"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_type = "payload"
                property_field_name = "$.severity"
                property_field_values = ["critical", "high"]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "name", alertRouteName),
					resource.TestCheckResourceAttr(resName, "rules.#", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.property_field_type", "payload"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.property_field_name", "$.severity"),
				),
			},
			// Test attribute condition
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          rules {
            name = "Attribute Condition"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "contains"
                property_field_type = "attribute"
                property_field_name = "summary"
                property_field_value = "error"
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.property_field_type", "attribute"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.property_field_name", "summary"),
				),
			},
			// Test alert_field condition
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          rules {
            name = "Alert Field Condition"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_type = "alert_field"
                conditionable_type = "AlertField"
                conditionable_id = data.rootly_alert_field.title_field.id
                property_field_values = ["Production"]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.property_field_type", "alert_field"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.conditionable_type", "AlertField"),
					resource.TestCheckResourceAttrSet(resName, "rules.0.condition_groups.0.conditions.0.conditionable_id"),
				),
			},
			// Test multiple condition types in one rule
			{
				Config: testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          rules {
            name = "Mixed Conditions"
            position = 1
            fallback_rule = false

            destinations {
              target_type = "EscalationPolicy"
              target_id = rootly_escalation_policy.test_1.id
            }

            condition_groups {
              position = 1

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_type = "payload"
                property_field_name = "$.severity"
                property_field_values = ["critical"]
              }

              conditions {
                property_field_condition_type = "contains"
                property_field_type = "attribute"
                property_field_name = "summary"
                property_field_value = "database"
              }

              conditions {
                property_field_condition_type = "is_one_of"
                property_field_type = "alert_field"
                conditionable_type = "AlertField"
                conditionable_id = data.rootly_alert_field.title_field.id
                property_field_values = ["Production"]
              }
            }
          }
        `),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "rules.#", "1"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.#", "3"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.0.property_field_type", "payload"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.1.property_field_type", "attribute"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.2.property_field_type", "alert_field"),
					resource.TestCheckResourceAttr(resName, "rules.0.condition_groups.0.conditions.2.conditionable_type", "AlertField"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, extra string) string {
	return fmt.Sprintf(`
resource "rootly_team" "test_1" {
  name = "%[1]s"
  description = "%[1]s-description"
}

resource "rootly_team" "test_2" {
  name = "%[2]s"
  description = "%[2]s-description"
}

resource "rootly_escalation_policy" "test_1" {
  name      = "%[3]s"
  group_ids = [rootly_team.test_1.id, rootly_team.test_2.id]
}

resource "rootly_escalation_policy" "test_2" {
  name      = "%[4]s"
  group_ids = [rootly_team.test_1.id, rootly_team.test_2.id]
}

resource "rootly_alert_urgency" "test" {
  name = "%[5]s"
  description = "%[5]s-description"
  position = 1
}

data "rootly_alert_field" "title_field" {
  kind = "title"
}

data "rootly_alert_field" "description_field" {
  kind = "description"
}

data "rootly_alert_field" "source_link_field" {
  kind = "external_url"
}

resource "rootly_alerts_source" "test" {
  name = "%[6]s"
  source_type = "generic_webhook"
  owner_group_ids = [rootly_team.test_1.id, rootly_team.test_2.id]

  alert_source_fields_attributes {
    alert_field_id = data.rootly_alert_field.title_field.id
  }

  alert_source_fields_attributes {
    alert_field_id = data.rootly_alert_field.description_field.id
  }

  alert_source_fields_attributes {
    alert_field_id = data.rootly_alert_field.source_link_field.id
  }

  alert_source_urgency_rules_attributes {
    alert_urgency_id = rootly_alert_urgency.test.id
    json_path = "severity"
    operator = "is"
    value = "critical"
  }

  sourceable_attributes {
    auto_resolve = false
    resolve_state = "$.resolved"
  }
}

resource "rootly_alert_route" "test" {
  name = "%[7]s"
  alerts_source_ids = [rootly_alerts_source.test.id]

  %[8]s
}
`, team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, extra)
}

func TestAccResourceAlertRoute_fallbackRuleServerOwnedFields(t *testing.T) {
	team1Name := acctest.RandomWithPrefix("tf-team-1")
	team2Name := acctest.RandomWithPrefix("tf-team-2")
	escalationPolicy1Name := acctest.RandomWithPrefix("tf-escalation-policy-1")
	escalationPolicy2Name := acctest.RandomWithPrefix("tf-escalation-policy-2")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")
	alertRouteName := acctest.RandomWithPrefix("tf-alert-route")

	config := testAccResourceAlertRouteConfig(team1Name, team2Name, escalationPolicy1Name, escalationPolicy2Name, alertUrgencyName, alertsSourceName, alertRouteName, `
          rules {
            name = "Default Routing Rule"
            position = 5
            fallback_rule = true

            destinations {
              target_type = "Group"
              target_id = rootly_team.test_1.id
            }
          }
        `)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{Config: config, PlanOnly: true, ExpectNonEmptyPlan: false},
		},
	})
}

func TestSuppressFallbackRuleDiff(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAlertRoute().Schema, map[string]interface{}{
		"name":              "route",
		"alerts_source_ids": []interface{}{"a"},
		"rules": []interface{}{
			map[string]interface{}{"name": "Normal", "fallback_rule": false},
			map[string]interface{}{"name": "Default Routing Rule", "fallback_rule": true},
		},
	})
	for k, want := range map[string]bool{
		"rules.0.name": false, "rules.0.position": false,
		"rules.1.name": true, "rules.1.position": true,
	} {
		if got := suppressFallbackRuleDiff(k, "old", "new", d); got != want {
			t.Errorf("%s: got %v, want %v", k, got, want)
		}
	}
}

func TestValidateAlertRouteRulePositions(t *testing.T) {
	null := cty.NullVal(cty.Number)
	unknown := cty.UnknownVal(cty.Number)
	n := cty.NumberIntVal

	for name, tc := range map[string]struct {
		positions []cty.Value
		fallback  int // index of the fallback rule, -1 for none
		wantErrs  int
	}{
		"zero-based":              {[]cty.Value{n(0), n(1)}, -1, 0},
		"gaps":                    {[]cty.Value{n(10), n(20)}, -1, 0},
		"equal":                   {[]cty.Value{n(1), n(1)}, -1, 0},
		"unset":                   {[]cty.Value{null, null}, -1, 0},
		"unknown":                 {[]cty.Value{n(2), unknown}, -1, 0},
		"reversed":                {[]cty.Value{n(2), n(1)}, -1, 1},
		"reversed around unset":   {[]cty.Value{n(2), null, n(1)}, -1, 1},
		"fallback position first": {[]cty.Value{n(5), n(1)}, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			rules := make([]cty.Value, len(tc.positions))
			for i, position := range tc.positions {
				rules[i] = cty.ObjectVal(map[string]cty.Value{
					"position":      position,
					"fallback_rule": cty.BoolVal(i == tc.fallback),
				})
			}
			req := schema.ValidateResourceConfigFuncRequest{
				RawConfig: cty.ObjectVal(map[string]cty.Value{"rules": cty.ListVal(rules)}),
			}
			resp := &schema.ValidateResourceConfigFuncResponse{}
			validateAlertRouteRulePositions(context.Background(), req, resp)
			if len(resp.Diagnostics) != tc.wantErrs {
				t.Fatalf("got %d diagnostics, want %d: %v", len(resp.Diagnostics), tc.wantErrs, resp.Diagnostics)
			}
		})
	}
}

func TestExpandAlertRouteRules_positionAndID(t *testing.T) {
	rules := expandAlertRouteRules([]interface{}{
		map[string]interface{}{"id": "a", "position": 7},
		map[string]interface{}{"id": "b", "position": 3},
	})
	for i, rule := range rules {
		ruleMap := rule.(map[string]interface{})
		if ruleMap["position"] != i+1 {
			t.Errorf("rule %d: got position %v, want %d", i, ruleMap["position"], i+1)
		}
		if _, ok := ruleMap["id"]; ok {
			t.Errorf("rule %d: id must not be sent", i)
		}
	}
}
