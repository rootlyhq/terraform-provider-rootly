package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestAlertsSourceSourceTypeSchema(t *testing.T) {
	t.Parallel()

	sourceTypeSchemas := map[string]*schema.Schema{
		"resource":    resourceAlertsSource().Schema["source_type"],
		"data source": dataSourceAlertsSource().Schema["source_type"],
	}

	for name, sourceType := range sourceTypeSchemas {
		for _, valid := range []string{"cloudflare", "kibana"} {
			_, errs := sourceType.ValidateFunc(valid, "source_type")
			require.Empty(t, errs, "%s should accept source_type %q", name, valid)
		}
	}
}
