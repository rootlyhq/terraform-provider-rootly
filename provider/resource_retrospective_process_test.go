package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceRetrospectiveProcessSchemaImport(t *testing.T) {
	s := resourceRetrospectiveProcess().Schema

	criteria := s["retrospective_process_matching_criteria"]
	if criteria.Required || !criteria.Optional || !criteria.Computed {
		t.Errorf("matching criteria must be optional+computed, got required=%v optional=%v computed=%v",
			criteria.Required, criteria.Optional, criteria.Computed)
	}

	suppress := s["copy_from"].DiffSuppressFunc
	for _, tc := range []struct {
		id, old, new string
		want         bool
	}{
		{"", "", "starter_template", false},  // create must still send copy_from
		{"id", "", "starter_template", true}, // import
		{"id", "abc", "starter_template", true},
		{"id", "abc", "other", true},
		{"id", "", "other", false},
	} {
		d := resourceRetrospectiveProcess().TestResourceData()
		d.SetId(tc.id)
		if got := suppress("copy_from", tc.old, tc.new, d); got != tc.want {
			t.Errorf("copy_from suppress(id=%q, %q, %q) = %v, want %v", tc.id, tc.old, tc.new, got, tc.want)
		}
	}
}

func TestAccResourceRetrospectiveProcess_noMatchingCriteria(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-retrospective-process")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "rootly_retrospective_process" "test" {
	name = "%s"
}
`, rName),
			},
		},
	})
}
