// Package demo asks the apps to add, remove or report their example data (integration contract, "Demo data").
package demo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Status is an app's answer: whether its example data is there and how many records it has.
type Status struct {
	Present bool `json:"present"`
	Items   int  `json:"items"`
	// Records are the addresses of the example records that other apps' example data refers to, by the keys of the
	// contract, such as "quotation-clubroom". An app that has none leaves it out.
	Records map[string]string `json:"records,omitempty"`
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

const (
	maxBody    = 64 << 10
	maxRecords = 100
	maxURL     = 2000
)

var recordKey = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

// RecordsOf returns the records whose key is well formed and whose page is in the app at publicURL: an app can only
// give addresses of its own.
func (s Status) RecordsOf(publicURL string) map[string]string {
	out := map[string]string{}
	for k, u := range s.Records {
		if len(out) < maxRecords && recordKey.MatchString(k) && len(u) <= maxURL && strings.HasPrefix(u, publicURL+"/") {
			out[k] = u
		}
	}
	return out
}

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
	u := baseURL + "/api/suite/demo"
	if method == Add {
		u += "?" + url.Values{"tz": {tz}}.Encode()
	}
	// No body and no Content-Type: some app frameworks refuse an empty JSON body.
	return c.send(ctx, method, u, accessToken, lang, nil)
}

// Link gives the app at baseURL the addresses of the other apps' example records, for the links of its own.
func (c *Client) Link(ctx context.Context, baseURL, accessToken string, links map[string]string) error {
	body, err := json.Marshal(map[string]any{"links": links})
	if err != nil {
		return err
	}
	_, err = c.send(ctx, http.MethodPut, baseURL+"/api/suite/demo/links", accessToken, "en", body)
	return err
}

func (c *Client) send(ctx context.Context, method, u, accessToken, lang string, body []byte) (Status, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var payload io.Reader
	if body != nil {
		payload = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, payload)
	if err != nil {
		return Status{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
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
