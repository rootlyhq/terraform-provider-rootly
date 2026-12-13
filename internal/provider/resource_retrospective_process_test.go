package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
)

func TestAccResourceRetrospectiveProcess_noMatchingCriteria(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-retrospective-process")
	config := fmt.Sprintf(`
resource "rootly_retrospective_process" "test" {
	name = "%s"
}
`, rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
			},
			{
				// Imports through an import block and fails unless the plan is a no-op,
				// e.g. a replacement triggered by copy_from.
				Config:          config,
				ResourceName:    "rootly_retrospective_process.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
			},
		},
	})
}
