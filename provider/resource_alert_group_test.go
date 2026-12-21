package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceAlertGroup(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-alert-group")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertGroupConfig(rName, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_alert_group.tf1", "owner_group_ids.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_alert_group.tf1", "owner_group_ids.0", "rootly_team.tf", "id"),
					resource.TestCheckResourceAttr("rootly_alert_group.tf3", "conditions.0.alert_urgency_ids.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_alert_group.tf3", "conditions.0.alert_urgency_ids.0", "rootly_alert_urgency.tf", "id"),
					resource.TestCheckResourceAttr("rootly_alert_group.tf3", "conditions.0.values.#", "0"),
				),
			},
			{
				Config: testAccResourceAlertGroupConfig(rName, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_alert_group.tf1", "owner_group_ids.#", "0"),
				),
			},
			{
				Config: testAccResourceAlertGroupConfig(rName, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_alert_group.tf1", "owner_group_ids.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_alert_group.tf1", "owner_group_ids.0", "rootly_team.tf", "id"),
				),
			},
		},
	})
}

func TestAccResourceAlertGroupTargets(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-alert-group-targets")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertGroupTargetsConfig(rName, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_alert_group.tf1", "targets.#", "2"),
				),
			},
			{
				Config: testAccResourceAlertGroupTargetsConfig(rName, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_alert_group.tf1", "targets.#", "1"),
					resource.TestCheckResourceAttrPair("rootly_alert_group.tf1", "targets.0.target_id", "rootly_team.first", "id"),
				),
			},
		},
	})
}

func testAccResourceAlertGroupTargetsConfig(rName string, withSecondTarget bool) string {
	secondTarget := ""
	if withSecondTarget {
		secondTarget = `
	targets {
		target_type = "Group"
		target_id = rootly_team.second.id
	}`
	}

	return fmt.Sprintf(`
resource "rootly_team" "first" {
	name = "%s-first"
}

resource "rootly_team" "second" {
	name = "%s-second"
}

resource "rootly_alert_group" "tf1" {
	name = "%s-1"
	description = "tf"
	targets {
		target_type = "Group"
		target_id = rootly_team.first.id
	}%s
	conditions {
		property_field_type = "payload"
		property_field_name = "monitor_id"
		property_field_condition_type = "matches_existing_alert"
	}
}
`, rName, rName, rName, secondTarget)
}

func testAccResourceAlertGroupConfig(rName string, withOwnerTeam bool) string {
	ownerGroupIds := ""
	if withOwnerTeam {
		ownerGroupIds = "owner_group_ids = [rootly_team.tf.id]"
	}

	return fmt.Sprintf(`
resource "rootly_alert_urgency" "tf" {
	name = "%s-urgency"
	description = "tf"
}

resource "rootly_team" "tf" {
	name = "%s-team"
}

resource "rootly_alert_group" "tf1" {
	name = "%s-1"
	description = "tf"
	%s
	targets {
		target_type = "Group"
		target_id = rootly_team.tf.id
	}
	conditions {
		property_field_type = "payload"
		property_field_name = "monitor_id"
		property_field_condition_type = "matches_existing_alert"
	}
}

resource "rootly_alert_group" "tf2" {
	name = "%s-2"
	description = "tf"
	conditions {
		property_field_type = "attribute"
		property_field_name = "alert_urgency"
		property_field_condition_type = "matches_existing_alert"
		values {
			record_id = rootly_alert_urgency.tf.id
			record_type = "AlertUrgency"
		}
	}
}

resource "rootly_alert_group" "tf3" {
	name = "%s-3"
	description = "tf"
	conditions {
		property_field_type = "attribute"
		property_field_name = "alert_urgency"
		property_field_condition_type = "is_one_of"
		alert_urgency_ids = [rootly_alert_urgency.tf.id]
	}
}
`, rName, rName, rName, ownerGroupIds, rName, rName)
}
