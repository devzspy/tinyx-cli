// Package client is the data-layer adapter the TUI depends on. The upstream
// tinyx-cli scraped the dashboard HTML; this fork talks to the v1 REST API
// (`/api/v1/*`) instead, while preserving every method signature the TUI
// already calls so the TUI code is unmodified.
//
// The auth model uses two phases:
//
//  1. Login(username, password) — POSTs /app/auth/login (cookie session) to
//     verify the credentials, then mints a long-lived API key with full
//     scopes via POST /api/v1/account/keys (which itself requires the
//     cookie). The cookie is then DROPPED. Only the bearer token is kept.
//
//  2. Subsequent calls (ListLinks, ListFiles, etc.) attach the bearer token
//     as `Authorization: Bearer <token>`.
//
// LoadSession / ExportSession originally moved an opaque session cookie in
// and out of config.toml. They keep that exact contract — the value moved
// is now the bearer token. config.toml field name stays `cookie` so existing
// installs keep working without a migration.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const userAgent = "tinyx-cli/1.0 (+https://github.com/devzspy/tinyx-cli)"

type Client struct {
	HTTP    *http.Client
	BaseURL string

	// Bearer API token (txng_live_…). Empty until Login or LoadSession.
	token string
}

func NewClient(baseURL string) (*Client, error) {
	httpClient := &http.Client{
		Timeout: 60 * time.Second,
	}
	return &Client{
		HTTP:    httpClient,
		BaseURL: strings.TrimRight(baseURL, "/"),
	}, nil
}

// LoadSession restores a previously-saved bearer token (legacy field name
// "cookie" in config.toml — kept for compat with existing installs).
func (c *Client) LoadSession(token string) {
	c.token = strings.TrimSpace(token)
}

// ExportSession returns the bearer token for persistence. Returns "" if not
// yet logged in.
func (c *Client) ExportSession() string {
	return c.token
}

// IsAuthenticated probes /api/v1/account. Any 2xx means the token is valid.
func (c *Client) IsAuthenticated() bool {
	if c.token == "" {
		return false
	}
	req, err := http.NewRequest("GET", c.url("/api/v1/account"), nil)
	if err != nil {
		return false
	}
	c.applyAuth(req)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// ── internal helpers ─────────────────────────────────────────────────

func (c *Client) url(path string) string {
	return c.BaseURL + path
}

func (c *Client) applyAuth(req *http.Request) {
	req.Header.Set("User-Agent", userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json,application/problem+json")
	}
}

// problemDetails is the RFC 9457 error body the API returns on any non-2xx.
type problemDetails struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func (p *problemDetails) Error() string {
	if p.Detail != "" {
		return fmt.Sprintf("%d %s: %s", p.Status, p.Title, p.Detail)
	}
	return fmt.Sprintf("%d %s", p.Status, p.Title)
}

// doJSON is the workhorse — encodes body, attaches auth, decodes JSON OR
// problem+json, and surfaces the API's typed error message back to the TUI.
func (c *Client) doJSON(method, path string, body interface{}, out interface{}) error {
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.url(path), buf)
	if err != nil {
		return err
	}
	c.applyAuth(req)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		ct := resp.Header.Get("Content-Type")
		if strings.Contains(ct, "json") {
			var p problemDetails
			if json.Unmarshal(rb, &p) == nil && p.Status > 0 {
				return &p
			}
		}
		return fmt.Errorf("%d %s", resp.StatusCode, resp.Status)
	}
	if out == nil || len(rb) == 0 {
		return nil
	}
	return json.Unmarshal(rb, out)
}

// ── Login token-mint helpers used by auth.Login ──────────────────────

// loginCookieSession performs /app/auth/login and returns the session_token
// cookie that the dashboard issues. Used only inside Login() to bootstrap
// the API-key mint.
func (c *Client) loginCookieSession(username, password string) (string, error) {
	form := url.Values{}
	form.Set("username", username)
	form.Set("password", password)
	req, err := http.NewRequest("POST", c.url("/app/auth/login"), strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", c.BaseURL)
	req.Header.Set("User-Agent", userAgent)

	// Don't follow the post-success redirect — we only need the cookie.
	cli := *c.HTTP
	cli.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	// 200 = re-rendered login page → wrong creds. 302/303 = success.
	if resp.StatusCode == http.StatusOK {
		return "", fmt.Errorf("invalid credentials")
	}
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusSeeOther {
		return "", fmt.Errorf("login: unexpected %d", resp.StatusCode)
	}
	for _, ck := range resp.Cookies() {
		if ck.Name == "session_token" {
			return ck.Value, nil
		}
	}
	return "", fmt.Errorf("login: server returned no session_token cookie")
}

// mintAPIKeyWithCookie POSTs /api/v1/account/keys using the supplied session
// cookie (NOT the bearer token, since `keys.create` is cookie-only by design
// — leaked bearer tokens cannot mint persistent new keys).
func (c *Client) mintAPIKeyWithCookie(cookie string, name string, scopes []string) (string, error) {
	body, _ := json.Marshal(map[string]interface{}{"name": name, "scopes": scopes})
	req, err := http.NewRequest("POST", c.url("/api/v1/account/keys"), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.BaseURL)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json,application/problem+json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: cookie})

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		var p problemDetails
		if json.Unmarshal(rb, &p) == nil && p.Status > 0 {
			return "", &p
		}
		return "", fmt.Errorf("mint key: %d %s", resp.StatusCode, resp.Status)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rb, &out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", fmt.Errorf("mint key: empty token in response")
	}
	return out.Token, nil
}
