package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
	"github.com/rootlyhq/terraform-provider-rootly/v5/meta"
	sdkv2_provider "github.com/rootlyhq/terraform-provider-rootly/v5/provider"
)

func TestResourceRetrospectiveProcessSchemaImport(t *testing.T) {
	r := sdkv2_provider.New(meta.GetVersion())().ResourcesMap["rootly_retrospective_process"]
	s := r.Schema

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
		d := r.TestResourceData()
		d.SetId(tc.id)
		if got := suppress("copy_from", tc.old, tc.new, d); got != tc.want {
			t.Errorf("copy_from suppress(id=%q, %q, %q) = %v, want %v", tc.id, tc.old, tc.new, got, tc.want)
		}
	}
}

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
