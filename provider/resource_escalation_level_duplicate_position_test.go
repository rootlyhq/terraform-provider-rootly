package provider

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

const escalationLevelsResponse = `{"data":[
 {"id":"self","type":"escalation_levels","attributes":{"escalation_policy_path_id":"p1","position":2}},
 {"id":"dup","type":"escalation_levels","attributes":{"escalation_policy_path_id":"p1","position":2}},
 {"id":"other-pos","type":"escalation_levels","attributes":{"escalation_policy_path_id":"p1","position":3}},
 {"id":"other-path","type":"escalation_levels","attributes":{"escalation_policy_path_id":"p2","position":2}}
]}`

func TestWarnDuplicateEscalationLevelPosition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.Write([]byte(escalationLevelsResponse))
	}))
	defer srv.Close()

	c, err := client.NewClient(srv.URL, "token", "test")
	if err != nil {
		t.Fatal(err)
	}

	newData := func(position int) *schema.ResourceData {
		d := schema.TestResourceDataRaw(t, resourceEscalationLevel().Schema, map[string]interface{}{
			"escalation_policy_id":      "ep1",
			"escalation_policy_path_id": "p1",
			"position":                  position,
		})
		d.SetId("self")
		return d
	}

	diags := warnDuplicateEscalationLevelPosition(c, newData(2))
	if len(diags) != 1 || diags[0].Severity != diag.Warning {
		t.Fatalf("expected one warning, got %#v", diags)
	}
	// Only the same-path, same-position level is reported.
	if d := diags[0].Detail; !strings.Contains(d, "dup") || strings.Contains(d, "other-") {
		t.Fatalf("unexpected detail: %s", d)
	}

	if diags := warnDuplicateEscalationLevelPosition(c, newData(4)); len(diags) != 0 {
		t.Fatalf("expected no warning, got %#v", diags)
	}
}
