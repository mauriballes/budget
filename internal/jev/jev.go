package jev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Classifier interface {
	Classify(state string, categories map[string]string) (categoryName string, err error)
}

type Client struct {
	APIKey  string
	BaseURL string
	HTTP    *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		APIKey:  apiKey,
		BaseURL: "https://api.typesafe.ai/v1/systemone",
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) Classify(state string, categories map[string]string) (string, error) {
	if c.APIKey == "" {
		return "", fmt.Errorf("TYPESAFE_API_KEY not set")
	}
	if len(categories) == 0 {
		return "", fmt.Errorf("no categories")
	}
	body := map[string]any{
		"state": state,
		"model": "jev-latest",
		"questions": map[string]any{
			"category": map[string]any{
				"type":         "choice",
				"instructions": "Which budget category does this expense belong to? Notes and category names are often in Spanish (Bolivia). Match by meaning, not exact words: food, drinks, and groceries go to the food category; each category lists payees this person used for it before.",
				"criteria":     categories,
			},
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, c.BaseURL, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("jev status %d: %s", resp.StatusCode, string(b))
	}
	var out struct {
		Answers map[string]struct {
			Choice string `json:"choice"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", err
	}
	a, ok := out.Answers["category"]
	if !ok || a.Choice == "" {
		return "", fmt.Errorf("jev returned no choice")
	}
	return a.Choice, nil
}

type Fake struct {
	Choice string
	Err    error
}

func (f Fake) Classify(state string, categories map[string]string) (string, error) {
	if f.Err != nil {
		return "", f.Err
	}
	return f.Choice, nil
}
