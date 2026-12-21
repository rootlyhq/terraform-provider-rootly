package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

func TestAlertsSourceReadAutoResolve(t *testing.T) {
	cases := []struct {
		name       string
		attributes map[string]interface{}
		want       bool
	}{
		{"unset reads as true", map[string]interface{}{"name": "cw", "source_type": "cloud_watch"}, true},
		{"null reads as true", map[string]interface{}{"name": "cw", "source_type": "cloud_watch", "auto_resolve": nil}, true},
		{"false stays false", map[string]interface{}{"name": "cw", "source_type": "cloud_watch", "auto_resolve": false}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/vnd.api+json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"data": map[string]interface{}{"id": "1", "type": "alert_sources", "attributes": tc.attributes},
				})
			}))
			t.Cleanup(server.Close)
			api, err := client.NewClient(server.URL, "test-token", "auto-resolve-test")
			if err != nil {
				t.Fatal(err)
			}

			data := resourceAlertsSource().TestResourceData()
			data.SetId("1")
			if diags := resourceAlertsSourceRead(context.Background(), data, api); diags.HasError() {
				t.Fatal(diags)
			}

			if got := data.Get("auto_resolve").(bool); got != tc.want {
				t.Fatalf("expected auto_resolve %v, got %v", tc.want, got)
			}
		})
	}
}
