package apiclient

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/rootlyhq/jsonapi"
)

func TestScheduleRotationScheduleIdOnlySentOnCreate(t *testing.T) {
	t.Parallel()

	bodies := map[string]map[string]any{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("%s: %v", r.Method, err)
		}
		bodies[r.Method] = body.Data.Attributes

		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, _ = w.Write([]byte(`{
			"data": {
				"id": "rot",
				"type": "schedule_rotations",
				"attributes": {
					"schedule_id": "sched",
					"name": "rotation",
					"active_days": ["M", "T"],
					"start_time": null,
					"schedule_rotationable_attributes": {"handoff_time": "09:00", "shift_length": 7},
					"active_time_attributes": [{"start_time": "09:00", "end_time": "17:00"}]
				},
				"relationships": {
					"schedule_rotation_members": {"data": [{"id": "m1", "type": "schedule_rotation_members"}]}
				}
			},
			"included": [
				{"id": "m1", "type": "schedule_rotation_members", "attributes": {"member_type": "User", "member_id": "42", "position": 1}}
			]
		}`))
	}))
	t.Cleanup(server.Close)

	_, apiClient, err := New(server.URL, "token", "test")
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	req := ScheduleRotation{
		ID:         "rot",
		ScheduleId: jsonapi.NewNullableAttrWithValue("sched"),
		Name:       jsonapi.NewNullableAttrWithValue("rotation"),
	}
	ctx := context.Background()
	created, err := apiClient.CreateScheduleRotation(ctx, req)
	if err != nil {
		t.Fatalf("CreateScheduleRotation: %v", err)
	}
	if _, err := apiClient.UpdateScheduleRotation(ctx, req); err != nil {
		t.Fatalf("UpdateScheduleRotation: %v", err)
	}

	if got := bodies[http.MethodPost]["schedule_id"]; got != "sched" {
		t.Errorf("create body schedule_id = %v, want sched", got)
	}
	if got, ok := bodies[http.MethodPut]["schedule_id"]; ok {
		t.Errorf("update body has schedule_id = %v, want it omitted", got)
	}
	if got := bodies[http.MethodPut]["name"]; got != "rotation" {
		t.Errorf("update body name = %v, want rotation", got)
	}
	if !req.ScheduleId.IsSpecified() {
		t.Errorf("UpdateScheduleRotation cleared the caller's schedule_id")
	}

	// The response decodes into the nullable fields, including nested ones.
	if !created.StartTime.IsNull() {
		t.Errorf("start_time: want null, got %v", created.StartTime)
	}
	if v, _ := created.ActiveDays.Get(); len(v) != 2 {
		t.Errorf("active_days = %v, want 2 days", v)
	}
	attrs, _ := created.ScheduleRotationableAttributes.Get()
	if v, _ := attrs.ShiftLength.Get(); v != 7 {
		t.Errorf("shift_length = %v, want 7", v)
	}
	if attrs.HandoffDay.IsSpecified() {
		t.Errorf("handoff_day: want unspecified, got %v", attrs.HandoffDay)
	}
	times, _ := created.ActiveTimeAttributes.Get()
	if len(times) != 1 || !reflect.DeepEqual(times[0].EndTime, jsonapi.NewNullableAttrWithValue("17:00")) {
		t.Errorf("active_time_attributes = %v", times)
	}
	members, _ := created.ScheduleRotationMembers.Get()
	if len(members) != 1 ||
		!reflect.DeepEqual(members[0].MemberID, jsonapi.NewNullableAttrWithValue("42")) ||
		!reflect.DeepEqual(members[0].Position, jsonapi.NewNullableAttrWithValue[int64](1)) {
		t.Errorf("schedule_rotation_members = %v", members)
	}
}
