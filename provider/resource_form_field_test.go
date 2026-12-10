package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceFormField(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-form-field")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceFormFieldConfig(rName),
			},
		},
	})
}

func testAccResourceFormFieldConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_form_field" "test" {
	kind = "custom"
	name = "%s"
}
`, name)
}

func TestResourceFormFieldValueKindAcceptsAPIValues(t *testing.T) {
	validate := resourceFormField().Schema["value_kind"].ValidateFunc
	for _, v := range []string{"inherit", "group", "service", "functionality", "user", "catalog_entity", "environment", "cause", "incident_type"} {
		if _, errs := validate(v, "value_kind"); len(errs) > 0 {
			t.Errorf("value_kind %q rejected: %v", v, errs)
		}
	}
	if _, errs := validate("bogus", "value_kind"); len(errs) == 0 {
		t.Error("value_kind \"bogus\" should be rejected")
	}
}
