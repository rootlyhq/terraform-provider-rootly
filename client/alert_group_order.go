package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// alertGroupPositionsPageSize is the largest page the alert group list returns.
const alertGroupPositionsPageSize = 1000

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

type alertGroupPositionsPage struct {
	Data []struct {
		ID         string `json:"id"`
		Attributes struct {
			Position *int `json:"position"`
		} `json:"attributes"`
	} `json:"data"`
	Meta struct {
		NextPage *int `json:"next_page"`
	} `json:"meta"`
}

// UpdateAlertGroupOrder puts the given alert groups in that evaluation order. The API moves as few alert
// groups as possible, so alert groups that are not listed keep their place relative to the ones that don't move.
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

// ListAlertGroupPositions pages through the organization's alert groups and returns the positions of the
// given ones, keyed by lowercased ID. An alert group without a position gets 0. Paging stops once every
// given alert group has been found, so an ID missing from the result was not in the list.
func (c *Client) ListAlertGroupPositions(alertGroupIds []string) (map[string]int, error) {
	wanted := make(map[string]struct{}, len(alertGroupIds))
	for _, alertGroupId := range alertGroupIds {
		wanted[strings.ToLower(alertGroupId)] = struct{}{}
	}

	positions := make(map[string]int, len(wanted))
	for pageNumber := 1; len(positions) < len(wanted); {
		page, err := c.listAlertGroupPositionsPage(pageNumber)
		if err != nil {
			return nil, err
		}

		for _, item := range page.Data {
			alertGroupId := strings.ToLower(item.ID)
			if _, ok := wanted[alertGroupId]; !ok {
				continue
			}
			position := 0
			if item.Attributes.Position != nil {
				position = *item.Attributes.Position
			}
			positions[alertGroupId] = position
		}

		if len(page.Data) == 0 || page.Meta.NextPage == nil || *page.Meta.NextPage <= pageNumber {
			break
		}
		pageNumber = *page.Meta.NextPage
	}

	return positions, nil
}

func (c *Client) listAlertGroupPositionsPage(pageNumber int) (*alertGroupPositionsPage, error) {
	fullURL, err := url.JoinPath(c.Rootly.Server, "v1/alert_groups")
	if err != nil {
		return nil, fmt.Errorf("Error joining URL path: %w", err)
	}

	// Sort by ID, which never changes, so that paging doesn't skip alert groups that are reordered meanwhile.
	query := url.Values{}
	query.Set("page[number]", strconv.Itoa(pageNumber))
	query.Set("page[size]", strconv.Itoa(alertGroupPositionsPageSize))
	query.Set("sort", "id")

	req, err := http.NewRequest(http.MethodGet, fullURL+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to list alert groups: %w", err)
	}
	defer resp.Body.Close()

	var page alertGroupPositionsPage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("Error unmarshaling alert groups: %w", err)
	}

	return &page, nil
}
