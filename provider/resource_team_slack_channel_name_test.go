package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestResourceTeamSlackChannelNameWarning(t *testing.T) {
	validate := func(channel map[string]interface{}) diag.Diagnostics {
		return resourceTeam().Validate(terraform.NewResourceConfigRaw(map[string]interface{}{
			"name":           "team",
			"slack_channels": []interface{}{channel},
		}))
	}

	if diags := validate(map[string]interface{}{"id": "C1"}); len(diags) != 0 {
		t.Fatalf("expected no diagnostics without name, got %#v", diags)
	}
	diags := validate(map[string]interface{}{"id": "C1", "name": "whatever"})
	if len(diags) != 1 || diags[0].Severity != diag.Warning {
		t.Fatalf("expected one warning with name, got %#v", diags)
	}
}
