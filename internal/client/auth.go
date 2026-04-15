package client

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) Login(username, password string) error {
	// GET the login page first to establish any cookies
	getResp, err := c.HTTP.Get(c.url("/app/auth/login"))
	if err != nil {
		return fmt.Errorf("fetching login page: %w", err)
	}
	io.Copy(io.Discard, getResp.Body)
	getResp.Body.Close()

	data := url.Values{
		"username": {username},
		"password": {password},
	}

	req, err := http.NewRequest("POST", c.url("/app/auth/login"),
		strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("creating login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", c.BaseURL)
	req.Header.Set("Referer", c.url("/app/auth/login"))

	// Use a client that captures the final URL after redirects
	var finalURL string
	client := &http.Client{
		Jar:       c.HTTP.Jar,
		Transport: c.HTTP.Transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			finalURL = req.URL.String()
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	// If we were redirected to the dashboard, login succeeded
	if strings.Contains(finalURL, "/app/") && !strings.Contains(finalURL, "/auth/") {
		return nil
	}

	// Also check if the final response is the dashboard (after following redirects)
	if resp.StatusCode == http.StatusOK && !strings.Contains(resp.Request.URL.Path, "/auth/") {
		return nil
	}

	// If we ended up back at login, credentials were wrong
	if strings.Contains(finalURL, "/auth/login") || resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid credentials")
	}

	return fmt.Errorf("login failed (status %d)", resp.StatusCode)
}

func (c *Client) Logout() error {
	req, err := http.NewRequest("POST", c.url("/app/auth/logout"), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Origin", c.BaseURL)
	req.Header.Set("Referer", c.BaseURL+"/app/")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return nil
}
