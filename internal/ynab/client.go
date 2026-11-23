// Package ynab reads a plan from the YNAB API and imports it into the ledger.
package ynab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client calls https://api.ynab.com/v1 with a personal access token.
// YNAB allows 200 requests per hour; an import needs one per plan plus one.
type Client struct {
	Token   string
	BaseURL string
	HTTP    *http.Client
}

func NewClient(token string) *Client {
	return &Client{Token: token, BaseURL: "https://api.ynab.com/v1", HTTP: &http.Client{Timeout: 60 * time.Second}}
}

// PlanSummary is one entry of GET /plans.
type PlanSummary struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	CurrencyFormat struct {
		ISOCode string `json:"iso_code"`
	} `json:"currency_format"`
}

func (c *Client) ListPlans() ([]PlanSummary, error) {
	var out struct {
		Data struct {
			Plans []PlanSummary `json:"plans"`
		} `json:"data"`
	}
	if err := c.get("/plans", &out); err != nil {
		return nil, err
	}
	return out.Data.Plans, nil
}

// GetPlan returns a whole plan: accounts, categories, transactions, months.
func (c *Client) GetPlan(id string) (*Plan, error) {
	var out struct {
		Data struct {
			Plan Plan `json:"plan"`
		} `json:"data"`
	}
	if err := c.get("/plans/"+id, &out); err != nil {
		return nil, err
	}
	return &out.Data.Plan, nil
}

func (c *Client) get(path string, dest any) error {
	req, err := http.NewRequest("GET", c.BaseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Name   string `json:"name"`
				Detail string `json:"detail"`
			} `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return fmt.Errorf("YNAB %s: %d %s %s", path, resp.StatusCode, e.Error.Name, e.Error.Detail)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}
