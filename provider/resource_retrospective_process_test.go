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
		old, new string
		want     bool
	}{
		{"", "starter_template", true},
		{"abc", "starter_template", true},
		{"abc", "other", true},
		{"", "other", false},
	} {
		if got := suppress("copy_from", tc.old, tc.new, nil); got != tc.want {
			t.Errorf("copy_from suppress(%q, %q) = %v, want %v", tc.old, tc.new, got, tc.want)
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
