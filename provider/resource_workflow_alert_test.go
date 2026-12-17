package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceWorkflowAlert_Basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "name", rName),
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "description", ""),
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "enabled", "true"),
				),
			},
			{
				Config: testAccResourceWorkflowAlertUpdateConfig(rName + "-updated"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "name", rName+"-updated"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "description", "test description"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "enabled", "false"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "foo" {
  name = "%s"
	trigger_params {
		triggers = ["alert_created"]
	}
}
`, name)
}

func testAccResourceWorkflowAlertUpdateConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "foo" {
  name       = "%s"
  description = "test description"
  enabled     = false
	trigger_params {
		triggers = ["alert_created"]
	}
}
`, name)
}

func TestAccResourceWorkflowAlert_WithPayloadConditions(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert-pc")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertPayloadConditionsConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "name", rName),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "enabled", "true"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.triggers.0", "alert_created"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.logic", "ALL"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.0.query", "$.commonLabels.namespace"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.0.operator", "IS"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.0.values.0", "production"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.1.query", "$.commonLabels.severity"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.1.operator", "CONTAINS"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.1.values.0", "critical"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.1.values.1", "high"),
				),
			},
			{
				Config: testAccResourceWorkflowAlertPayloadConditionsUpdateConfig(rName + "-updated"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "name", rName+"-updated"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.logic", "ANY"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.0.query", "$.commonLabels.environment"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.0.operator", "IS"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_payload", "trigger_params.0.alert_payload_conditions.0.conditions.0.values.0", "staging"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertPayloadConditionsConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "test_payload" {
  name    = "%s"
  enabled = true

  trigger_params {
    triggers = ["alert_created"]

    alert_payload_conditions {
      logic = "ALL"

      conditions {
        query    = "$.commonLabels.namespace"
        operator = "IS"
        values   = ["production"]
      }

      conditions {
        query    = "$.commonLabels.severity"
        operator = "CONTAINS"
        values   = ["critical", "high"]
      }
    }
  }
}
`, name)
}

func testAccResourceWorkflowAlertPayloadConditionsUpdateConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "test_payload" {
  name    = "%s"
  enabled = true

  trigger_params {
    triggers = ["alert_created"]

    alert_payload_conditions {
      logic = "ANY"

      conditions {
        query    = "$.commonLabels.environment"
        operator = "IS"
        values   = ["staging"]
      }
    }
  }
}
`, name)
}

func TestAccResourceWorkflowAlert_WithRegexpConditions(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert-re")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertRegexpConditionsConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_regexp", "name", rName),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_regexp", "trigger_params.0.alert_payload_conditions.0.conditions.0.query", "$.alertname"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_regexp", "trigger_params.0.alert_payload_conditions.0.conditions.0.operator", "IS"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_regexp", "trigger_params.0.alert_payload_conditions.0.conditions.0.values.0", "^(api|web)-.+"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_regexp", "trigger_params.0.alert_payload_conditions.0.conditions.0.use_regexp", "true"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertRegexpConditionsConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "test_regexp" {
  name    = "%s"
  enabled = true

  trigger_params {
    triggers = ["alert_created"]

    alert_payload_conditions {
      logic = "ALL"

      conditions {
        query      = "$.alertname"
        operator   = "IS"
        values     = ["^(api|web)-.+"]
        use_regexp = true
      }
    }
  }
}
`, name)
}

func TestAccResourceWorkflowAlert_WithAlertSourceIds(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert-src")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertAlertSourceIdsConfig(rName, "IS"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test", "trigger_params.0.alert_condition_source_id", "IS"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test", "trigger_params.0.alert_source_ids.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test", "trigger_params.0.alert_source_ids.0", "rootly_alerts_source.test", "id"),
				),
			},
			{
				Config: testAccResourceWorkflowAlertAlertSourceIdsConfig(rName, "IS NOT"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test", "trigger_params.0.alert_condition_source_id", "IS NOT"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test", "trigger_params.0.alert_source_ids.0", "rootly_alerts_source.test", "id"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertAlertSourceIdsConfig(name, condition string) string {
	return fmt.Sprintf(`
resource "rootly_alerts_source" "test" {
  name        = "%[1]s-source"
  source_type = "generic_webhook"
}

resource "rootly_workflow_alert" "test" {
  name = "%[1]s"

  trigger_params {
    triggers                  = ["alert_created"]
    alert_condition_source_id = "%[2]s"
    alert_source_ids          = [rootly_alerts_source.test.id]
  }
}
`, name, condition)
}

func TestAccResourceWorkflowAlert_WithAlertFieldConditions(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert-afc")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertAlertFieldConditionsConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "name", rName),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.#", "2"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.alert_field_id", "rootly_alert_field.region", "id"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.condition_type", "IS"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.values.#", "2"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.values.0", "us-east-1"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.values.1", "us-west-2"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.1.alert_field_id", "rootly_alert_field.team", "id"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.1.condition_type", "SET"),
				),
			},
			{
				Config: testAccResourceWorkflowAlertAlertFieldConditionsUpdateConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.alert_field_id", "rootly_alert_field.region", "id"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.condition_type", "IS NOT"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.values.#", "1"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_afc", "trigger_params.0.alert_field_conditions.0.values.0", "eu-west-1"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertAlertFieldConditionsConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_alert_field" "region" {
  name = "%[1]s-region"
}

resource "rootly_alert_field" "team" {
  name = "%[1]s-team"
}

resource "rootly_workflow_alert" "test_afc" {
  name    = "%[1]s"
  enabled = true

  trigger_params {
    triggers = ["alert_created"]

    alert_field_conditions {
      alert_field_id = rootly_alert_field.region.id
      condition_type = "IS"
      values         = ["us-east-1", "us-west-2"]
    }

    alert_field_conditions {
      alert_field_id = rootly_alert_field.team.id
      condition_type = "SET"
    }
  }
}
`, name)
}

func testAccResourceWorkflowAlertAlertFieldConditionsUpdateConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_alert_field" "region" {
  name = "%[1]s-region"
}

resource "rootly_alert_field" "team" {
  name = "%[1]s-team"
}

resource "rootly_workflow_alert" "test_afc" {
  name    = "%[1]s"
  enabled = true

  trigger_params {
    triggers = ["alert_created"]

    alert_field_conditions {
      alert_field_id = rootly_alert_field.region.id
      condition_type = "IS NOT"
      values         = ["eu-west-1"]
    }
  }
}
`, name)
}

func TestAccResourceWorkflowAlert_WithGroupAssignmentIds(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert-ga")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertGroupAssignmentIdsConfig(rName, "test_1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_group_assignment", "name", rName),
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_group_assignment", "group_assignment_ids.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test_group_assignment", "group_assignment_ids.0", "rootly_team.test_1", "id"),
				),
			},
			{
				Config: testAccResourceWorkflowAlertGroupAssignmentIdsConfig(rName, "test_2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.test_group_assignment", "group_assignment_ids.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_workflow_alert.test_group_assignment", "group_assignment_ids.0", "rootly_team.test_2", "id"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertGroupAssignmentIdsConfig(name, team string) string {
	return fmt.Sprintf(`
resource "rootly_team" "test_1" {
  name = "%[1]s-team-1"
}

resource "rootly_team" "test_2" {
  name = "%[1]s-team-2"
}

resource "rootly_workflow_alert" "test_group_assignment" {
  name                 = "%[1]s"
  enabled              = false
  group_assignment_ids = [rootly_team.%[2]s.id]

  trigger_params {
    triggers = ["alert_created"]
  }
}
`, name, team)
}

func TestAccResourceWorkflowAlert_FailureNotifications(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-alert-fn")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertFailureNotificationsConfig(rName, "inherit", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "run_once_per_resource", "false"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "failure_notification_mode", "inherit"),
				),
			},
			{
				Config: testAccResourceWorkflowAlertFailureNotificationsConfig(rName, "custom", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "run_once_per_resource", "true"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "failure_notification_mode", "custom"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "failure_notification_channels.#", "1"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "failure_notification_channels.0.id", "C0123456789"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.fn", "failure_notification_channels.0.name", "workflow-failures"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertFailureNotificationsConfig(name, mode string, runOnce bool) string {
	channels := ""
	if mode == "custom" {
		channels = `
  failure_notification_channels {
    id   = "C0123456789"
    name = "workflow-failures"
  }`
	}
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "fn" {
  name                      = "%s"
  run_once_per_resource     = %t
  failure_notification_mode = "%s"%s
  trigger_params {
    triggers = ["alert_created"]
  }
}
`, name, runOnce, mode, channels)
}

// Requires the alert grouping flag and on-call seats on the test org, otherwise the API ignores the condition.
// Set ROOTLY_TEST_ALERT_GROUPING=1 to run it.
func TestAccResourceWorkflowAlert_WithGroupStatus(t *testing.T) {
	if os.Getenv("ROOTLY_TEST_ALERT_GROUPING") == "" {
		t.Skip("ROOTLY_TEST_ALERT_GROUPING not set")
	}
	rName := acctest.RandomWithPrefix("tf-wf-alert")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowAlertGroupStatusConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "trigger_params.0.alert_condition_group_status", "IS NOT"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "trigger_params.0.alert_group_statuses.#", "1"),
					resource.TestCheckResourceAttr("rootly_workflow_alert.foo", "trigger_params.0.alert_group_statuses.0", "member"),
				),
			},
		},
	})
}

func testAccResourceWorkflowAlertGroupStatusConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_workflow_alert" "foo" {
  name = "%s"
  trigger_params {
    triggers                     = ["alert_created"]
    alert_condition_group_status = "IS NOT"
    alert_group_statuses         = ["member"]
  }
}
`, name)
}
