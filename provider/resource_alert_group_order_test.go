package provider

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/meta"
)

func TestAlertGroupIdsInEvaluationOrder(t *testing.T) {
	cases := []struct {
		name      string
		ids       []string
		positions map[string]int
		want      []string
	}{
		{
			name:      "sorts by position",
			ids:       []string{"a", "b", "c"},
			positions: map[string]int{"a": 7, "b": 2, "c": 4},
			want:      []string{"b", "c", "a"},
		},
		{
			name:      "puts alert groups without a position last and keeps their order",
			ids:       []string{"x", "a", "y", "b"},
			positions: map[string]int{"a": 3, "b": 1},
			want:      []string{"b", "a", "x", "y"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := alertGroupIdsInEvaluationOrder(tc.ids, tc.positions)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAccResourceAlertGroupOrder(t *testing.T) {
	if os.Getenv("TF_ACC_ALERT_GROUP_RULE_ORDERING") == "" {
		t.Skip("Skipped: needs alert grouping rule ordering on for the test organization. Set TF_ACC_ALERT_GROUP_RULE_ORDERING=1 to run it.")
	}

	rName := acctest.RandomWithPrefix("tf-alert-group-order")
	var lastAlertGroupId string

	resource.UnitTest(t, resource.TestCase{
		IsUnitTest: false,
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"a", "b", "c", "d"}),
				Check:  testAccCheckAlertGroupOrder([]string{"a", "b", "c", "d"}),
			},
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"d", "b", "a", "c"}),
				Check:  testAccCheckAlertGroupOrder([]string{"d", "b", "a", "c"}),
			},
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"b", "d", "a", "c"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertGroupOrder([]string{"b", "d", "a", "c"}),
					testAccStoreResourceId("rootly_alert_group.c", &lastAlertGroupId),
				),
			},
			{
				PreConfig:          func() { testAccMoveAlertGroupToTop(t, lastAlertGroupId) },
				Config:             testAccResourceAlertGroupOrderConfig(rName, []string{"b", "d", "a", "c"}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"b", "d", "a", "c"}),
				Check:  testAccCheckAlertGroupOrder([]string{"b", "d", "a", "c"}),
			},
		},
	})
}

func testAccStoreResourceId(resourceName string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceName)
		}
		*id = rs.Primary.ID

		return nil
	}
}

func testAccMoveAlertGroupToTop(t *testing.T, alertGroupId string) {
	apiHost := os.Getenv("ROOTLY_API_URL")
	if apiHost == "" {
		apiHost = "https://api.rootly.com"
	}

	c, err := client.NewClient(apiHost, os.Getenv("ROOTLY_API_TOKEN"), RootlyUserAgent(meta.GetVersion()))
	if err != nil {
		t.Fatalf("building client: %s", err)
	}

	if _, err := c.UpdateAlertGroup(alertGroupId, &client.AlertGroup{Position: 1}); err != nil {
		t.Fatalf("moving alert group %s to the top outside Terraform: %s", alertGroupId, err)
	}
}

func testAccCheckAlertGroupOrder(order []string) resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 0, len(order))
	for i, name := range order {
		checks = append(checks, resource.TestCheckResourceAttrPair(
			"rootly_alert_group_order.tf", fmt.Sprintf("alert_group_ids.%d", i),
			fmt.Sprintf("rootly_alert_group.%s", name), "id",
		))
	}

	return resource.ComposeTestCheckFunc(checks...)
}

func testAccResourceAlertGroupOrderConfig(rName string, order []string) string {
	var config strings.Builder
	fmt.Fprintf(&config, `
resource "rootly_team" "tf" {
	name = "%s-team"
}
`, rName)

	for _, name := range []string{"a", "b", "c", "d"} {
		fmt.Fprintf(&config, `
resource "rootly_alert_group" "%[1]s" {
	name = "%[2]s-%[1]s"
	description = "tf"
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
`, name, rName)
	}

	references := make([]string, 0, len(order))
	for _, name := range order {
		references = append(references, fmt.Sprintf("rootly_alert_group.%s.id", name))
	}
	fmt.Fprintf(&config, `
resource "rootly_alert_group_order" "tf" {
	alert_group_ids = [%s]
}
`, strings.Join(references, ", "))

	return config.String()
}
