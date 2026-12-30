package provider

import (
	"fmt"
	"regexp"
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
					// Not configured, so these come from the API: custom with targets, all_targets without.
					resource.TestCheckResourceAttr("rootly_alert_group.tf1", "alert_routes_type", "custom"),
					resource.TestCheckResourceAttr("rootly_alert_group.tf2", "alert_routes_type", "all_targets"),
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

func TestAccResourceAlertGroup_alertRoutesType(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-alert-group")
	const res = "rootly_alert_group.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertGroupRoutesTypeSwitchConfig(rName, "custom", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "alert_routes_type", "custom"),
					resource.TestCheckResourceAttr(res, "targets.#", "1"),
					resource.TestCheckResourceAttrPair(res, "targets.0.target_id", "rootly_team.test", "id"),
				),
			},
			{
				// Update: the type changes and the targets are removed.
				Config: testAccResourceAlertGroupRoutesTypeSwitchConfig(rName, "all_targets", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "alert_routes_type", "all_targets"),
					resource.TestCheckResourceAttr(res, "targets.#", "0"),
				),
			},
			{
				// Update back: custom needs its targets again.
				Config: testAccResourceAlertGroupRoutesTypeSwitchConfig(rName, "custom", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "alert_routes_type", "custom"),
					resource.TestCheckResourceAttr(res, "targets.#", "1"),
					resource.TestCheckResourceAttrPair(res, "targets.0.target_id", "rootly_team.test", "id"),
				),
			},
		},
	})
}

func testAccResourceAlertGroupRoutesTypeSwitchConfig(rName, routesType string, withTargets bool) string {
	targets := ""
	if withTargets {
		targets = `
	targets {
		target_type = "Group"
		target_id = rootly_team.test.id
	}`
	}

	return fmt.Sprintf(`
resource "rootly_team" "test" {
	name = "%s-team"
}

resource "rootly_alert_group" "test" {
	name = "%s"
	alert_routes_type = "%s"%s
	conditions {
		property_field_type = "payload"
		property_field_name = "monitor_id"
		property_field_condition_type = "matches_existing_alert"
	}
}
`, rName, rName, routesType, targets)
}

func testAccResourceAlertGroupAlertRoutesTypeConfig(rName, routesType string) string {
	return fmt.Sprintf(`
resource "rootly_alert_group" "test" {
	name = "%s"
	alert_routes_type = "%s"
	conditions {
		property_field_type = "payload"
		property_field_name = "monitor_id"
		property_field_condition_type = "matches_existing_alert"
	}
}
`, rName, routesType)
}

func TestAccResourceAlertGroup_alertRoutesTypeValidation(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-alert-group")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "rootly_alert_group" "test" {
	name = "%s"
	alert_routes_type = "all_targets"
	targets {
		target_type = "Group"
		target_id = "00000000-0000-0000-0000-000000000000"
	}
}
`, rName),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`targets` must be empty"),
			},
			{
				Config:      testAccResourceAlertGroupAlertRoutesTypeConfig(rName, "custom"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`targets` must have at least one block"),
			},
		},
	})
}
