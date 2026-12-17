package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/meta"
)

func TestAlertGroupIdsInEvaluationOrder(t *testing.T) {
	cases := []struct {
		name      string
		ids       []string
		positions map[string]int
		want      []string
	}{
		{
			name:      "sorts by position",
			ids:       []string{"a", "b", "c"},
			positions: map[string]int{"a": 7, "b": 2, "c": 4},
			want:      []string{"b", "c", "a"},
		},
		{
			name:      "puts alert groups without a position last and keeps their order",
			ids:       []string{"x", "a", "y", "b"},
			positions: map[string]int{"a": 3, "b": 1},
			want:      []string{"b", "a", "x", "y"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := alertGroupIdsInEvaluationOrder(tc.ids, tc.positions)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAccResourceAlertGroupOrder(t *testing.T) {
	if os.Getenv("TF_ACC_ALERT_GROUP_RULE_ORDERING") == "" {
		t.Skip("Skipped: needs alert grouping rule ordering on for the test organization. Set TF_ACC_ALERT_GROUP_RULE_ORDERING=1 to run it.")
	}

	rName := acctest.RandomWithPrefix("tf-alert-group-order")
	var lastAlertGroupId string

	// Safe to run in parallel: the test checks only the relative order of its own four alert groups. The API
	// writes positions under a per-organization lock, appends new alert groups at the bottom, closes gaps on
	// delete without reordering, and never changes the relative order of alert groups a reorder doesn't list,
	// so concurrent alert group tests can't change that order. Moving a rule to the top does shift other rules' positions, but no other
	// test checks `position` or sends alerts that evaluation order would affect.
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"a", "b", "c", "d"}),
				Check:  testAccCheckAlertGroupOrder([]string{"a", "b", "c", "d"}),
			},
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"d", "b", "a", "c"}),
				Check:  testAccCheckAlertGroupOrder([]string{"d", "b", "a", "c"}),
			},
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"b", "d", "a", "c"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlertGroupOrder([]string{"b", "d", "a", "c"}),
					testAccStoreResourceId("rootly_alert_group.c", &lastAlertGroupId),
				),
			},
			{
				PreConfig:          func() { testAccMoveAlertGroupToTop(t, lastAlertGroupId) },
				Config:             testAccResourceAlertGroupOrderConfig(rName, []string{"b", "d", "a", "c"}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccResourceAlertGroupOrderConfig(rName, []string{"b", "d", "a", "c"}),
				Check:  testAccCheckAlertGroupOrder([]string{"b", "d", "a", "c"}),
			},
		},
	})
}

func testAccStoreResourceId(resourceName string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceName)
		}
		*id = rs.Primary.ID

		return nil
	}
}

func testAccMoveAlertGroupToTop(t *testing.T, alertGroupId string) {
	apiHost := os.Getenv("ROOTLY_API_URL")
	if apiHost == "" {
		apiHost = "https://api.rootly.com"
	}

	c, err := client.NewClient(apiHost, os.Getenv("ROOTLY_API_TOKEN"), RootlyUserAgent(meta.GetVersion()))
	if err != nil {
		t.Fatalf("building client: %s", err)
	}

	if _, err := c.UpdateAlertGroup(alertGroupId, &client.AlertGroup{Position: 1}); err != nil {
		t.Fatalf("moving alert group %s to the top outside Terraform: %s", alertGroupId, err)
	}
}

func testAccCheckAlertGroupOrder(order []string) resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 0, len(order))
	for i, name := range order {
		checks = append(checks, resource.TestCheckResourceAttrPair(
			"rootly_alert_group_order.tf", fmt.Sprintf("alert_group_ids.%d", i),
			fmt.Sprintf("rootly_alert_group.%s", name), "id",
		))
	}

	return resource.ComposeTestCheckFunc(checks...)
}

func testAccResourceAlertGroupOrderConfig(rName string, order []string) string {
	var config strings.Builder
	fmt.Fprintf(&config, `
resource "rootly_team" "tf" {
	name = "%s-team"
}
`, rName)

	for _, name := range []string{"a", "b", "c", "d"} {
		fmt.Fprintf(&config, `
resource "rootly_alert_group" "%[1]s" {
	name = "%[2]s-%[1]s"
	description = "tf"
	targets {
		target_type = "Group"
		target_id = rootly_team.tf.id
	}
	conditions {
		property_field_type = "payload"
		property_field_name = "monitor_id"
		property_field_condition_type = "matches_existing_alert"
	}
}
`, name, rName)
	}

	references := make([]string, 0, len(order))
	for _, name := range order {
		references = append(references, fmt.Sprintf("rootly_alert_group.%s.id", name))
	}
	fmt.Fprintf(&config, `
resource "rootly_alert_group_order" "tf" {
	alert_group_ids = [%s]
}
`, strings.Join(references, ", "))

	return config.String()
}

const (
	alertGroupOrderTestA     = "0a000000-0000-4000-8000-00000000000a"
	alertGroupOrderTestB     = "0b000000-0000-4000-8000-00000000000b"
	alertGroupOrderTestC     = "0c000000-0000-4000-8000-00000000000c"
	alertGroupOrderTestOther = "0f000000-0000-4000-8000-00000000000f" // made in the UI, not listed in Terraform
	alertGroupOrderTestGone  = "0e000000-0000-4000-8000-00000000000e" // not in the organization
	alertGroupOrderTestAddr  = "rootly_alert_group_order.test"
)

func TestAlertGroupOrderRequestAndImport(t *testing.T) {
	a, b, c, other := alertGroupOrderTestA, alertGroupOrderTestB, alertGroupOrderTestC, alertGroupOrderTestOther
	mock := newAlertGroupOrderAPI(t, map[string]int{c: 1, other: 2, a: 3, b: 4})
	defer mock.server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(a, b, c),
				Check: resource.ComposeTestCheckFunc(
					mock.checkOrderRequests([]string{a, b, c}),
					// Only c moves, to just after b. a, b and the unlisted alert group stay where they are.
					mock.checkPositions(map[string]int{other: 1, a: 2, b: 3, c: 4}),
					checkAlertGroupOrderState(a, b, c),
				),
			},
			{Config: mock.config(a, b, c), PlanOnly: true},
			{
				Config: mock.config(c, a, b),
				Check: resource.ComposeTestCheckFunc(
					mock.checkOrderRequests([]string{a, b, c}, []string{c, a, b}),
					mock.checkPositions(map[string]int{other: 1, c: 2, a: 3, b: 4}),
					checkAlertGroupOrderState(c, a, b),
				),
			},
			{
				// Spaces around entries are ignored, and the order in state comes from the positions.
				ResourceName:     alertGroupOrderTestAddr,
				ImportState:      true,
				ImportStateId:    fmt.Sprintf(" %s, %s ,%s ", b, a, c),
				ImportStateCheck: checkAlertGroupOrderImport(c, a, b),
			},
			{
				ResourceName:  alertGroupOrderTestAddr,
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s,,%s", a, b),
				ExpectError:   alertGroupOrderPhrase("Import ID has an empty entry at position 2", "Remove it, so alert group IDs are separated by single commas."),
			},
			{
				ResourceName:  alertGroupOrderTestAddr,
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s,%s,", a, b),
				ExpectError:   alertGroupOrderPhrase("Import ID has an empty entry at position 3", "Remove it, so alert group IDs are separated by single commas."),
			},
			{
				ResourceName:  alertGroupOrderTestAddr,
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s,not-a-uuid,%s", a, b),
				ExpectError:   alertGroupOrderPhrase("Import ID entry at position 2 is not an alert group ID:", `"not-a-uuid"`),
			},
			{
				ResourceName:  alertGroupOrderTestAddr,
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s,%s,%s", a, alertGroupOrderTestGone, b),
				ExpectError:   alertGroupOrderPhrase("Import ID lists alert groups that were not found in the organization:", alertGroupOrderTestGone),
			},
			{
				PreConfig: func() {
					mock.hideFromList(a)
					mock.setGetStatus(a, http.StatusForbidden)
				},
				ResourceName:  alertGroupOrderTestAddr,
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s,%s", a, b),
				ExpectError:   alertGroupOrderPhrase("Error reading alert_group " + a),
			},
			{
				ResourceName:  alertGroupOrderTestAddr,
				ImportState:   true,
				ImportStateId: " , ",
				ExpectError:   alertGroupOrderPhrase("Import ID must be a comma-separated list of alert group IDs"),
			},
		},
	})
}

func TestAlertGroupOrderParseImportId(t *testing.T) {
	a, b, c := alertGroupOrderTestA, alertGroupOrderTestB, alertGroupOrderTestC

	valid := map[string][]string{
		a:                                      {a},
		strings.ToUpper(a):                     {strings.ToUpper(a)},
		a + "," + b:                            {a, b},
		" " + a + " , " + b + " ,\t" + c + " ": {a, b, c},
	}
	for importId, want := range valid {
		got, err := parseAlertGroupOrderImportId(importId)
		if err != nil {
			t.Errorf("parseAlertGroupOrderImportId(%q) failed: %s", importId, err)
		} else if !reflect.DeepEqual(got, want) {
			t.Errorf("parseAlertGroupOrderImportId(%q) = %#v, want %#v", importId, got, want)
		}
	}

	invalid := map[string]string{
		"":                             "must be a comma-separated list",
		" , ":                          "must be a comma-separated list",
		a + ",," + b:                   "empty entry at position 2",
		a + "," + b + ",":              "empty entry at position 3",
		"," + a:                        "empty entry at position 1",
		a + ", ," + b:                  "empty entry at position 2",
		a + ",not-a-uuid":              `position 2 is not an alert group ID: "not-a-uuid"`,
		"{" + a + "}":                  "position 1 is not an alert group ID",
		strings.ReplaceAll(a, "-", ""): "position 1 is not an alert group ID",
		a + "," + a:                    "lists alert group \"" + a + "\" more than once, at positions 1 and 2",
		a + "," + b + "," + a:          "lists alert group \"" + a + "\" more than once, at positions 1 and 3",
		a + "," + strings.ToUpper(a):   "lists alert group \"" + strings.ToUpper(a) + "\" more than once, at positions 1 and 2",
		strings.ToUpper(a) + "," + a:   "lists alert group \"" + a + "\" more than once, at positions 1 and 2",
		a + "," + a + ",," + b:         "lists alert group \"" + a + "\" more than once, at positions 1 and 2",
		" " + a + " , " + strings.ToUpper(a) + " ": "lists alert group \"" + strings.ToUpper(a) + "\" more than once, at positions 1 and 2",
	}
	for importId, want := range invalid {
		got, err := parseAlertGroupOrderImportId(importId)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("parseAlertGroupOrderImportId(%q) = %#v, %v, want error containing %q", importId, got, err, want)
		}
	}
}

func TestAlertGroupOrderReadDropsMissingAlertGroups(t *testing.T) {
	a, b, c, other := alertGroupOrderTestA, alertGroupOrderTestB, alertGroupOrderTestC, alertGroupOrderTestOther
	mock := newAlertGroupOrderAPI(t, map[string]int{a: 1, b: 2, c: 3, other: 4})
	defer mock.server.Close()
	// Two alert groups per page, so Read has to follow the pages to find c.
	mock.pageSize = 2

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: mock.config(a, b, c),
				Check: resource.ComposeTestCheckFunc(
					checkAlertGroupOrderState(a, b, c),
					mock.checkListedPage(2),
				),
			},
			{
				// b is deleted outside Terraform: the list leaves it out and GET returns 404.
				PreConfig:          func() { mock.delete(b) },
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					checkAlertGroupOrderState(a, c),
					mock.checkRequested("GET /v1/alert_groups/"+b),
				),
			},
			{Config: mock.config(a, c), PlanOnly: true},
			{
				// An alert group the pages miss, as when a delete shifts them while Read pages, is found with a GET.
				PreConfig:    func() { mock.hideFromList(c) },
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkAlertGroupOrderState(a, c),
					mock.checkRequested("GET /v1/alert_groups/"+c),
				),
			},
			{
				PreConfig: func() {
					mock.delete(a)
					mock.delete(c)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					if _, ok := s.RootModule().Resources[alertGroupOrderTestAddr]; ok {
						return fmt.Errorf("%s is still in state after all of its alert groups were deleted", alertGroupOrderTestAddr)
					}
					return nil
				},
			},
		},
	})
}

func TestAlertGroupOrderApplyErrors(t *testing.T) {
	a, b, gone := alertGroupOrderTestA, alertGroupOrderTestB, alertGroupOrderTestGone
	mock := newAlertGroupOrderAPI(t, map[string]int{a: 1, b: 2})
	defer mock.server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				PreConfig:   func() { mock.setOrderingEnabled(false) },
				Config:      mock.config(b, a),
				ExpectError: alertGroupOrderPhrase("(422)", alertGroupOrderRuleOrderingOff),
			},
			{
				PreConfig:   func() { mock.setOrderingEnabled(true) },
				Config:      mock.config(b, gone, a),
				ExpectError: alertGroupOrderPhrase("these alert groups in alert_group_ids were not found in the organization: " + gone),
			},
			{
				// The API also answers 404 to a token that may not reorder alert groups.
				PreConfig:   func() { mock.setOrderStatus(http.StatusNotFound) },
				Config:      mock.config(b, a),
				ExpectError: alertGroupOrderPhrase("Every listed alert group exists, so check that the API token is allowed to update alert groups."),
			},
		},
	})

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if want := map[string]int{a: 1, b: 2}; !reflect.DeepEqual(mock.positions, want) {
		t.Errorf("positions = %v after failed requests, want %v", mock.positions, want)
	}
}

func TestAlertGroupOrderPlanValidation(t *testing.T) {
	a, b := alertGroupOrderTestA, alertGroupOrderTestB
	mock := newAlertGroupOrderAPI(t, map[string]int{a: 1, b: 2})
	defer mock.server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      mock.config(a, "not-a-uuid"),
				PlanOnly:    true,
				ExpectError: alertGroupOrderPhrase(`expected "alert_group_ids" to be a valid UUID, got not-a-uuid`),
			},
			{
				// The API compares IDs case-insensitively.
				Config:      mock.config(a, b, strings.ToUpper(a)),
				PlanOnly:    true,
				ExpectError: alertGroupOrderPhrase(fmt.Sprintf("alert_group_ids lists %s more than once, at index 0 and 2.", strings.ToUpper(a))),
			},
			{
				// IDs that are unknown until apply, such as those of new alert groups, are not compared at plan time.
				Config: mock.configWith(
					fmt.Sprintf("resource \"terraform_data\" \"new\" {\n input = %q\n}\n", b),
					fmt.Sprintf("[terraform_data.new.output, terraform_data.new.output, %q]", a),
				),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if len(mock.requests) > 0 {
		t.Errorf("plan-time validation sent API requests: %v", mock.requests)
	}
}

func TestAlertGroupOrderFailedUpdate(t *testing.T) {
	a, b, c := alertGroupOrderTestA, alertGroupOrderTestB, alertGroupOrderTestC
	mock := newAlertGroupOrderAPI(t, map[string]int{a: 1, b: 2, c: 3})
	defer mock.server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: mock.config(a, b, c), Check: checkAlertGroupOrderState(a, b, c)},
			{
				PreConfig:   func() { mock.setOrderingEnabled(false) },
				Config:      mock.config(c, b, a),
				ExpectError: alertGroupOrderPhrase(alertGroupOrderRuleOrderingOff),
			},
			{
				// The order was never applied, so the next plan still shows the change.
				Config:             mock.config(c, b, a),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				PreConfig: func() { mock.setOrderingEnabled(true) },
				Config:    mock.config(c, b, a),
				Check: resource.ComposeTestCheckFunc(
					checkAlertGroupOrderState(c, b, a),
					mock.checkPositions(map[string]int{c: 1, b: 2, a: 3}),
				),
			},
		},
	})
}

// TestAlertGroupOrderFailedUpdateKeepsPriorState checks the state that a failed Update hands back to Terraform.
// SDKv2 saves the planned values there unless partial mode is on, and a refresh can't always correct them,
// for example with `-refresh=false` or for alert groups without a position.
func TestAlertGroupOrderFailedUpdateKeepsPriorState(t *testing.T) {
	a, b, c := alertGroupOrderTestA, alertGroupOrderTestB, alertGroupOrderTestC
	mock := newAlertGroupOrderAPI(t, map[string]int{a: 1, b: 2, c: 3})
	defer mock.server.Close()
	mock.setOrderingEnabled(false)

	apiClient, err := client.NewClient(mock.server.URL, "local-test-token", "test")
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	r := resourceAlertGroupOrder()
	prior := &terraform.InstanceState{
		ID: "order-id",
		Attributes: map[string]string{
			"id":                "order-id",
			"alert_group_ids.#": "3",
			"alert_group_ids.0": a,
			"alert_group_ids.1": b,
			"alert_group_ids.2": c,
		},
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{"alert_group_ids": []interface{}{c, b, a}})

	diff, err := r.SimpleDiff(ctx, prior, config, apiClient)
	if err != nil {
		t.Fatal(err)
	}
	if diff.Empty() {
		t.Fatal("expected a diff for the new order")
	}

	state, diags := r.Apply(ctx, prior, diff, apiClient)
	if !diags.HasError() {
		t.Fatal("expected Update to fail while rule ordering is off")
	}
	if state == nil {
		t.Fatal("expected Update to hand back a state")
	}

	got := []string{state.Attributes["alert_group_ids.0"], state.Attributes["alert_group_ids.1"], state.Attributes["alert_group_ids.2"]}
	if want := []string{a, b, c}; state.Attributes["alert_group_ids.#"] != "3" || !reflect.DeepEqual(got, want) {
		t.Errorf("alert_group_ids in state after the failed Update = %v (count %s), want the prior %v", got, state.Attributes["alert_group_ids.#"], want)
	}
	if state.ID != prior.ID {
		t.Errorf("ID in state after the failed Update = %q, want %q", state.ID, prior.ID)
	}
}

const alertGroupOrderRuleOrderingOff = "Rule order can only be set once alert grouping rule ordering is enabled for your organization."

// alertGroupOrderPhrase matches the phrases in order. Any whitespace may separate the words of a phrase, as
// Terraform can wrap long errors.
func alertGroupOrderPhrase(phrases ...string) *regexp.Regexp {
	patterns := make([]string, len(phrases))
	for i, phrase := range phrases {
		words := strings.Fields(phrase)
		for j, word := range words {
			words[j] = regexp.QuoteMeta(word)
		}
		patterns[i] = strings.Join(words, `[\s│]+`)
	}

	return regexp.MustCompile(strings.Join(patterns, `[\s\S]*`))
}

func checkAlertGroupOrderState(alertGroupIds ...string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(alertGroupOrderTestAddr, "alert_group_ids.#", strconv.Itoa(len(alertGroupIds))),
	}
	for i, alertGroupId := range alertGroupIds {
		checks = append(checks, resource.TestCheckResourceAttr(alertGroupOrderTestAddr, fmt.Sprintf("alert_group_ids.%d", i), alertGroupId))
	}

	return resource.ComposeTestCheckFunc(checks...)
}

func checkAlertGroupOrderImport(alertGroupIds ...string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("imported %d resources, want 1", len(states))
		}
		if states[0].ID == "" {
			return fmt.Errorf("imported resource has no ID")
		}

		got := make([]string, 0)
		for i := 0; ; i++ {
			alertGroupId, ok := states[0].Attributes[fmt.Sprintf("alert_group_ids.%d", i)]
			if !ok {
				break
			}
			got = append(got, alertGroupId)
		}
		if !reflect.DeepEqual(got, alertGroupIds) {
			return fmt.Errorf("imported alert_group_ids = %v, want %v", got, alertGroupIds)
		}

		return nil
	}
}

// alertGroupOrderAPI fakes the alert group endpoints that rootly_alert_group_order calls.
type alertGroupOrderAPI struct {
	t      *testing.T
	server *httptest.Server

	mu sync.Mutex
	// positions holds every alert group in the organization, with 0 for one without a position.
	positions map[string]int
	// hidden alert groups are left out of the list but still returned by GET.
	hidden          map[string]bool
	pageSize        int
	orderingEnabled bool
	// orderStatus, when set, is the status the order endpoint answers with instead of reordering.
	orderStatus   int
	getStatus     map[string]int
	orderRequests [][]string
	requests      []string
	listedPages   []int
}

func newAlertGroupOrderAPI(t *testing.T, positions map[string]int) *alertGroupOrderAPI {
	t.Helper()
	mock := &alertGroupOrderAPI{
		t:               t,
		positions:       positions,
		hidden:          map[string]bool{},
		getStatus:       map[string]int{},
		pageSize:        1000,
		orderingEnabled: true,
	}
	mock.server = httptest.NewServer(http.HandlerFunc(mock.serve))

	return mock
}

func (m *alertGroupOrderAPI) config(alertGroupIds ...string) string {
	quoted := make([]string, len(alertGroupIds))
	for i, alertGroupId := range alertGroupIds {
		quoted[i] = strconv.Quote(alertGroupId)
	}

	return m.configWith("", "["+strings.Join(quoted, ", ")+"]")
}

func (m *alertGroupOrderAPI) configWith(extra, alertGroupIds string) string {
	return fmt.Sprintf(`provider "rootly" {
 api_host = %q
 api_token = "local-test-token"
}
%s
resource "rootly_alert_group_order" "test" {
 alert_group_ids = %s
}
`, m.server.URL, extra, alertGroupIds)
}

func (m *alertGroupOrderAPI) serve(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests = append(m.requests, r.Method+" "+r.URL.Path)

	switch {
	case r.URL.Path == "/v1/alert_groups/order":
		m.order(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/alert_groups":
		m.list(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/alert_groups/"):
		alertGroupId := strings.TrimPrefix(r.URL.Path, "/v1/alert_groups/")
		if status := m.getStatus[alertGroupId]; status != 0 {
			alertGroupOrderWriteError(w, status, http.StatusText(status))
			return
		}
		if _, ok := m.positions[alertGroupId]; !ok {
			alertGroupOrderWriteError(w, http.StatusNotFound, "Record not found")
			return
		}
		alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{"data": m.alertGroup(alertGroupId)})
	default:
		m.t.Errorf("unexpected API request: %s %s", r.Method, r.URL)
		alertGroupOrderWriteError(w, http.StatusNotFound, "Record not found")
	}
}

func (m *alertGroupOrderAPI) order(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		m.t.Errorf("order request method = %s, want PUT", r.Method)
	}
	if got := r.Header.Get("Content-Type"); got != "application/vnd.api+json" {
		m.t.Errorf("order request Content-Type = %q, want application/vnd.api+json", got)
	}

	var body interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		m.t.Errorf("decoding order request: %s", err)
		alertGroupOrderWriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	alertGroupIds, err := alertGroupOrderRequestIds(body)
	if err != nil {
		m.t.Errorf("order request body %v: %s", body, err)
		alertGroupOrderWriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	m.orderRequests = append(m.orderRequests, alertGroupIds)

	unknown := false
	for _, alertGroupId := range alertGroupIds {
		_, ok := m.positions[alertGroupId]
		unknown = unknown || !ok
	}

	switch {
	case m.orderStatus != 0:
		alertGroupOrderWriteError(w, m.orderStatus, http.StatusText(m.orderStatus))
	case !m.orderingEnabled:
		alertGroupOrderWriteError(w, http.StatusUnprocessableEntity, alertGroupOrderRuleOrderingOff)
	case unknown:
		alertGroupOrderWriteError(w, http.StatusNotFound, "Record not found")
	default:
		m.reorder(alertGroupIds)
		data := make([]interface{}, 0, len(alertGroupIds))
		for _, alertGroupId := range alertGroupIds {
			data = append(data, m.alertGroup(alertGroupId))
		}
		alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{"data": data})
	}
}

// alertGroupOrderRequestIds returns the IDs from an order request body, which must be exactly
// {"data":{"type":"alert_group_orders","attributes":{"alert_group_ids":[...]}}}.
func alertGroupOrderRequestIds(body interface{}) ([]string, error) {
	root, ok := body.(map[string]interface{})
	if !ok || len(root) != 1 {
		return nil, fmt.Errorf("want an object with only data")
	}
	data, ok := root["data"].(map[string]interface{})
	if !ok || len(data) != 2 {
		return nil, fmt.Errorf("want data with only type and attributes")
	}
	if data["type"] != "alert_group_orders" {
		return nil, fmt.Errorf("data.type = %v, want alert_group_orders", data["type"])
	}
	attributes, ok := data["attributes"].(map[string]interface{})
	if !ok || len(attributes) != 1 {
		return nil, fmt.Errorf("want attributes with only alert_group_ids")
	}
	raw, ok := attributes["alert_group_ids"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("alert_group_ids = %v, want a list", attributes["alert_group_ids"])
	}

	alertGroupIds := make([]string, 0, len(raw))
	for _, value := range raw {
		alertGroupId, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("alert_group_ids has %v, want strings", value)
		}
		alertGroupIds = append(alertGroupIds, alertGroupId)
	}

	return alertGroupIds, nil
}

// reorder puts the listed alert groups in the requested order while moving as few as possible, as the API does:
// listed alert groups already in that order stay, each other one moves to just after the one before it in the
// list (the first to just before the earliest one that stays), and when several sets could stay, those nearest
// the top do.
func (m *alertGroupOrderAPI) reorder(alertGroupIds []string) {
	rank := make(map[string]int, len(alertGroupIds))
	for i, alertGroupId := range alertGroupIds {
		rank[alertGroupId] = i
	}

	all := m.inEvaluationOrder()
	listedNow := make([]string, 0, len(alertGroupIds))
	for _, alertGroupId := range all {
		if _, listed := rank[alertGroupId]; listed {
			listedNow = append(listedNow, alertGroupId)
		}
	}
	staying := alertGroupsStayingNearestTop(listedNow, rank)

	arranged := make([]string, 0, len(all))
	for _, alertGroupId := range all {
		if _, listed := rank[alertGroupId]; !listed || staying[alertGroupId] {
			arranged = append(arranged, alertGroupId)
		}
	}

	firstStaying := ""
	for _, alertGroupId := range alertGroupIds {
		if staying[alertGroupId] {
			firstStaying = alertGroupId
			break
		}
	}
	for i, alertGroupId := range alertGroupIds {
		if staying[alertGroupId] {
			continue
		}
		at := slices.Index(arranged, firstStaying)
		if i > 0 {
			at = slices.Index(arranged, alertGroupIds[i-1]) + 1
		}
		arranged = slices.Insert(arranged, at, alertGroupId)
	}

	for i, alertGroupId := range arranged {
		m.positions[alertGroupId] = i + 1
	}
}

func (m *alertGroupOrderAPI) inEvaluationOrder() []string {
	all := make([]string, 0, len(m.positions))
	for alertGroupId := range m.positions {
		all = append(all, alertGroupId)
	}
	sort.Slice(all, func(i, j int) bool {
		left, right := m.positions[all[i]], m.positions[all[j]]
		if (left == 0) != (right == 0) {
			return left != 0
		}
		if left != right {
			return left < right
		}
		return all[i] < all[j]
	})

	return all
}

func alertGroupsStayingNearestTop(listedNow []string, rank map[string]int) map[string]bool {
	lengths := make([]int, len(listedNow))
	longest := 0
	for i := len(listedNow) - 1; i >= 0; i-- {
		lengths[i] = 1
		for j := i + 1; j < len(listedNow); j++ {
			if rank[listedNow[j]] > rank[listedNow[i]] && lengths[j]+1 > lengths[i] {
				lengths[i] = lengths[j] + 1
			}
		}
		longest = max(longest, lengths[i])
	}

	staying := make(map[string]bool, longest)
	needed, lastRank := longest, -1
	for i, alertGroupId := range listedNow {
		if lengths[i] == needed && rank[alertGroupId] > lastRank {
			staying[alertGroupId] = true
			needed--
			lastRank = rank[alertGroupId]
		}
	}

	return staying
}

func (m *alertGroupOrderAPI) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if got := query.Get("page[size]"); got != "1000" {
		m.t.Errorf("list request page[size] = %q, want 1000", got)
	}
	if got := query.Get("sort"); got != "id" {
		m.t.Errorf("list request sort = %q, want id", got)
	}
	pageNumber, err := strconv.Atoi(query.Get("page[number]"))
	if err != nil || pageNumber < 1 {
		m.t.Errorf("list request page[number] = %q, want a page number", query.Get("page[number]"))
		pageNumber = 1
	}
	m.listedPages = append(m.listedPages, pageNumber)

	alertGroupIds := make([]string, 0, len(m.positions))
	for alertGroupId := range m.positions {
		if !m.hidden[alertGroupId] {
			alertGroupIds = append(alertGroupIds, alertGroupId)
		}
	}
	sort.Strings(alertGroupIds)

	start := min((pageNumber-1)*m.pageSize, len(alertGroupIds))
	end := min(start+m.pageSize, len(alertGroupIds))
	data := make([]interface{}, 0, end-start)
	for _, alertGroupId := range alertGroupIds[start:end] {
		data = append(data, m.alertGroup(alertGroupId))
	}
	var nextPage interface{}
	if end < len(alertGroupIds) {
		nextPage = pageNumber + 1
	}

	alertGroupOrderWrite(w, http.StatusOK, map[string]interface{}{
		"data": data,
		"meta": map[string]interface{}{"current_page": pageNumber, "next_page": nextPage, "total_count": len(alertGroupIds)},
	})
}

func (m *alertGroupOrderAPI) alertGroup(alertGroupId string) map[string]interface{} {
	var position interface{}
	if m.positions[alertGroupId] != 0 {
		position = m.positions[alertGroupId]
	}

	return map[string]interface{}{
		"id":         alertGroupId,
		"type":       "alert_groups",
		"attributes": map[string]interface{}{"name": "rule " + alertGroupId[:2], "position": position},
	}
}

func (m *alertGroupOrderAPI) delete(alertGroupId string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.positions, alertGroupId)
}

func (m *alertGroupOrderAPI) hideFromList(alertGroupId string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hidden[alertGroupId] = true
}

func (m *alertGroupOrderAPI) setGetStatus(alertGroupId string, status int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getStatus[alertGroupId] = status
}

func (m *alertGroupOrderAPI) setOrderingEnabled(enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.orderingEnabled = enabled
}

func (m *alertGroupOrderAPI) setOrderStatus(status int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.orderStatus = status
}

func (m *alertGroupOrderAPI) checkOrderRequests(want ...[]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if !reflect.DeepEqual(m.orderRequests, want) {
			return fmt.Errorf("order requests = %v, want %v", m.orderRequests, want)
		}
		return nil
	}
}

func (m *alertGroupOrderAPI) checkPositions(want map[string]int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if !reflect.DeepEqual(m.positions, want) {
			return fmt.Errorf("positions = %v, want %v", m.positions, want)
		}
		return nil
	}
}

func (m *alertGroupOrderAPI) checkRequested(request string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, made := range m.requests {
			if made == request {
				return nil
			}
		}
		return fmt.Errorf("no %s request among %v", request, m.requests)
	}
}

func (m *alertGroupOrderAPI) checkListedPage(pageNumber int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, listed := range m.listedPages {
			if listed == pageNumber {
				return nil
			}
		}
		return fmt.Errorf("page %d of the alert groups was never listed, listed pages: %v", pageNumber, m.listedPages)
	}
}

func alertGroupOrderWrite(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/vnd.api+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func alertGroupOrderWriteError(w http.ResponseWriter, status int, title string) {
	alertGroupOrderWrite(w, status, map[string]interface{}{
		"errors": []interface{}{map[string]interface{}{"title": title, "status": strconv.Itoa(status)}},
	})
}
