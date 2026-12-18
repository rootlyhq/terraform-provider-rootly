package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

func newAlertFieldDeleteTestServer(t *testing.T, responses []string) (*client.Client, *int32) {
	t.Helper()
	var deletes int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		n := int(atomic.AddInt32(&deletes, 1))
		if n <= len(responses) {
			if responses[n-1] == "404" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/vnd.api+json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(responses[n-1]))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	api, err := client.NewClient(server.URL, "test-token", "alert-field-delete-test")
	if err != nil {
		t.Fatal(err)
	}
	return api, &deletes
}

func TestAlertFieldDeleteRetriesWhileEscalationPathFieldRulesRemain(t *testing.T) {
	api, deletes := newAlertFieldDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent escalation path field rules exist","status":"422"}]}`,
	})
	d := resourceAlertField().TestResourceData()
	d.SetId("alert-field-1")

	diags := resourceAlertFieldDelete(context.Background(), d, api)

	if diags.HasError() {
		t.Fatalf("expected no error, got %v", diags)
	}
	if d.Id() != "" {
		t.Errorf("expected id to be cleared, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 2 {
		t.Errorf("expected 2 DELETE requests, got %d", got)
	}
}

func TestAlertFieldDeleteRetriesWhileWorkflowAlertFieldConditionsRemain(t *testing.T) {
	api, deletes := newAlertFieldDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent genius workflow alert field conditions exist","status":"422"}]}`,
	})
	d := resourceAlertField().TestResourceData()
	d.SetId("alert-field-1")

	diags := resourceAlertFieldDelete(context.Background(), d, api)

	if diags.HasError() {
		t.Fatalf("expected no error, got %v", diags)
	}
	if d.Id() != "" {
		t.Errorf("expected id to be cleared, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 2 {
		t.Errorf("expected 2 DELETE requests, got %d", got)
	}
}

func TestAlertFieldDeleteRetriesWhileAlertRoutingRuleConditionsRemain(t *testing.T) {
	api, deletes := newAlertFieldDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent alert routing rule conditions exist","status":"422"}]}`,
	})
	d := resourceAlertField().TestResourceData()
	d.SetId("alert-field-1")

	diags := resourceAlertFieldDelete(context.Background(), d, api)

	if diags.HasError() {
		t.Fatalf("expected no error, got %v", diags)
	}
	if d.Id() != "" {
		t.Errorf("expected id to be cleared, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 2 {
		t.Errorf("expected 2 DELETE requests, got %d", got)
	}
}

func TestAlertFieldDeleteDoesNotRetryOtherUnprocessableErrors(t *testing.T) {
	api, deletes := newAlertFieldDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent alert group conditions exist","status":"422"}]}`,
	})
	d := resourceAlertField().TestResourceData()
	d.SetId("alert-field-1")

	diags := resourceAlertFieldDelete(context.Background(), d, api)

	if !diags.HasError() {
		t.Fatal("expected an error")
	}
	if !strings.Contains(diags[0].Summary, "dependent alert group conditions exist") {
		t.Errorf("expected the API error in the diagnostic, got %q", diags[0].Summary)
	}
	if d.Id() != "alert-field-1" {
		t.Errorf("expected id to be kept, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 1 {
		t.Errorf("expected 1 DELETE request, got %d", got)
	}
}

func TestAlertFieldDeleteClearsIdWhenNotFound(t *testing.T) {
	api, deletes := newAlertFieldDeleteTestServer(t, []string{"404"})
	d := resourceAlertField().TestResourceData()
	d.SetId("alert-field-1")

	diags := resourceAlertFieldDelete(context.Background(), d, api)

	if diags.HasError() {
		t.Fatalf("expected no error, got %v", diags)
	}
	if d.Id() != "" {
		t.Errorf("expected id to be cleared, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 1 {
		t.Errorf("expected 1 DELETE request, got %d", got)
	}
}
