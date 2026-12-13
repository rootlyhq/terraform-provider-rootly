package apiclient

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/rootlyhq/jsonapi"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

type Incident struct {
	ID              string                               `jsonapi:"primary,incidents"`
	Title           jsonapi.NullableAttr[string]         `jsonapi:"attr,title"`
	Kind            jsonapi.NullableAttr[string]         `jsonapi:"attr,kind"`
	Summary         jsonapi.NullableAttr[string]         `jsonapi:"attr,summary"`
	Status          jsonapi.NullableAttr[string]         `jsonapi:"attr,status"`
	Private         jsonapi.NullableAttr[bool]           `jsonapi:"attr,private"`
	PublicTitle     jsonapi.NullableAttr[string]         `jsonapi:"attr,public_title"`
	MutedServiceIds jsonapi.NullableAttr[[]string]       `jsonapi:"attr,muted_service_ids"`
	Labels          jsonapi.NullableAttr[map[string]any] `jsonapi:"attr,labels"`
	ScheduledFor    jsonapi.NullableAttr[string]         `jsonapi:"attr,scheduled_for"`
	ScheduledUntil  jsonapi.NullableAttr[string]         `jsonapi:"attr,scheduled_until"`
	StartedAt       jsonapi.NullableAttr[string]         `jsonapi:"attr,started_at"`
}

func decodeIncident(resp *http.Response, err error) (*Incident, error) {
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var out Incident
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetIncident(ctx context.Context, id string) (*Incident, error) {
	return decodeIncident(c.ClientWithResponses.GetIncident(ctx, id, nil))
}

func (c *Client) CreateIncident(ctx context.Context, req Incident) (*Incident, error) {
	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, &req); err != nil {
		return nil, err
	}
	return decodeIncident(c.ClientWithResponses.CreateIncidentWithBody(ctx, nil, "application/vnd.api+json", &buf))
}

func (c *Client) UpdateIncident(ctx context.Context, req Incident) (*Incident, error) {
	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, &req); err != nil {
		return nil, err
	}
	return decodeIncident(c.ClientWithResponses.UpdateIncidentWithBody(ctx, req.ID, "application/vnd.api+json", &buf))
}

func (c *Client) DeleteIncident(ctx context.Context, id string) error {
	httpResp, err := c.ClientWithResponses.DeleteIncident(ctx, id)
	if err != nil {
		return err
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode == http.StatusNotFound {
		return client.NotFoundError{}
	}
	return nil
}
