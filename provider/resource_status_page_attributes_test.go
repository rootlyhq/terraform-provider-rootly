package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const statusPageMockID = "status-page-1"

var statusPageMockSamlConfiguration = map[string]interface{}{
	"id":                          "saml-config-1",
	"saml_idp_sso_service_url":    "https://idp.example.com/sso",
	"saml_idp_slo_service_url":    "https://idp.example.com/slo",
	"saml_idp_entity_id":          "https://idp.example.com/entity",
	"saml_name_identifier_format": "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress",
}

type statusPageAPI struct {
	server *httptest.Server
	mu     sync.Mutex
	page   map[string]interface{}
	writes []map[string]interface{}
}

func newStatusPageAPI(t *testing.T) *statusPageAPI {
	t.Helper()
	api := &statusPageAPI{}
	api.server = httptest.NewServer(http.HandlerFunc(api.handle(t)))
	t.Cleanup(api.server.Close)
	return api
}

func statusPageAPIDefaults(title string) map[string]interface{} {
	return map[string]interface{}{
		"title":                          title,
		"slug":                           "acme-status",
		"public":                         false,
		"allow_search_engine_index":      true,
		"allow_email_subscribers":        true,
		"allow_sms_subscribers":          false,
		"allow_rss_atom_feeds":           false,
		"allow_page_subscriptions":       true,
		"allow_incident_subscriptions":   false,
		"show_uptime":                    true,
		"show_uptime_last_days":          90,
		"incident_history_window":        "all",
		"resolved_incident_banner_hours": 1,
		"authentication_method":          "none",
		"saml_configuration_id":          nil,
		"saml_idp_entity_id":             nil,
		"saml_access_rules":              []interface{}{},
		"saml_access_rules_match":        "all",
		"section_order":                  []interface{}{"system_status", "incidents", "maintenance"},
		"service_ids":                    []interface{}{},
		"functionality_ids":              []interface{}{},
		"time_zone":                      "Etc/UTC",
		"enabled":                        false,
		"publication_status":             "draft",
	}
}

func (api *statusPageAPI) seed(attributes map[string]interface{}) {
	api.mu.Lock()
	defer api.mu.Unlock()
	if api.page == nil {
		api.page = statusPageAPIDefaults("Acme Status")
	}
	for key, value := range attributes {
		api.page[key] = value
	}
	applyStatusPageSamlConfiguration(api.page)
}

func (api *statusPageAPI) handle(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		w.Header().Set("Content-Type", "application/vnd.api+json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/status-pages":
			attributes, ok := decodeStatusPageAttributes(t, w, r)
			if !ok {
				return
			}
			page := statusPageAPIDefaults("")
			if message := api.apply(page, attributes, true); message != "" {
				writeStatusPageError(w, message)
				return
			}
			api.page = page
		case r.URL.Path == "/v1/status-pages/"+statusPageMockID:
			if api.page == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			switch r.Method {
			case http.MethodGet:
			case http.MethodPut:
				attributes, ok := decodeStatusPageAttributes(t, w, r)
				if !ok {
					return
				}
				page := make(map[string]interface{}, len(api.page))
				for key, value := range api.page {
					page[key] = value
				}
				if message := api.apply(page, attributes, false); message != "" {
					writeStatusPageError(w, message)
					return
				}
				api.page = page
			case http.MethodDelete:
				api.page = nil
				w.WriteHeader(http.StatusNoContent)
				return
			default:
				t.Errorf("unexpected API request: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
		default:
			t.Errorf("unexpected API request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"id": statusPageMockID, "type": "status_pages", "attributes": api.page,
		}})
	}
}

func decodeStatusPageAttributes(t *testing.T, w http.ResponseWriter, r *http.Request) (map[string]interface{}, bool) {
	var payload struct {
		Data struct {
			Attributes map[string]interface{} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		t.Error(err)
		w.WriteHeader(http.StatusBadRequest)
		return nil, false
	}
	return payload.Data.Attributes, true
}

func writeStatusPageError(w http.ResponseWriter, message string) {
	w.WriteHeader(http.StatusUnprocessableEntity)
	json.NewEncoder(w).Encode(map[string]interface{}{"errors": []interface{}{
		map[string]interface{}{"title": message, "status": "422"},
	}})
}

func (api *statusPageAPI) apply(page, attributes map[string]interface{}, creating bool) string {
	api.writes = append(api.writes, attributes)

	enabled, hasEnabled := attributes["enabled"]
	status, hasStatus := attributes["publication_status"]
	if hasEnabled && hasStatus && enabled != (status == "active") {
		return "Publication status conflicts with enabled"
	}
	if hasStatus && status == "draft" && !creating && page["publication_status"] != "draft" {
		return "Publication status can't return to draft after the page has been published"
	}

	for key, value := range attributes {
		switch key {
		case "saml_access_rules":
			rules := []interface{}{}
			for _, item := range value.([]interface{}) {
				rule := map[string]interface{}{"claim": nil}
				for field, fieldValue := range item.(map[string]interface{}) {
					rule[field] = fieldValue
				}
				rules = append(rules, rule)
			}
			page[key] = rules
		case "saml_idp_entity_id":
			if page["saml_configuration_id"] != nil && value != statusPageMockSamlConfiguration[key] {
				return "SAML settings are managed by the shared SAML configuration"
			}
			page[key] = value
		case "saml_configuration_id":
			if value != statusPageMockSamlConfiguration["id"] {
				return "Saml configuration is not a SAML configuration of this team"
			}
			page[key] = value
		case "publication_status":
			page[key] = value
			page["enabled"] = value == "active"
		case "enabled":
			page[key] = value
			switch {
			case value == true:
				page["publication_status"] = "active"
			case creating || page["publication_status"] == "draft":
				page["publication_status"] = "draft"
			default:
				page["publication_status"] = "unpublished"
			}
		default:
			page[key] = value
		}
	}
	if creating && page["slug"] == "" {
		page["slug"] = "acme-status"
	}

	applyStatusPageSamlConfiguration(page)
	return ""
}

func applyStatusPageSamlConfiguration(page map[string]interface{}) {
	if page["saml_configuration_id"] != statusPageMockSamlConfiguration["id"] {
		return
	}
	for key, value := range statusPageMockSamlConfiguration {
		if key != "id" {
			page[key] = value
		}
	}
}

func (api *statusPageAPI) checkPage(attribute string, want interface{}) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		api.mu.Lock()
		defer api.mu.Unlock()
		if api.page == nil {
			return fmt.Errorf("status page does not exist")
		}
		got := normalizeStatusPageJSON(api.page[attribute])
		if !reflect.DeepEqual(got, normalizeStatusPageJSON(want)) {
			return fmt.Errorf("API %s = %#v, expected %#v", attribute, got, want)
		}
		return nil
	}
}

func (api *statusPageAPI) checkLastWrite(attribute string, want interface{}) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		api.mu.Lock()
		defer api.mu.Unlock()
		if len(api.writes) == 0 {
			return fmt.Errorf("no write requests")
		}
		last := api.writes[len(api.writes)-1]
		got, present := last[attribute]
		if want == nil {
			if present {
				return fmt.Errorf("last write sent %s = %#v, expected it omitted", attribute, got)
			}
			return nil
		}
		if !present || !reflect.DeepEqual(normalizeStatusPageJSON(got), normalizeStatusPageJSON(want)) {
			return fmt.Errorf("last write sent %s = %#v (present: %t), expected %#v", attribute, got, present, want)
		}
		return nil
	}
}

func normalizeStatusPageJSON(value interface{}) interface{} {
	encoded, _ := json.Marshal(value)
	var decoded interface{}
	json.Unmarshal(encoded, &decoded)
	return decoded
}

func statusPageMockProvider(host string) string {
	return fmt.Sprintf("provider \"rootly\" {\n  api_host  = %q\n  api_token = \"local-test-token\"\n}\n", host)
}

func statusPageMockConfig(host, body string) string {
	return statusPageMockProvider(host) + "resource \"rootly_status_page\" \"test\" {\n  title = \"Acme Status\"\n" + body + "}\n"
}

const statusPageAllAttributesBody = `
  allow_page_subscriptions       = false
  allow_incident_subscriptions   = true
  incident_history_window        = "last_7_days"
  resolved_incident_banner_hours = 0
  authentication_method          = "saml"
  saml_configuration_id          = "saml-config-1"
  saml_idp_entity_id             = "https://idp.example.com/entity"
  saml_access_rules_match        = "any"
  publication_status             = "%s"

  saml_access_rules {
    claim    = "groups"
    operator = "is_any_of"
    values   = ["sre", "support"]
  }

  saml_access_rules {
    operator = "email_domain_is_any_of"
    values   = ["acme.com", "acme.io"]
  }
`

var statusPageMockRules = []interface{}{
	map[string]interface{}{"claim": "groups", "operator": "is_any_of", "values": []interface{}{"sre", "support"}},
	map[string]interface{}{"claim": nil, "operator": "email_domain_is_any_of", "values": []interface{}{"acme.com", "acme.io"}},
}

func TestStatusPageAttributesApplyWithoutDiff(t *testing.T) {
	api := newStatusPageAPI(t)
	address := "rootly_status_page.test"
	config := func(status string) string {
		return statusPageMockConfig(api.server.URL, fmt.Sprintf(statusPageAllAttributesBody, status))
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: config("draft"),
				Check: resource.ComposeTestCheckFunc(
					api.checkPage("allow_page_subscriptions", false),
					api.checkPage("allow_incident_subscriptions", true),
					api.checkPage("incident_history_window", "last_7_days"),
					api.checkPage("resolved_incident_banner_hours", 0),
					api.checkPage("saml_configuration_id", "saml-config-1"),
					api.checkPage("saml_idp_entity_id", "https://idp.example.com/entity"),
					api.checkPage("saml_access_rules", statusPageMockRules),
					api.checkPage("saml_access_rules_match", "any"),
					api.checkPage("publication_status", "draft"),
					api.checkLastWrite("resolved_incident_banner_hours", 0),
					api.checkLastWrite("enabled", nil),
					resource.TestCheckResourceAttr(address, "allow_page_subscriptions", "false"),
					resource.TestCheckResourceAttr(address, "allow_incident_subscriptions", "true"),
					resource.TestCheckResourceAttr(address, "incident_history_window", "last_7_days"),
					resource.TestCheckResourceAttr(address, "resolved_incident_banner_hours", "0"),
					resource.TestCheckResourceAttr(address, "saml_configuration_id", "saml-config-1"),
					resource.TestCheckResourceAttr(address, "saml_idp_entity_id", "https://idp.example.com/entity"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.#", "2"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.0.claim", "groups"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.0.operator", "is_any_of"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.0.values.#", "2"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.0.values.0", "sre"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.0.values.1", "support"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.1.claim", ""),
					resource.TestCheckResourceAttr(address, "saml_access_rules.1.operator", "email_domain_is_any_of"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.1.values.0", "acme.com"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.1.values.1", "acme.io"),
					resource.TestCheckResourceAttr(address, "saml_access_rules_match", "any"),
					resource.TestCheckResourceAttr(address, "publication_status", "draft"),
					resource.TestCheckResourceAttr(address, "enabled", "false"),
				),
			},
			{Config: config("draft"), PlanOnly: true},
			{
				Config: config("active"),
				Check: resource.ComposeTestCheckFunc(
					api.checkPage("publication_status", "active"),
					api.checkPage("enabled", true),
					api.checkLastWrite("publication_status", "active"),
					api.checkLastWrite("enabled", nil),
					resource.TestCheckResourceAttr(address, "publication_status", "active"),
					resource.TestCheckResourceAttr(address, "enabled", "true"),
				),
			},
			{Config: config("active"), PlanOnly: true},
			{
				Config:      config("draft"),
				ExpectError: regexp.MustCompile(`can't return to draft`),
			},
			{
				Config: config("active"),
				Check: resource.ComposeTestCheckFunc(
					api.checkPage("publication_status", "active"),
					api.checkPage("enabled", true),
				),
			},
		},
	})
}

func TestStatusPageBannerHoursUpdatedToZero(t *testing.T) {
	api := newStatusPageAPI(t)
	config := func(hours int) string {
		return statusPageMockConfig(api.server.URL, fmt.Sprintf("  resolved_incident_banner_hours = %d\n", hours))
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: config(6),
				Check:  api.checkPage("resolved_incident_banner_hours", 6),
			},
			{
				Config: config(0),
				Check: resource.ComposeTestCheckFunc(
					api.checkLastWrite("resolved_incident_banner_hours", 0),
					api.checkPage("resolved_incident_banner_hours", 0),
					resource.TestCheckResourceAttr("rootly_status_page.test", "resolved_incident_banner_hours", "0"),
				),
			},
			{Config: config(0), PlanOnly: true},
		},
	})
}

func TestStatusPageSamlIdpEntityIdClearedToBlank(t *testing.T) {
	api := newStatusPageAPI(t)
	config := func(entityID string) string {
		return statusPageMockConfig(api.server.URL, fmt.Sprintf("  saml_idp_entity_id = %q\n", entityID))
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: config("https://idp.example.com/entity"),
				Check:  api.checkPage("saml_idp_entity_id", "https://idp.example.com/entity"),
			},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					api.checkLastWrite("saml_idp_entity_id", ""),
					api.checkPage("saml_idp_entity_id", ""),
					resource.TestCheckResourceAttr("rootly_status_page.test", "saml_idp_entity_id", ""),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

func TestStatusPageSamlAccessRulesKeepOrder(t *testing.T) {
	api := newStatusPageAPI(t)
	address := "rootly_status_page.test"
	rule := func(claim, operator, values string) string {
		body := "  saml_access_rules {\n"
		if claim != "" {
			body += fmt.Sprintf("    claim = %q\n", claim)
		}
		return body + fmt.Sprintf("    operator = %q\n    values = %s\n  }\n", operator, values)
	}
	config := func(rules ...string) string {
		return statusPageMockConfig(api.server.URL, "  authentication_method = \"saml\"\n"+strings.Join(rules, ""))
	}
	domains := rule("", "email_domain_is_any_of", `["acme.com", "acme.io"]`)
	groups := rule("groups", "is_any_of", `["sre", "support"]`)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: config(groups, domains),
				Check: resource.ComposeTestCheckFunc(
					api.checkLastWrite("saml_access_rules", []interface{}{
						map[string]interface{}{"claim": "groups", "operator": "is_any_of", "values": []interface{}{"sre", "support"}},
						map[string]interface{}{"operator": "email_domain_is_any_of", "values": []interface{}{"acme.com", "acme.io"}},
					}),
					api.checkPage("saml_access_rules", statusPageMockRules),
				),
			},
			{Config: config(groups, domains), PlanOnly: true},
			{
				Config: config(domains, groups),
				Check: resource.ComposeTestCheckFunc(
					api.checkPage("saml_access_rules", []interface{}{statusPageMockRules[1], statusPageMockRules[0]}),
					resource.TestCheckResourceAttr(address, "saml_access_rules.0.operator", "email_domain_is_any_of"),
					resource.TestCheckResourceAttr(address, "saml_access_rules.1.claim", "groups"),
				),
			},
			{Config: config(domains, groups), PlanOnly: true},
		},
	})
}

const statusPageExportBody = `resource "rootly_status_page" "public" {
  title                          = "Acme Status"
  slug                           = "acme-status"
  allow_search_engine_index      = true
  allow_email_subscribers        = true
  allow_sms_subscribers          = false
  allow_rss_atom_feeds           = false
  allow_page_subscriptions       = true
  allow_incident_subscriptions   = false
  show_uptime                    = true
  show_uptime_last_days          = 90
  incident_history_window        = "all"
  resolved_incident_banner_hours = 1
  authentication_method          = "saml"
  saml_configuration_id          = "saml-config-1"
  saml_access_rules_match        = "all"
  section_order                  = ["system_status", "incidents", "maintenance"]
  time_zone                      = "Etc/UTC"
  public                         = false
  publication_status             = "draft"

  saml_access_rules {
    claim    = "groups"
    operator = "is_any_of"
    values   = ["sre", "support"]
  }

  saml_access_rules {
    operator = "email_domain_is_any_of"
    values   = ["acme.com", "acme.io"]
  }
}
`

func TestStatusPageImportedExportPlansWithoutChanges(t *testing.T) {
	api := newStatusPageAPI(t)
	api.seed(map[string]interface{}{
		"authentication_method": "saml",
		"saml_configuration_id": "saml-config-1",
		"saml_access_rules":     statusPageMockRules,
	})
	config := statusPageMockProvider(api.server.URL) + statusPageExportBody

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       "rootly_status_page.public",
				ImportState:        true,
				ImportStateId:      statusPageMockID,
				ImportStatePersist: true,
			},
			{Config: config, PlanOnly: true},
		},
	})
}

func TestStatusPageUpgradeWithoutNewAttributesPlansWithoutChanges(t *testing.T) {
	api := newStatusPageAPI(t)
	config := statusPageMockConfig(api.server.URL, "")

	resource.UnitTest(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"rootly": {Source: "rootlyhq/rootly", VersionConstraint: "5.29.1"},
				},
				Config: config,
				Check:  api.checkPage("publication_status", "active"),
			},
			{
				ProviderFactories: providerFactories,
				PreConfig: func() {
					api.seed(map[string]interface{}{
						"allow_page_subscriptions":       false,
						"allow_incident_subscriptions":   true,
						"incident_history_window":        "last_30_days",
						"resolved_incident_banner_hours": 0,
						"saml_idp_entity_id":             "https://idp.example.com/entity",
						"saml_access_rules":              statusPageMockRules,
						"saml_access_rules_match":        "any",
					})
				},
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

func TestStatusPageRejectsInvalidAttributeValues(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		error string
	}{
		{"banner hours above 24", `resolved_incident_banner_hours = 25`, `expected resolved_incident_banner_hours to be in the range \(0 - 24\), got 25`},
		{"banner hours below 0", `resolved_incident_banner_hours = -1`, `expected resolved_incident_banner_hours to be in the range \(0 - 24\), got -1`},
		{"incident history window", `incident_history_window = "last_year"`, `expected incident_history_window to be one of \["all" "last_90_days" "last_30_days" "last_7_days" "none"\], got last_year`},
		{"saml access rules match", `saml_access_rules_match = "some"`, `expected saml_access_rules_match to be one of \["all" "any"\], got some`},
		{"publication status", `publication_status = "archived"`, `expected publication_status to be one of \["draft" "active" "unpublished"\], got archived`},
		{"rule operator", "saml_access_rules {\n    claim    = \"groups\"\n    operator = \"contains\"\n    values   = [\"sre\"]\n  }", `expected saml_access_rules.0.operator to be one of \["is_any_of" "email_domain_is_any_of"\], got contains`},
		{"publication status with enabled", "publication_status = \"active\"\n  enabled            = true", `"publication_status": conflicts with enabled`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{{
					Config:      statusPageMockConfig("http://127.0.0.1:1", "  "+tc.body+"\n"),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(tc.error),
				}},
			})
		})
	}
}
