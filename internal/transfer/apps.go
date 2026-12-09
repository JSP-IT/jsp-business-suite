package transfer

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Errors of the apps' export and import endpoints that the dashboard tells apart.
var (
	ErrNotSupported = errors.New("this app version has no export and import")
	ErrForbidden    = errors.New("not an administrator of the app")
	ErrUnavailable  = errors.New("app is not reachable")
	ErrInvalid      = errors.New("app gave an invalid answer")
	ErrAppTooLarge  = errors.New("the app's answer is too large")
)

// NotEmptyError is an app's refusal to import because it has data of its own.
type NotEmptyError struct{ Blocking map[string]int }

func (e *NotEmptyError) Error() string { return fmt.Sprintf("the app is not empty: %v", e.Blocking) }

// RejectedError is an app's refusal of the document (400): unsupported_format or invalid_document.
type RejectedError struct {
	Code   string
	Detail string
}

func (e *RejectedError) Error() string {
	return "the app refused the document: " + e.Code + " " + e.Detail
}

const (
	// MaxAppExport bounds one app's export document.
	MaxAppExport = 100 << 20
	maxStatus    = 1 << 20
)

// Export is an app's export document, checked, with the document itself kept as it came.
type Export struct {
	Format        string
	FormatVersion int
	Counts        map[string]int
	Document      json.RawMessage
}

// Accepts is a format an app can import, with its versions.
type Accepts struct {
	Format         string `json:"format"`
	FormatVersions []int  `json:"formatVersions"`
}

// Status is an app's answer to GET /api/suite/import.
type Status struct {
	Empty        bool           `json:"empty"`
	Blocking     map[string]int `json:"blocking"`
	Demo         bool           `json:"demo"`
	Accepts      []Accepts      `json:"accepts"`
	ImportedFrom *string        `json:"importedFrom"`
}

// Accept tells whether the app can import a document of the format and version.
func (s Status) Accept(format string, version int) bool {
	for _, a := range s.Accepts {
		if a.Format == format {
			for _, v := range a.FormatVersions {
				if v == version {
					return true
				}
			}
		}
	}
	return false
}

// Rewrite maps an old base URL to a new one.
type Rewrite struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// ImportResult is an app's answer to a successful import.
type ImportResult struct {
	Imported map[string]int `json:"imported"`
	Users    struct {
		Matched int `json:"matched"`
		Created int `json:"created"`
	} `json:"users"`
}

// Apps talks to the apps' export and import endpoints with the person's own access token.
type Apps struct {
	HTTP *http.Client
	// Timeout bounds one export or import; StatusTimeout one status request.
	Timeout       time.Duration
	StatusTimeout time.Duration
}

func (c *Apps) do(ctx context.Context, method, url, token, lang string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", lang)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return resp, nil
}

// commonStatus turns the answers every endpoint gives alike into errors.
func commonStatus(code int) error {
	switch {
	case code == http.StatusNotFound || code == http.StatusMethodNotAllowed:
		return ErrNotSupported
	case code == http.StatusForbidden:
		return ErrForbidden
	case code == http.StatusRequestEntityTooLarge:
		return ErrAppTooLarge
	}
	return fmt.Errorf("%w: status %d", ErrUnavailable, code)
}

func (c *Apps) timeout(t time.Duration, def time.Duration) time.Duration {
	if t == 0 {
		return def
	}
	return t
}

// Export asks the app at baseURL for its whole export document. appID is the id the app must give.
func (c *Apps) Export(ctx context.Context, baseURL, appID, token, lang string) (*Export, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout(c.Timeout, 5*time.Minute))
	defer cancel()
	resp, err := c.do(ctx, http.MethodGet, baseURL+"/api/suite/export", token, lang, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, commonStatus(resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxAppExport+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if len(body) > MaxAppExport {
		return nil, ErrAppTooLarge
	}
	var head struct {
		Contract      int            `json:"contract"`
		App           string         `json:"app"`
		Format        string         `json:"format"`
		FormatVersion int            `json:"formatVersion"`
		Counts        map[string]int `json:"counts"`
	}
	if err := json.Unmarshal(body, &head); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if head.Contract != 1 || head.App != appID || head.Format == "" || head.FormatVersion < 1 {
		return nil, fmt.Errorf("%w: contract %d, app %q, format %q %d", ErrInvalid, head.Contract, head.App, head.Format, head.FormatVersion)
	}
	if head.Counts == nil {
		head.Counts = map[string]int{}
	}
	return &Export{Format: head.Format, FormatVersion: head.FormatVersion, Counts: head.Counts, Document: body}, nil
}

// Status asks whether the app at baseURL can take an import.
func (c *Apps) Status(ctx context.Context, baseURL, appID, token, lang string) (*Status, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout(c.StatusTimeout, 20*time.Second))
	defer cancel()
	resp, err := c.do(ctx, http.MethodGet, baseURL+"/api/suite/import", token, lang, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, commonStatus(resp.StatusCode)
	}
	var answer struct {
		Contract int    `json:"contract"`
		App      string `json:"app"`
		Status
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxStatus)).Decode(&answer); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if answer.Contract != 1 || answer.App != appID {
		return nil, fmt.Errorf("%w: contract %d, app %q", ErrInvalid, answer.Contract, answer.App)
	}
	if answer.Blocking == nil {
		answer.Blocking = map[string]int{}
	}
	return &answer.Status, nil
}

// Import feeds the app's export document to the app at baseURL.
func (c *Apps) Import(ctx context.Context, baseURL, appID, token, lang, exportID string, document json.RawMessage,
	rewrites []Rewrite) (*ImportResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout(c.Timeout, 5*time.Minute))
	defer cancel()
	if rewrites == nil {
		rewrites = []Rewrite{}
	}
	head, err := json.Marshal(map[string]any{"contract": 1, "exportId": exportID})
	if err != nil {
		return nil, err
	}
	tail, err := json.Marshal(rewrites)
	if err != nil {
		return nil, err
	}
	// The document goes as it is, without a copy: {"contract":1,"exportId":"…","document":…,"urlRewrites":[…]}
	body := io.MultiReader(bytes.NewReader(head[:len(head)-1]), strings.NewReader(`,"document":`), bytes.NewReader(document),
		strings.NewReader(`,"urlRewrites":`), bytes.NewReader(tail), strings.NewReader("}"))
	resp, err := c.do(ctx, http.MethodPost, baseURL+"/api/suite/import", token, lang, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusConflict, http.StatusBadRequest:
		var refusal struct {
			Error    string         `json:"error"`
			Detail   string         `json:"detail"`
			Blocking map[string]int `json:"blocking"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, maxStatus)).Decode(&refusal); err != nil {
			return nil, fmt.Errorf("%w: status %d: %v", ErrInvalid, resp.StatusCode, err)
		}
		if resp.StatusCode == http.StatusConflict {
			return nil, &NotEmptyError{Blocking: refusal.Blocking}
		}
		return nil, &RejectedError{Code: clip(refusal.Error, 60), Detail: clip(refusal.Detail, 300)}
	default:
		return nil, commonStatus(resp.StatusCode)
	}
	var answer struct {
		Contract int    `json:"contract"`
		App      string `json:"app"`
		ImportResult
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxStatus)).Decode(&answer); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if answer.Contract != 1 || answer.App != appID {
		return nil, fmt.Errorf("%w: contract %d, app %q", ErrInvalid, answer.Contract, answer.App)
	}
	if answer.Imported == nil {
		answer.Imported = map[string]int{}
	}
	return &answer.ImportResult, nil
}

// clip shortens untrusted text for the page.
func clip(s string, n int) string {
	s = strings.ToValidUTF8(strings.TrimSpace(s), "")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// Rewrites maps the old installation's addresses (from the package's source) to this installation's: the
// dashboard's and every app's public base URL, where they differ. Longest first, as the apps apply them.
func Rewrites(src Source, portalURL string, apps map[string]string) []Rewrite {
	var out []Rewrite
	add := func(from, to string) {
		from, to = strings.TrimRight(from, "/"), strings.TrimRight(to, "/")
		if from == "" || to == "" || from == to {
			return
		}
		for _, r := range out {
			if r.From == from {
				return
			}
		}
		out = append(out, Rewrite{From: from, To: to})
	}
	for id, old := range src.Apps {
		add(old, apps[id])
	}
	add(src.PortalURL, portalURL)
	slices.SortFunc(out, func(a, b Rewrite) int {
		if c := cmp.Compare(len(b.From), len(a.From)); c != 0 {
			return c
		}
		return strings.Compare(a.From, b.From)
	})
	return out
}
