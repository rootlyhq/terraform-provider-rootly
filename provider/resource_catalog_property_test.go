package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceCatalogProperty(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-catalog-prop")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceCatalogPropertyConfig(rName, "text", false, "Use T0 to T3"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "name", rName),
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "kind", "text"),
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "required", "false"),
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "description", "Use T0 to T3"),
				),
			},
			{
				Config: testAccResourceCatalogPropertyConfig(rName+"-updated", "text", true, "Use T0 to T4"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "name", rName+"-updated"),
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "required", "true"),
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "description", "Use T0 to T4"),
				),
			},
			{
				Config: testAccResourceCatalogPropertyConfig(rName+"-updated", "text", true, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "description", ""),
				),
			},
		},
	})
}

func TestAccResourceCatalogProperty_slackKinds(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-catalog-prop")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceCatalogPropertyConfig(rName, "slack_alias", false, ""),
				Check:  resource.TestCheckResourceAttr("rootly_catalog_property.test", "kind", "slack_alias"),
			},
		},
	})
}

func TestAccResourceCatalogPropertyWithCatalogType(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-catalog-prop")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceCatalogPropertyWithCatalogTypeConfig(rName, "service"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "name", rName),
					resource.TestCheckResourceAttr("rootly_catalog_property.test", "catalog_type", "service"),
				),
			},
		},
	})
}

func testAccResourceCatalogPropertyConfig(name, kind string, required bool, description string) string {
	return fmt.Sprintf(`
resource "rootly_catalog" "test" {
  name = "%s-catalog"
}

resource "rootly_catalog_property" "test" {
  catalog_id  = rootly_catalog.test.id
  name        = "%s"
  kind        = "%s"
  required    = %t
  description = "%s"
}
`, name, name, kind, required, description)
}

func testAccResourceCatalogPropertyWithCatalogTypeConfig(name, catalogType string) string {
	return fmt.Sprintf(`
resource "rootly_catalog_property" "test" {
  name         = "%s"
  catalog_type = "%s"
}
`, name, catalogType)
}
