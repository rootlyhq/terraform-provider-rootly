package apiclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/rootlyhq/jsonapi"
)

type ScheduleRotation struct {
	ID                             string                                                               `jsonapi:"primary,schedule_rotations"`
	ScheduleId                     jsonapi.NullableAttr[string]                                         `jsonapi:"attr,schedule_id"`
	Name                           jsonapi.NullableAttr[string]                                         `jsonapi:"attr,name"`
	Position                       jsonapi.NullableAttr[int64]                                          `jsonapi:"attr,position"`
	ScheduleRotationableType       jsonapi.NullableAttr[string]                                         `jsonapi:"attr,schedule_rotationable_type"`
	ActiveAllWeek                  jsonapi.NullableAttr[bool]                                           `jsonapi:"attr,active_all_week"`
	ActiveDays                     jsonapi.NullableAttr[[]string]                                       `jsonapi:"attr,active_days"`
	ActiveTimeType                 jsonapi.NullableAttr[string]                                         `jsonapi:"attr,active_time_type"`
	TimeZone                       jsonapi.NullableAttr[string]                                         `jsonapi:"attr,time_zone"`
	StartTime                      jsonapi.NullableAttr[string]                                         `jsonapi:"attr,start_time"`
	EndTime                        jsonapi.NullableAttr[string]                                         `jsonapi:"attr,end_time"`
	ScheduleRotationableAttributes jsonapi.NullableAttr[ScheduleRotationScheduleRotationableAttributes] `jsonapi:"attr,schedule_rotationable_attributes"`
	ActiveTimeAttributes           jsonapi.NullableAttr[[]ScheduleRotationActiveTimeAttributes]         `jsonapi:"attr,active_time_attributes"`
	ScheduleRotationMembers        jsonapi.NullableAttr[[]ScheduleRotationMember]                       `jsonapi:"attr,schedule_rotation_members"`
}

// HACK: Request expects schedule_rotation_members as an attribute, but response returns it as a relationship.
type scheduleRotationInternal struct {
	ID                      string                   `jsonapi:"primary,schedule_rotations"`
	ScheduleRotationMembers []ScheduleRotationMember `jsonapi:"relation,schedule_rotation_members,omitempty"`
}

type ScheduleRotationScheduleRotationableAttributes struct {
	HandoffTime     jsonapi.NullableAttr[string] `jsonapi:"attr,handoff_time"`
	HandoffDay      jsonapi.NullableAttr[string] `jsonapi:"attr,handoff_day"`
	ShiftLength     jsonapi.NullableAttr[int64]  `jsonapi:"attr,shift_length"`
	ShiftLengthUnit jsonapi.NullableAttr[string] `jsonapi:"attr,shift_length_unit"`
}

type ScheduleRotationActiveTimeAttributes struct {
	StartTime jsonapi.NullableAttr[string] `jsonapi:"attr,start_time"`
	EndTime   jsonapi.NullableAttr[string] `jsonapi:"attr,end_time"`
}

type ScheduleRotationMember struct {
	ID         string                       `jsonapi:"primary,schedule_rotation_members"`
	MemberType jsonapi.NullableAttr[string] `jsonapi:"attr,member_type"`
	MemberID   jsonapi.NullableAttr[string] `jsonapi:"attr,member_id"`
	Position   jsonapi.NullableAttr[int64]  `jsonapi:"attr,position"`
}

func (c *Client) GetScheduleRotation(ctx context.Context, id string) (*ScheduleRotation, error) {
	httpResp, err := c.ClientWithResponses.GetScheduleRotation(ctx, id, func(ctx context.Context, req *http.Request) error {
		q := req.URL.Query()
		q.Add("include", "schedule_rotation_members")
		req.URL.RawQuery = q.Encode()
		return nil
	})
	if err != nil {
		return nil, err
	}

	defer httpResp.Body.Close()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var resp ScheduleRotation
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &resp); err != nil {
		return nil, err
	}

	// HACK
	var intResp scheduleRotationInternal
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &intResp); err != nil {
		return nil, err
	}
	resp.ScheduleRotationMembers = jsonapi.NewNullableAttrWithValue(intResp.ScheduleRotationMembers)

	return &resp, nil
}

func (c *Client) CreateScheduleRotation(ctx context.Context, req ScheduleRotation) (*ScheduleRotation, error) {
	scheduleId, err := req.ScheduleId.Get()
	if err != nil {
		return nil, fmt.Errorf("schedule_id: %w", err)
	}

	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, &req); err != nil {
		return nil, err
	}

	httpResp, err := c.ClientWithResponses.CreateScheduleRotationWithBody(ctx, scheduleId, "application/vnd.api+json", bytes.NewReader(buf.Bytes()), func(ctx context.Context, req *http.Request) error {
		q := req.URL.Query()
		q.Add("include", "schedule_rotation_members")
		req.URL.RawQuery = q.Encode()
		return nil
	})
	if err != nil {
		return nil, err
	}

	defer httpResp.Body.Close()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var resp ScheduleRotation
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &resp); err != nil {
		return nil, err
	}

	// HACK
	var intResp scheduleRotationInternal
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &intResp); err != nil {
		return nil, err
	}
	resp.ScheduleRotationMembers = jsonapi.NewNullableAttrWithValue(intResp.ScheduleRotationMembers)

	return &resp, nil
}

func (c *Client) UpdateScheduleRotation(ctx context.Context, req ScheduleRotation) (*ScheduleRotation, error) {
	// schedule_id is RequiresReplace, so never send it on update.
	req.ScheduleId.SetUnspecified()

	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, &req); err != nil {
		return nil, err
	}

	httpResp, err := c.ClientWithResponses.UpdateScheduleRotationWithBody(ctx, req.ID, "application/vnd.api+json", bytes.NewReader(buf.Bytes()), func(ctx context.Context, req *http.Request) error {
		q := req.URL.Query()
		q.Add("include", "schedule_rotation_members")
		req.URL.RawQuery = q.Encode()
		return nil
	})
	if err != nil {
		return nil, err
	}

	defer httpResp.Body.Close()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var resp ScheduleRotation
	if err := jsonapi.UnmarshalPayload(bytes.NewBuffer(body), &resp); err != nil {
		return nil, err
	}

	// HACK
	var intResp scheduleRotationInternal
	if err := jsonapi.UnmarshalPayload(bytes.NewBuffer(body), &intResp); err != nil {
		return nil, err
	}
	resp.ScheduleRotationMembers = jsonapi.NewNullableAttrWithValue(intResp.ScheduleRotationMembers)

	return &resp, nil
}
