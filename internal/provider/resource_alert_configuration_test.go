package provider

import (
	"bytes"
	"context"
	"encoding/json"
	supertypes "github.com/orange-cloudavenue/terraform-plugin-framework-supertypes"
	"github.com/rootlyhq/jsonapi"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Live API. Requires a feature that must be enabled on the CI org. It is a singleton per org, so
// it must not run in parallel.
func TestAccResourceAlertConfiguration_Basic(t *testing.T) {
	addr := "rootly_alert_configuration.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "rootly_alert_configuration" "test" {
  default_user_notification_settings = {
    audible_contact_types = ["call", "sms"]
    quiet_contact_types   = ["email"]
  }
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("default_user_notification_settings").AtMapKey("audible_contact_types"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("default_user_notification_settings").AtMapKey("quiet_contact_types"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				ResourceName:      addr,
				ImportState:       true,
				ImportStateId:     "any", // ignored: there is only one alert configuration per organization
				ImportStateVerify: true,
			},
		},
	})
}

// Mock API for an org where the feature is not enabled: default_user_notification_settings is never returned and
// is refused when sent.
func TestAccResourceAlertConfiguration_FeatureNotEnabled(t *testing.T) {
	var mu sync.Mutex
	formSettings := []string{"user", "team"}
	var sentKeys []map[string]json.RawMessage

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/vnd.api+json")

		if r.Method == http.MethodPut {
			var body struct {
				Data struct {
					Attributes map[string]json.RawMessage `json:"attributes"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, ok := body.Data.Attributes["default_user_notification_settings"]; ok {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"errors":[{"title":"Feature Not Enabled","detail":"default_user_notification_settings cannot be set until the related feature is enabled for this team"}]}`))
				return
			}
			sentKeys = append(sentKeys, body.Data.Attributes)
			if v, ok := body.Data.Attributes["manual_paging_form_settings"]; ok {
				_ = json.Unmarshal(v, &formSettings)
			}
		}

		fs, _ := json.Marshal(formSettings)
		_, _ = w.Write([]byte(`{"data":{"id":"abc","type":"alert_configurations","attributes":{"manual_paging_form_settings":` + string(fs) + `,"alert_acknowledgment":{"timeout_enabled":false,"timeout_minutes":30,"retrigger_manual_alerts":false}}}}`))
	}))
	defer srv.Close()
	t.Setenv("ROOTLY_API_URL", srv.URL)
	t.Setenv("ROOTLY_API_TOKEN", "test")

	addr := "rootly_alert_configuration.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Nothing feature-gated in config: applies cleanly and the plan afterwards is empty.
				Config: `resource "rootly_alert_configuration" "test" {
  manual_paging_form_settings = ["user"]
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("id"), knownvalue.StringExact("abc")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("default_user_notification_settings"), knownvalue.Null()),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("manual_paging_urgency_ids"), knownvalue.Null()),
				},
			},
			{
				Config: `resource "rootly_alert_configuration" "test" {
  default_user_notification_settings = {
    audible_contact_types = ["call"]
    quiet_contact_types   = ["email"]
  }
}`,
				ExpectError: regexp.MustCompile(`Feature\s+Not\s+Enabled`),
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	for _, keys := range sentKeys {
		for _, k := range []string{"default_user_notification_settings", "manual_paging_urgency_ids"} {
			if _, ok := keys[k]; ok {
				t.Errorf("unset attribute %q was sent in PUT body", k)
			}
		}
	}
}

func TestAlertConfigurationToApi_EmptyListSentAsEmptyArray(t *testing.T) {
	ctx := context.Background()
	m := AlertConfigurationResourceModel{
		DefaultUserNotificationSettings: supertypes.NewSingleNestedObjectValueOfUnknown[AlertConfigurationResourceDefaultUserNotificationSettingsModel](ctx),
		AlertAcknowledgment:             supertypes.NewSingleNestedObjectValueOfUnknown[AlertConfigurationResourceAlertAcknowledgmentModel](ctx),
		ManualPagingFormSettings:        supertypes.NewListValueOfUnknown[string](ctx),
		ManualPagingUrgencyIds:          supertypes.NewListValueOfSlice(ctx, []string{}),
	}
	data, diags := m.ToApi(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, data); err != nil {
		t.Fatal(err)
	}
	want := `{"data":{"type":"alert_configurations","attributes":{"manual_paging_urgency_ids":[]}}}`
	if got := strings.TrimSpace(buf.String()); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
