package client

import "testing"

func TestGetAsyncRuleCreationStatusReadsFailureMessage(t *testing.T) {
	c := buildClient(testRoundTripper{response: `{"status":"error","message":"Validation failed: Name can't be blank"}`})

	status, err := c.GetAsyncRuleCreationStatus("route-id", "request-id")
	if err != nil {
		t.Fatal(err)
	}
	if status.Error != "Validation failed: Name can't be blank" {
		t.Fatalf("expected the failure message, got %q", status.Error)
	}
}

func TestGetAsyncRuleCreationStatusKeepsError(t *testing.T) {
	c := buildClient(testRoundTripper{response: `{"error":"Missing required parameters"}`})

	status, err := c.GetAsyncRuleCreationStatus("route-id", "request-id")
	if err != nil {
		t.Fatal(err)
	}
	if status.Error != "Missing required parameters" {
		t.Fatalf("expected the error, got %q", status.Error)
	}
}
