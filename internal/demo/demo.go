// Package demo asks the apps to add, remove or report their example data (integration contract, "Demo data").
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Status is an app's answer: whether its example data is there and how many records it has.
type Status struct {
	Present bool `json:"present"`
	Items   int  `json:"items"`
}

// Errors the dashboard tells apart.
var (
	ErrNotSupported = errors.New("app has no example data")
	ErrForbidden    = errors.New("not an administrator of the app")
	ErrUnavailable  = errors.New("app is not reachable")
	ErrInvalid      = errors.New("app gave an invalid answer")
)

// The requests of the contract.
const (
	Get    = http.MethodGet
	Add    = http.MethodPost
	Remove = http.MethodDelete
)

const maxBody = 64 << 10

// Client talks to the apps' demo endpoints.
type Client struct {
	HTTP    *http.Client
	Timeout time.Duration
}

// Do sends one request (Get, Add or Remove) to the app at baseURL with the person's access token. Example data is
// written in lang, with "today" in the time zone tz.
func (c *Client) Do(ctx context.Context, method, baseURL, accessToken, lang, tz string) (Status, error) {
	if method != Get && method != Add && method != Remove {
		return Status{}, fmt.Errorf("demo: unknown request %q", method)
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	u := baseURL + "/api/suite/demo"
	if method == Add {
		u += "?" + url.Values{"tz": {tz}}.Encode()
	}
	// No body and no Content-Type: some app frameworks refuse an empty JSON body.
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return Status{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", lang)
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed:
		return Status{}, ErrNotSupported
	case resp.StatusCode == http.StatusForbidden:
		return Status{}, ErrForbidden
	case resp.StatusCode != http.StatusOK:
		return Status{}, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	var answer struct {
		Contract int     `json:"contract"`
		Demo     *Status `json:"demo"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&answer); err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if answer.Contract != 1 || answer.Demo == nil || answer.Demo.Items < 0 {
		return Status{}, fmt.Errorf("%w: contract %d", ErrInvalid, answer.Contract)
	}
	return *answer.Demo, nil
}
