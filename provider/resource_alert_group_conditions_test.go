package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const (
	alertGroupConditionsTestU1 = "0b000000-0000-4000-8000-0000000000b1"
	alertGroupConditionsTestU2 = "0b000000-0000-4000-8000-0000000000b2"
)

func TestAlertGroupConditionsFromAPI(t *testing.T) {
	urgency := func(id string) map[string]interface{} {
		return map[string]interface{}{"record_id": id, "record_type": "AlertUrgency"}
	}
	condition := func(values []interface{}, ids []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"property_field_type":           "attribute",
			"property_field_name":           "alert_urgency",
			"property_field_condition_type": "is_one_of",
			"values":                        values,
			"alert_urgency_ids":             ids,
		}
	}
	apiValues := []interface{}{
		map[string]interface{}{"id": "row-1", "record_id": "u1", "record_type": "AlertUrgency"},
		map[string]interface{}{"id": "row-2", "record_id": "u2", "record_type": "AlertUrgency"},
	}

	cases := []struct {
		name       string
		api        []interface{}
		prior      []interface{}
		wantValues []interface{}
		wantIds    []interface{}
	}{
		{
			name:    "prior alert_urgency_ids are rebuilt from values",
			api:     []interface{}{condition(apiValues, []interface{}{})},
			prior:   []interface{}{condition([]interface{}{}, []interface{}{"u1", "u2"})},
			wantIds: []interface{}{"u1", "u2"},
		},
		{
			name:    "missing alert_urgency_ids in the response",
			api:     []interface{}{condition(apiValues, nil)},
			prior:   []interface{}{condition(nil, []interface{}{"u1", "u2"})},
			wantIds: []interface{}{"u1", "u2"},
		},
		{
			name:       "prior values are kept",
			api:        []interface{}{condition(apiValues, []interface{}{})},
			prior:      []interface{}{condition([]interface{}{urgency("u1"), urgency("u2")}, nil)},
			wantValues: []interface{}{urgency("u1"), urgency("u2")},
		},
		{
			name:       "prior with both forms keeps both",
			api:        []interface{}{condition(apiValues, nil)},
			prior:      []interface{}{condition([]interface{}{urgency("u1")}, []interface{}{"u2"})},
			wantValues: []interface{}{urgency("u1"), urgency("u2")},
			wantIds:    []interface{}{"u1", "u2"},
		},
		{
			name:    "no prior, as on import, uses alert_urgency_ids",
			api:     []interface{}{condition(apiValues, nil)},
			wantIds: []interface{}{"u1", "u2"},
		},
		{
			name:    "drift in the API shows up in alert_urgency_ids",
			api:     []interface{}{condition(apiValues[:1], nil)},
			prior:   []interface{}{condition(nil, []interface{}{"u1", "u2"})},
			wantIds: []interface{}{"u1"},
		},
		{
			name:    "alert_urgency_ids in the response win",
			api:     []interface{}{condition(apiValues, []interface{}{"u2"})},
			prior:   []interface{}{condition(nil, []interface{}{"u2"})},
			wantIds: []interface{}{"u2"},
		},
		{
			name: "values of another record type are kept",
			api: []interface{}{condition([]interface{}{
				map[string]interface{}{"record_id": "x1", "record_type": "Other"},
				urgency("u1"),
			}, nil)},
			prior:      []interface{}{condition(nil, []interface{}{"u1"})},
			wantValues: []interface{}{map[string]interface{}{"record_id": "x1", "record_type": "Other"}},
			wantIds:    []interface{}{"u1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := alertGroupConditionsFromAPI(tc.api, tc.prior)
			if len(got) != 1 {
				t.Fatalf("got %d conditions, want 1", len(got))
			}
			if values := asInterfaces(got[0]["values"]); !reflect.DeepEqual(values, tc.wantValues) {
				t.Errorf("values = %#v, want %#v", values, tc.wantValues)
			}
			if ids, _ := got[0]["alert_urgency_ids"].([]interface{}); !reflect.DeepEqual(ids, tc.wantIds) {
				t.Errorf("alert_urgency_ids = %#v, want %#v", ids, tc.wantIds)
			}
		})
	}
}

func TestAlertGroupConditionsFromAPIMatchesPriorByKeyAndKeepsPriorOrder(t *testing.T) {
	urgencyCondition := map[string]interface{}{
		"property_field_type":           "attribute",
		"property_field_name":           "alert_urgency",
		"property_field_condition_type": "is_one_of",
		"values": []interface{}{
			map[string]interface{}{"record_id": "u1", "record_type": "AlertUrgency"},
		},
	}
	payloadCondition := map[string]interface{}{
		"property_field_type":           "payload",
		"property_field_name":           "monitor_id",
		"property_field_condition_type": "matches_existing_alert",
	}
	priorUrgency := map[string]interface{}{
		"property_field_type":           "attribute",
		"property_field_name":           "alert_urgency",
		"property_field_condition_type": "is_one_of",
		"alert_urgency_ids":             []interface{}{"u1"},
	}

	got := alertGroupConditionsFromAPI(
		[]interface{}{urgencyCondition, payloadCondition, "not a map"},
		[]interface{}{payloadCondition, priorUrgency},
	)

	if len(got) != 2 {
		t.Fatalf("got %d conditions, want 2", len(got))
	}
	if got[0]["property_field_name"] != "monitor_id" {
		t.Errorf("first condition = %#v, want monitor_id, the prior order", got[0])
	}
	if ids, _ := got[1]["alert_urgency_ids"].([]interface{}); !reflect.DeepEqual(ids, []interface{}{"u1"}) {
		t.Errorf("alert_urgency_ids = %#v, want [u1]", ids)
	}
	if values := asInterfaces(got[1]["values"]); values != nil {
		t.Errorf("values = %#v, want none", values)
	}
}

func TestAlertGroupConditionsFromAPIMatchesRepeatedKeysByUrgency(t *testing.T) {
	condition := func(values []interface{}, ids []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"property_field_type":           "attribute",
			"property_field_name":           "alert_urgency",
			"property_field_condition_type": "is_one_of",
			"values":                        values,
			"alert_urgency_ids":             ids,
		}
	}
	urgencyValues := func(ids ...string) []interface{} {
		out := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			out = append(out, map[string]interface{}{"record_id": id, "record_type": "AlertUrgency"})
		}
		return out
	}
	priorA := condition(urgencyValues("A"), nil)
	priorB := condition(nil, []interface{}{"b"})

	cases := []struct {
		name  string
		api   []interface{}
		prior []interface{}
		want  []map[string]interface{}
	}{
		{
			name:  "reversed response keeps each form",
			api:   []interface{}{condition(urgencyValues("B"), nil), condition(urgencyValues("A"), nil)},
			prior: []interface{}{priorA, priorB},
			want: []map[string]interface{}{
				{"values": urgencyValues("A"), "alert_urgency_ids": nil},
				{"values": nil, "alert_urgency_ids": []interface{}{"B"}},
			},
		},
		{
			name:  "drifted condition does not take another condition's counterpart",
			api:   []interface{}{condition(urgencyValues("C"), nil), condition(urgencyValues("A"), nil)},
			prior: []interface{}{priorA, priorB},
			want: []map[string]interface{}{
				{"values": urgencyValues("A"), "alert_urgency_ids": nil},
				{"values": nil, "alert_urgency_ids": []interface{}{"C"}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := alertGroupConditionsFromAPI(tc.api, tc.prior)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d conditions, want %d", len(got), len(tc.want))
			}
			for i, want := range tc.want {
				if values := asInterfaces(got[i]["values"]); !reflect.DeepEqual(values, asInterfaces(want["values"])) {
					t.Errorf("condition %d values = %#v, want %#v", i, values, want["values"])
				}
				if ids := asInterfaces(got[i]["alert_urgency_ids"]); !reflect.DeepEqual(ids, asInterfaces(want["alert_urgency_ids"])) {
					t.Errorf("condition %d alert_urgency_ids = %#v, want %#v", i, ids, want["alert_urgency_ids"])
				}
			}
		})
	}
}

func asInterfaces(raw interface{}) []interface{} {
	list, _ := raw.([]interface{})
	if len(list) == 0 {
		return nil
	}
	out := make([]interface{}, len(list))
	for i, v := range list {
		if m, ok := v.(map[string]interface{}); ok {
			out[i] = m
		} else {
			out[i] = v
		}
	}
	return out
}

// alertGroupConditionsAPI mimics the Rootly API: it accepts alert urgencies as
// alert_urgency_ids or as values, stores them as values and returns only values.
type alertGroupConditionsAPI struct {
	t      *testing.T
	server *httptest.Server

	mu         sync.Mutex
	created    bool
	reverse    bool
	conditions []interface{}
}

func newAlertGroupConditionsAPI(t *testing.T) *alertGroupConditionsAPI {
	t.Helper()
	mock := &alertGroupConditionsAPI{t: t}
	mock.server = httptest.NewServer(http.HandlerFunc(mock.serve))

	return mock
}

func (m *alertGroupConditionsAPI) config(condition string) string {
	return fmt.Sprintf(`provider "rootly" {
 api_host = %q
 api_token = "local-test-token"
}

resource "rootly_alert_group" "test" {
 name = "conditions test"
 conditions {
  property_field_type = "attribute"
  property_field_name = "alert_urgency"
  property_field_condition_type = "is_one_of"
%s }
 conditions {
  property_field_type = "payload"
  property_field_name = "monitor_id"
  property_field_condition_type = "matches_existing_alert"
 }
}
`, m.server.URL, condition)
}

func (m *alertGroupConditionsAPI) configTwoUrgencyConditions(first, second string) string {
	return fmt.Sprintf(`provider "rootly" {
 api_host = %q
 api_token = "local-test-token"
}

resource "rootly_alert_group" "test" {
 name = "conditions test"
 conditions {
  property_field_type = "attribute"
  property_field_name = "alert_urgency"
  property_field_condition_type = "is_one_of"
%s }
 conditions {
  property_field_type = "attribute"
  property_field_name = "alert_urgency"
  property_field_condition_type = "is_one_of"
%s }
}
`, m.server.URL, first, second)
}

func alertGroupUrgencyIdsBlock(ids ...string) string {
	b, _ := json.Marshal(ids)
	return fmt.Sprintf("  alert_urgency_ids = %s\n", b)
}

func alertGroupUrgencyValuesBlock(ids ...string) string {
	out := ""
	for _, id := range ids {
		out += fmt.Sprintf("  values {\n   record_id = %q\n   record_type = \"AlertUrgency\"\n  }\n", id)
	}
	return out
}

func (m *alertGroupConditionsAPI) serve(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v1/alert_groups":
		m.created = true
		m.apply(r)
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

func (m *alertGroupConditionsAPI) apply(r *http.Request) {
	var body struct {
		Data struct {
			Attributes struct {
				Conditions *[]map[string]interface{} `json:"conditions"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		m.t.Errorf("decoding %s request: %s", r.Method, err)
		return
	}
	if body.Data.Attributes.Conditions == nil {
		return
	}

	m.conditions = make([]interface{}, 0, len(*body.Data.Attributes.Conditions))
	for i, condition := range *body.Data.Attributes.Conditions {
		values := make([]interface{}, 0)
		seen := make(map[string]bool)
		addValue := func(recordId, recordType interface{}) {
			key := fmt.Sprintf("%v|%v", recordType, recordId)
			if seen[key] {
				return
			}
			seen[key] = true
			values = append(values, map[string]interface{}{
				"record_id":   recordId,
				"record_type": recordType,
			})
		}
		if raw, ok := condition["values"].([]interface{}); ok {
			for _, v := range raw {
				if item, ok := v.(map[string]interface{}); ok {
					addValue(item["record_id"], item["record_type"])
				}
			}
		}
		if raw, ok := condition["alert_urgency_ids"].([]interface{}); ok {
			for _, id := range raw {
				addValue(id, "AlertUrgency")
			}
		}

		m.conditions = append(m.conditions, map[string]interface{}{
			"id":                            fmt.Sprintf("condition-%d", i+1),
			"property_field_type":           condition["property_field_type"],
			"property_field_name":           condition["property_field_name"],
			"property_field_condition_type": condition["property_field_condition_type"],
			"property_field_value":          nil,
			"property_field_values":         []interface{}{},
			"values":                        values,
			"alert_urgency_ids":             []interface{}{},
			"conditionable_type":            nil,
			"conditionable_id":              nil,
		})
	}
}

func (m *alertGroupConditionsAPI) alertGroup() map[string]interface{} {
	conditions := m.conditions
	if m.reverse {
		conditions = make([]interface{}, len(m.conditions))
		for i, c := range m.conditions {
			conditions[len(m.conditions)-1-i] = c
		}
	}

	return map[string]interface{}{
		"id":   "rule-1",
		"type": "alert_groups",
		"attributes": map[string]interface{}{
			"name":       "conditions test",
			"conditions": conditions,
		},
	}
}

// setApiUrgencies replaces the urgency values of the first condition, as a
// change made outside Terraform would.
func (m *alertGroupConditionsAPI) setApiUrgencies(ids ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	values := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		values = append(values, map[string]interface{}{"record_id": id, "record_type": "AlertUrgency"})
	}
	m.conditions[0].(map[string]interface{})["values"] = values
}

func (m *alertGroupConditionsAPI) checkApiUrgencies(want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		got := make([]string, 0)
		for _, v := range m.conditions[0].(map[string]interface{})["values"].([]interface{}) {
			got = append(got, v.(map[string]interface{})["record_id"].(string))
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("urgency values on the API = %v, want %v", got, want)
		}
		return nil
	}
}

func TestAlertGroupConditionsAlertUrgencyIdsHaveNoDiff(t *testing.T) {
	mock := newAlertGroupConditionsAPI(t)
	defer mock.server.Close()
	u1, u2 := alertGroupConditionsTestU1, alertGroupConditionsTestU2
	address := "rootly_alert_group.test"

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(alertGroupUrgencyIdsBlock(u1, u2)),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiUrgencies(u1, u2),
					resource.TestCheckResourceAttr(address, "conditions.0.alert_urgency_ids.#", "2"),
					resource.TestCheckResourceAttr(address, "conditions.0.alert_urgency_ids.0", u1),
					resource.TestCheckResourceAttr(address, "conditions.0.alert_urgency_ids.1", u2),
					resource.TestCheckResourceAttr(address, "conditions.0.values.#", "0"),
					resource.TestCheckResourceAttr(address, "conditions.1.values.#", "0"),
				),
			},
			{
				Config: mock.config(alertGroupUrgencyIdsBlock(u2)),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiUrgencies(u2),
					resource.TestCheckResourceAttr(address, "conditions.0.alert_urgency_ids.#", "1"),
					resource.TestCheckResourceAttr(address, "conditions.0.values.#", "0"),
				),
			},
			{
				PreConfig:          func() { mock.setApiUrgencies(u1) },
				Config:             mock.config(alertGroupUrgencyIdsBlock(u2)),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: mock.config(alertGroupUrgencyIdsBlock(u2)),
				Check:  mock.checkApiUrgencies(u2),
			},
		},
	})
}

func TestAlertGroupConditionsUrgencyValuesHaveNoDiff(t *testing.T) {
	mock := newAlertGroupConditionsAPI(t)
	defer mock.server.Close()
	u1, u2 := alertGroupConditionsTestU1, alertGroupConditionsTestU2
	address := "rootly_alert_group.test"

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(alertGroupUrgencyValuesBlock(u1, u2)),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiUrgencies(u1, u2),
					resource.TestCheckResourceAttr(address, "conditions.0.values.#", "2"),
					resource.TestCheckResourceAttr(address, "conditions.0.values.0.record_id", u1),
					resource.TestCheckResourceAttr(address, "conditions.0.values.0.record_type", "AlertUrgency"),
					resource.TestCheckResourceAttr(address, "conditions.0.alert_urgency_ids.#", "0"),
				),
			},
			{
				Config: mock.config(alertGroupUrgencyValuesBlock(u2)),
				Check: resource.ComposeTestCheckFunc(
					mock.checkApiUrgencies(u2),
					resource.TestCheckResourceAttr(address, "conditions.0.values.#", "1"),
					resource.TestCheckResourceAttr(address, "conditions.0.alert_urgency_ids.#", "0"),
				),
			},
		},
	})
}

func TestAlertGroupConditionsImportUsesAlertUrgencyIds(t *testing.T) {
	mock := newAlertGroupConditionsAPI(t)
	defer mock.server.Close()
	u1 := alertGroupConditionsTestU1

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: mock.config(alertGroupUrgencyIdsBlock(u1))},
			{
				Config:                  mock.config(alertGroupUrgencyIdsBlock(u1)),
				ResourceName:            "rootly_alert_group.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"slug"},
			},
		},
	})
}

func TestAlertGroupConditionsReversedResponseHasNoDiff(t *testing.T) {
	mock := newAlertGroupConditionsAPI(t)
	mock.reverse = true
	defer mock.server.Close()
	u1, u2 := alertGroupConditionsTestU1, alertGroupConditionsTestU2

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.configTwoUrgencyConditions(alertGroupUrgencyValuesBlock(u1), alertGroupUrgencyIdsBlock(u2)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_alert_group.test", "conditions.#", "2"),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "conditions.0.values.0.record_id", u1),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "conditions.0.alert_urgency_ids.#", "0"),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "conditions.1.alert_urgency_ids.0", u2),
					resource.TestCheckResourceAttr("rootly_alert_group.test", "conditions.1.values.#", "0"),
				),
			},
		},
	})
}
