package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

const (
	alertGroupTargetsTestS1 = "0a000000-0000-4000-8000-0000000000a1"
	alertGroupTargetsTestS2 = "0a000000-0000-4000-8000-0000000000a2"
	alertGroupTargetsTestS3 = "0a000000-0000-4000-8000-0000000000a3"
)

type alertGroupTargetsAPI struct {
	t      *testing.T
	server *httptest.Server

	mu           sync.Mutex
	requestCount int
	patches      int
	name         string
	apiName      string
	seedOnCreate []string
	lowerCase    bool
	nextRow      int
	created      bool
	targets      []map[string]interface{}
	updateBody   [][]interface{}
}

func newAlertGroupTargetsAPI(t *testing.T, lowerCase bool) *alertGroupTargetsAPI {
	t.Helper()
	mock := &alertGroupTargetsAPI{t: t, lowerCase: lowerCase, name: "targets test", apiName: "targets test"}
	mock.server = httptest.NewServer(http.HandlerFunc(mock.serve))

	return mock
}

func (m *alertGroupTargetsAPI) config(targetIds ...string) string {
	blocks := make([]string, len(targetIds))
	for i, targetId := range targetIds {
		blocks[i] = fmt.Sprintf(" targets {\n  target_type = \"Service\"\n  target_id = %q\n }\n", targetId)
	}

	return m.configWithBlocks(strings.Join(blocks, ""))
}

func (m *alertGroupTargetsAPI) configWithBlocks(blocks string) string {
	return fmt.Sprintf(`provider "rootly" {
 api_host = %q
 api_token = "local-test-token"
}

resource "rootly_alert_group" "test" {
 name = %q
%s}
`, m.server.URL, m.name, blocks)
}

func (m *alertGroupTargetsAPI) serve(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requestCount++

	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v1/alert_groups":
		m.created = true
		m.apply(r)
		for _, targetId := range m.seedOnCreate {
			m.add(map[string]interface{}{"target_type": "Service", "target_id": targetId})
		}
		alertGroupOrderWrite(w, http.StatusCreated, map[string]interface{}{"data": m.alertGroup()})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/alert_groups/rule-1" && m.created:
		alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{"data": m.alertGroup()})
	case r.Method == http.MethodPatch && r.URL.Path == "/v1/alert_groups/rule-1":
		m.apply(r)
		alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{"data": m.alertGroup()})
	case r.Method == http.MethodDelete && r.URL.Path == "/v1/alert_groups/rule-1":
		m.created = false
		w.WriteHeader(http.StatusNoContent)
	default:
		m.t.Errorf("unexpected API request: %s %s", r.Method, r.URL)
		alertGroupOrderWriteError(w, http.StatusNotFound, "Record not found")
	}
}

func (m *alertGroupTargetsAPI) apply(r *http.Request) {
	var body struct {
		Data struct {
			Attributes struct {
				Name    string                    `json:"name"`
				Targets *[]map[string]interface{} `json:"targets"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		m.t.Errorf("decoding %s request: %s", r.Method, err)
		return
	}

	if body.Data.Attributes.Name != "" {
		m.apiName = body.Data.Attributes.Name
	}

	var requested []map[string]interface{}
	if body.Data.Attributes.Targets != nil {
		requested = *body.Data.Attributes.Targets
	}

	if r.Method == http.MethodPatch {
		m.patches++
		if body.Data.Attributes.Targets != nil {
			sent := make([]interface{}, 0, len(requested))
			for _, target := range requested {
				sent = append(sent, target)
			}
			m.updateBody = append(m.updateBody, sent)
		}
	}

	for _, target := range requested {
		if id, ok := target["id"].(string); ok {
			if destroy, _ := target["_destroy"].(bool); destroy {
				m.remove(id)
			}
			continue
		}
		m.add(target)
	}
}

func (m *alertGroupTargetsAPI) remove(id string) {
	kept := make([]map[string]interface{}, 0, len(m.targets))
	for _, target := range m.targets {
		if target["id"] != id {
			kept = append(kept, target)
		}
	}
	m.targets = kept
}

func (m *alertGroupTargetsAPI) add(target map[string]interface{}) {
	targetType, _ := target["target_type"].(string)
	targetId, _ := target["target_id"].(string)
	if m.lowerCase {
		targetId = strings.ToLower(targetId)
	}
	for _, existing := range m.targets {
		if existing["target_type"] == targetType && existing["target_id"] == targetId {
			return
		}
	}

	m.nextRow++
	m.targets = append(m.targets, map[string]interface{}{
		"id":          fmt.Sprintf("row-%d", m.nextRow),
		"target_type": targetType,
		"target_id":   targetId,
	})
}

func (m *alertGroupTargetsAPI) alertGroup() map[string]interface{} {
	targets := make([]interface{}, 0, len(m.targets))
	for _, target := range m.targets {
		targets = append(targets, target)
	}

	return map[string]interface{}{
		"id":   "rule-1",
		"type": "alert_groups",
		"attributes": map[string]interface{}{
			"name":    m.apiName,
			"targets": targets,
		},
	}
}

func (m *alertGroupTargetsAPI) checkUpdates(want ...[]interface{}) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if !reflect.DeepEqual(m.updateBody, want) {
			return fmt.Errorf("update request targets = %v, want %v", m.updateBody, want)
		}

		return nil
	}
}

func (m *alertGroupTargetsAPI) checkApiTargets(want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		got := make([]string, 0, len(m.targets))
		for _, target := range m.targets {
			got = append(got, target["target_id"].(string))
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("targets on the API = %v, want %v", got, want)
		}

		return nil
	}
}

func destroyRequest(id string) map[string]interface{} {
	return map[string]interface{}{"id": id, "_destroy": true}
}

func TestAlertGroupTargetsRemovedWhenDroppedFromConfig(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2 := alertGroupTargetsTestS1, alertGroupTargetsTestS2

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(s1, s2),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates(),
					mock.checkApiTargets(s1, s2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "2"),
				),
			},
			{
				Config: mock.config(s1),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates([]interface{}{
						map[string]interface{}{"target_type": "Service", "target_id": s1},
						destroyRequest("row-2"),
					}),
					mock.checkApiTargets(s1),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "1"),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.0.target_id", s1),
				),
			},
		},
	})
}

func TestAlertGroupTargetsSwapped(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2 := alertGroupTargetsTestS1, alertGroupTargetsTestS2

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: mock.config(s1), Check: mock.checkApiTargets(s1)},
			{
				Config: mock.config(s2),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates([]interface{}{
						map[string]interface{}{"target_type": "Service", "target_id": s2},
						destroyRequest("row-1"),
					}),
					mock.checkApiTargets(s2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "1"),
				),
			},
		},
	})
}

func TestAlertGroupTargetsRemovedFromFrontAndMiddle(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2, s3 := alertGroupTargetsTestS1, alertGroupTargetsTestS2, alertGroupTargetsTestS3

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: mock.config(s1, s2, s3), Check: mock.checkApiTargets(s1, s2, s3)},
			{
				Config: mock.config(s2, s3),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiTargets(s2, s3),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "2"),
				),
			},
			{
				Config: mock.config(s3),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiTargets(s3),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "1"),
				),
			},
		},
	})
}

func TestAlertGroupTargetsMatchedIgnoringCase(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, true)
	defer mock.server.Close()
	s1, s2, s3 := alertGroupTargetsTestS1, alertGroupTargetsTestS2, alertGroupTargetsTestS3
	upper := strings.ToUpper

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:             mock.config(upper(s1), upper(s2)),
				Check:              mock.checkApiTargets(s1, s2),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: mock.config(upper(s1), upper(s3)),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates([]interface{}{
						map[string]interface{}{"target_type": "Service", "target_id": upper(s1)},
						map[string]interface{}{"target_type": "Service", "target_id": upper(s3)},
						destroyRequest("row-2"),
					}),
					mock.checkApiTargets(s1, s3),
				),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAlertGroupTargetsNotRemovedWhenAllBlocksDropped(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2 := alertGroupTargetsTestS1, alertGroupTargetsTestS2

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: mock.config(s1, s2), Check: mock.checkApiTargets(s1, s2)},
			{
				Config: mock.config(),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates(),
					mock.checkApiTargets(s1, s2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "2"),
				),
			},
		},
	})
}

func TestAlertGroupTargetsKeptWhenCreatedWithoutBlocks(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2 := alertGroupTargetsTestS1, alertGroupTargetsTestS2
	mock.seedOnCreate = []string{s1, s2}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates(),
					mock.checkApiTargets(s1, s2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "2"),
				),
			},
		},
	})
}

func (m *alertGroupTargetsAPI) checkNoRequests() resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.requestCount != 0 {
			return fmt.Errorf("API received %d requests, want none", m.requestCount)
		}

		return nil
	}
}

func TestAlertGroupTargetsRejectsDuplicates(t *testing.T) {
	s1, s2 := alertGroupTargetsTestS1, alertGroupTargetsTestS2
	dashless := strings.ReplaceAll(s1, "-", "")

	cases := []struct {
		name      string
		targetIds []string
		wantError string
	}{
		{"same id twice", []string{s1, s2, s1}, "targets lists Service " + s1 + " more than once, at index 0 and 2"},
		{"upper and lower case", []string{s1, strings.ToUpper(s1)}, "targets lists Service " + strings.ToUpper(s1) + " more than once, at index 0 and 1"},
		{"braces and no hyphens", []string{"{" + s1 + "}", dashless}, "more than once, at index 0 and 1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := newAlertGroupTargetsAPI(t, false)
			defer mock.server.Close()

			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{
					{
						Config:      mock.config(tc.targetIds...),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(regexp.QuoteMeta(tc.wantError)),
					},
				},
			})
			if err := mock.checkNoRequests()(nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAlertGroupTargetsAllowsSameIdWithDifferentType(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1 := alertGroupTargetsTestS1

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.configWithBlocks(fmt.Sprintf(" targets {\n  target_type = \"Service\"\n  target_id = %[1]q\n }\n targets {\n  target_type = \"Group\"\n  target_id = %[1]q\n }\n", s1)),
				Check:  mock.checkApiTargets(s1, s1),
			},
		},
	})
}

func TestAlertGroupTargetsSkipsUnknownIds(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.configWithBlocks(` targets {
  target_type = "Service"
  target_id   = terraform_data.a.output
 }
 targets {
  target_type = "Service"
  target_id   = terraform_data.b.output
 }
`) + `
resource "terraform_data" "a" {
 input = "` + alertGroupTargetsTestS1 + `"
}

resource "terraform_data" "b" {
 input = "` + alertGroupTargetsTestS2 + `"
}
`,
				Check: mock.checkApiTargets(alertGroupTargetsTestS1, alertGroupTargetsTestS2),
			},
		},
	})
}

type alertGroupTargetsUpdateServer struct {
	server     *httptest.Server
	getStatus  int
	patchBodys []map[string]interface{}
}

func newAlertGroupTargetsUpdateServer(t *testing.T, getStatus int) *alertGroupTargetsUpdateServer {
	t.Helper()
	s := &alertGroupTargetsUpdateServer{getStatus: getStatus}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if s.getStatus != http.StatusOK {
				alertGroupOrderWriteError(w, s.getStatus, http.StatusText(s.getStatus))
				return
			}
			targets := []interface{}{}
			for i, id := range []string{alertGroupTargetsTestS1, alertGroupTargetsTestS2, alertGroupTargetsTestS3} {
				targets = append(targets, map[string]interface{}{"id": fmt.Sprintf("row-%d", i+1), "target_type": "Service", "target_id": id})
			}
			alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{"data": map[string]interface{}{
				"id": "rule-1", "type": "alert_groups", "attributes": map[string]interface{}{"name": "targets test", "targets": targets},
			}})
		case http.MethodPatch:
			var body struct {
				Data struct {
					Attributes map[string]interface{} `json:"attributes"`
				} `json:"data"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding PATCH: %s", err)
			}
			s.patchBodys = append(s.patchBodys, body.Data.Attributes)
			alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{"data": map[string]interface{}{
				"id": "rule-1", "type": "alert_groups", "attributes": map[string]interface{}{"name": "targets test", "targets": []interface{}{}},
			}})
		default:
			t.Errorf("unexpected API request: %s %s", r.Method, r.URL)
		}
	}))

	return s
}

func runAlertGroupTargetsUpdate(t *testing.T, apiHost string) diag.Diagnostics {
	t.Helper()
	res := resourceAlertGroup()
	service := func(id string) interface{} {
		return map[string]interface{}{"target_type": "Service", "target_id": id}
	}
	state := &terraform.InstanceState{
		ID: "rule-1",
		Attributes: map[string]string{
			"id":                    "rule-1",
			"name":                  "targets test",
			"targets.#":             "2",
			"targets.0.target_type": "Service",
			"targets.0.target_id":   alertGroupTargetsTestS1,
			"targets.1.target_type": "Service",
			"targets.1.target_id":   alertGroupTargetsTestS2,
		},
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"name":    "targets test",
		"targets": []interface{}{service(alertGroupTargetsTestS1)},
	})

	ctx := context.Background()
	diff, err := res.Diff(ctx, state, config, nil)
	if err != nil {
		t.Fatalf("building diff: %s", err)
	}
	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("building resource data: %s", err)
	}
	c, err := client.NewClient(apiHost, "local-test-token", "test")
	if err != nil {
		t.Fatalf("building client: %s", err)
	}

	return res.UpdateContext(ctx, d, c)
}

func TestAlertGroupUpdateRemovesOnlyTargetsFromPreviousState(t *testing.T) {
	api := newAlertGroupTargetsUpdateServer(t, http.StatusOK)
	defer api.server.Close()

	if diags := runAlertGroupTargetsUpdate(t, api.server.URL); diags.HasError() {
		t.Fatalf("update failed: %v", diags)
	}

	if len(api.patchBodys) != 1 {
		t.Fatalf("PATCH requests = %d, want 1", len(api.patchBodys))
	}
	want := []interface{}{
		map[string]interface{}{"target_type": "Service", "target_id": alertGroupTargetsTestS1},
		destroyRequest("row-2"),
	}
	if got := api.patchBodys[0]["targets"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("PATCH targets = %v, want %v", got, want)
	}
}

func TestAlertGroupUpdateFailsWithoutPatchWhenReadFails(t *testing.T) {
	api := newAlertGroupTargetsUpdateServer(t, http.StatusForbidden)
	defer api.server.Close()

	diags := runAlertGroupTargetsUpdate(t, api.server.URL)
	if !diags.HasError() {
		t.Fatal("update succeeded, want an error")
	}
	if len(api.patchBodys) != 0 {
		t.Fatalf("PATCH requests = %d, want none", len(api.patchBodys))
	}
}

func (m *alertGroupTargetsAPI) checkPatches(want int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.patches != want {
			return fmt.Errorf("PATCH requests = %d, want %d", m.patches, want)
		}

		return nil
	}
}

func TestAlertGroupTargetsFirstBlockAfterNoBlocks(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2, s3 := alertGroupTargetsTestS1, alertGroupTargetsTestS2, alertGroupTargetsTestS3
	mock.seedOnCreate = []string{s1, s2}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiTargets(s1, s2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "2"),
				),
			},
			{
				Config: mock.config(s3),
				Check: resource.ComposeTestCheckFunc(
					mock.checkUpdates([]interface{}{
						map[string]interface{}{"target_type": "Service", "target_id": s3},
						destroyRequest("row-1"),
						destroyRequest("row-2"),
					}),
					mock.checkApiTargets(s3),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "1"),
				),
			},
		},
	})
}

func TestAlertGroupTargetsOtherFieldChangeSendsNoTargets(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1, s2 := alertGroupTargetsTestS1, alertGroupTargetsTestS2
	mock.seedOnCreate = []string{s1, s2}
	created := mock.config()
	mock.name = "renamed"
	renamed := mock.config()

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: created, Check: mock.checkApiTargets(s1, s2)},
			{
				Config: renamed,
				Check: resource.ComposeTestCheckFunc(
					mock.checkPatches(1),
					mock.checkUpdates(),
					mock.checkApiTargets(s1, s2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "targets.#", "2"),
				),
			},
		},
	})
}

func TestAlertGroupTargetsUnknownTypeIsNotCompared(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1 := alertGroupTargetsTestS1

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.configWithBlocks(fmt.Sprintf(` targets {
  target_type = terraform_data.a.output
  target_id   = %[1]q
 }
 targets {
  target_id = %[1]q
 }
`, s1)) + `
resource "terraform_data" "a" {
 input = "Service"
}
`,
				Check: mock.checkApiTargets(s1, s1),
			},
		},
	})
}

func TestAlertGroupTargetsRejectsMissingTypeNextToGroup(t *testing.T) {
	mock := newAlertGroupTargetsAPI(t, false)
	defer mock.server.Close()
	s1 := alertGroupTargetsTestS1

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.configWithBlocks(fmt.Sprintf(` targets {
  target_id = %[1]q
 }
 targets {
  target_type = "Group"
  target_id   = %[1]q
 }
`, s1)),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("targets lists Group " + s1 + " more than once, at index 0 and 1"),
			},
		},
	})
}
