package client

import (
	"fmt"
	"os"
)

// Login signs the user in via the dashboard cookie session, then mints a
// long-lived API key (with all six scopes) using that session. Only the
// bearer token is retained for subsequent calls — the cookie is dropped.
//
// Re-running Login mints a NEW key each time. The previous key remains
// active in the user's account until explicitly revoked from the dashboard.
// The TUI uses a hostname-based key name so the user can spot it later.
func (c *Client) Login(username, password string) error {
	cookie, err := c.loginCookieSession(username, password)
	if err != nil {
		return err
	}

	host, _ := os.Hostname()
	if host == "" {
		host = "tui"
	}
	keyName := "tinyx-cli-tui (" + host + ")"

	scopes := []string{
		"links:read", "links:write",
		"files:read", "files:write",
		"webhooks:read", "webhooks:write",
	}
	token, err := c.mintAPIKeyWithCookie(cookie, keyName, scopes)
	if err != nil {
		// Surface the API's typed error so the TUI can render it.
		return fmt.Errorf("login succeeded but key mint failed: %w", err)
	}
	c.token = token
	return nil
}

// Logout drops the local bearer token. Note: the API key still exists
// server-side and must be revoked separately from the dashboard. We don't
// auto-revoke because Bearer tokens cannot revoke their own keys (by design
// — a leaked key shouldn't be able to clean up after itself).
func (c *Client) Logout() error {
	c.token = ""
	return nil
}

