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

func newServiceDeleteTestServer(t *testing.T, responses []string) (*client.Client, *int32) {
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
	api, err := client.NewClient(server.URL, "test-token", "service-delete-test")
	if err != nil {
		t.Fatal(err)
	}
	return api, &deletes
}

func TestServiceDeleteRetriesWhileEscalationPathRulesRemain(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete service because it is in use by:\n- Escalation Policy Rule (ID: 11111111-1111-1111-1111-111111111111)","status":"422"}]}`,
	})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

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

func TestServiceDeleteDoesNotRetryWhileUsedByLiveEscalationPolicy(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete service because it is in use by:\n- Escalation Policy: \"x\" (ID: 22222222-2222-2222-2222-222222222222)","status":"422"}]}`,
	})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

	if !diags.HasError() {
		t.Fatal("expected an error")
	}
	if !strings.Contains(diags[0].Summary, "Escalation Policy: ") {
		t.Errorf("expected the API error in the diagnostic, got %q", diags[0].Summary)
	}
	if d.Id() != "service-1" {
		t.Errorf("expected id to be kept, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 1 {
		t.Errorf("expected 1 DELETE request, got %d", got)
	}
}

func TestServiceDeleteDoesNotRetryWhenMessageListsLiveAndStaleRules(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete service because it is in use by:\n- Escalation Policy: \"x\" (ID: 22222222-2222-2222-2222-222222222222)\n- Escalation Policy Rule (ID: 11111111-1111-1111-1111-111111111111)","status":"422"}]}`,
	})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

	if !diags.HasError() {
		t.Fatal("expected an error")
	}
	if !strings.Contains(diags[0].Summary, "Escalation Policy: ") {
		t.Errorf("expected the API error in the diagnostic, got %q", diags[0].Summary)
	}
	if d.Id() != "service-1" {
		t.Errorf("expected id to be kept, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 1 {
		t.Errorf("expected 1 DELETE request, got %d", got)
	}
}

func TestServiceDeleteRetriesWhileAlertRoutingRuleTargetsRemain(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent alert routing rule targets exist","status":"422"}]}`,
	})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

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

func TestServiceDeleteDoesNotRetryOtherUnprocessableErrors(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent alert group targets exist","status":"422"}]}`,
	})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

	if !diags.HasError() {
		t.Fatal("expected an error")
	}
	if !strings.Contains(diags[0].Summary, "dependent alert group targets exist") {
		t.Errorf("expected the API error in the diagnostic, got %q", diags[0].Summary)
	}
	if d.Id() != "service-1" {
		t.Errorf("expected id to be kept, got %q", d.Id())
	}
	if got := atomic.LoadInt32(deletes); got != 1 {
		t.Errorf("expected 1 DELETE request, got %d", got)
	}
}

func TestServiceDeleteClearsIdWhenNotFound(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{"404"})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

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

func TestServiceDeleteRetriesWhileDynamicDestinationFallbacksRemain(t *testing.T) {
	api, deletes := newServiceDeleteTestServer(t, []string{
		`{"errors":[{"title":"Cannot delete record because dependent dynamic destination fallbacks exist","status":"422"}]}`,
	})
	d := resourceService().TestResourceData()
	d.SetId("service-1")

	diags := resourceServiceDelete(context.Background(), d, api)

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
