package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type alertGroupOrderRequest struct {
	Data alertGroupOrderRequestData `json:"data"`
}

type alertGroupOrderRequestData struct {
	Type       string                    `json:"type"`
	Attributes alertGroupOrderAttributes `json:"attributes"`
}

type alertGroupOrderAttributes struct {
	AlertGroupIds []string `json:"alert_group_ids"`
}

// UpdateAlertGroupOrder puts the given alert groups in that evaluation order. The API rearranges them
// among the positions they already hold, so alert groups that are not listed keep their place.
func (c *Client) UpdateAlertGroupOrder(alertGroupIds []string) error {
	body, err := json.Marshal(alertGroupOrderRequest{
		Data: alertGroupOrderRequestData{
			Type:       "alert_group_orders",
			Attributes: alertGroupOrderAttributes{AlertGroupIds: alertGroupIds},
		},
	})
	if err != nil {
		return fmt.Errorf("Error marshaling alert group order: %w", err)
	}

	fullURL, err := url.JoinPath(c.Rootly.Server, "v1/alert_groups/order")
	if err != nil {
		return fmt.Errorf("Error joining URL path: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, fullURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to update alert group order: %w", err)
	}
	resp.Body.Close()

	return nil
}
