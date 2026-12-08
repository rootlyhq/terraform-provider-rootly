package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
)

func TestAccResourceIncident_maintenanceWindow(t *testing.T) {
	addr := "rootly_incident.test"
	name := acctest.RandomWithPrefix("tf-incident")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceIncidentConfig(name, "scheduled_until = \"2035-01-01T02:00:00Z\"", "[rootly_service.a.id]"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("kind"), knownvalue.StringExact("scheduled")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("scheduled_until"), knownvalue.StringExact("2035-01-01T02:00:00Z")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("muted_service_ids"), knownvalue.SetSizeExact(1)),
				},
			},
			{
				Config: testAccResourceIncidentConfig(name, "scheduled_until = \"2035-01-01T03:00:00Z\"", "[rootly_service.a.id, rootly_service.b.id]"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("muted_service_ids"), knownvalue.SetSizeExact(2)),
				},
			},
			{
				ResourceName:      addr,
				ImportState:       true,
				ImportStateVerify: true,
				// The API returns timestamps in the account's offset with milliseconds.
				ImportStateVerifyIgnore: []string{"scheduled_for", "scheduled_until"},
			},
		},
	})
}

func testAccResourceIncidentConfig(name, extra, muted string) string {
	return fmt.Sprintf(`
resource "rootly_service" "a" {
  name = "%[1]s-a"
}

resource "rootly_service" "b" {
  name = "%[1]s-b"
}

resource "rootly_incident" "test" {
  title             = "%[1]s"
  kind              = "scheduled"
  scheduled_for     = "2035-01-01T01:00:00Z"
  %[2]s
  muted_service_ids = %[3]s
}
`, name, extra, muted)
}
