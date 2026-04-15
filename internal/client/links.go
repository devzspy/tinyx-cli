package client

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/devzspy/tinyx-cli/internal/model"
	"github.com/devzspy/tinyx-cli/internal/scraper"
)

// CreateLinkParams holds the fields for creating a new link.
type CreateLinkParams struct {
	Type          model.LinkType
	Code          string // custom_code — custom short code (optional)
	FileID        string // file_id — file UUID for file links
	RedirectURL   string // redirect_url — URL for url redirects
	Questionnaire string // questionnaire_markdown — markdown content for questionnaires
	Encrypted     bool   // require_encryption — upload links
	Password      string // password — optional password
	Notes         string // notes — internal notes
	Message       string // message — message shown to visitor
	ExpiresAt     string // expires_at — expiry datetime (YYYY-MM-DDTHH:MM)
	MaxCount      string // max_downloads / max_uploads / max_responses depending on type
	WebhookEnabled bool   // webhook_enabled — notify on activity
}

func (c *Client) ListLinks() ([]model.Link, error) {
	resp, err := c.HTTP.Get(c.url("/app/links"))
	if err != nil {
		return nil, fmt.Errorf("fetching links: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d fetching links", resp.StatusCode)
	}

	return scraper.ParseLinkList(resp.Body)
}

func (c *Client) GetLink(uuid string) (*model.Link, error) {
	resp, err := c.HTTP.Get(c.url("/app/links/" + uuid + "/edit"))
	if err != nil {
		return nil, fmt.Errorf("fetching link detail: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d fetching link detail", resp.StatusCode)
	}

	l, err := scraper.ParseLinkDetail(resp.Body)
	if err != nil {
		return nil, err
	}
	if l.UUID == "" {
		l.UUID = uuid
	}
	return l, nil
}

func (c *Client) CreateLink(params CreateLinkParams) error {
	// GET the create page first to establish any CSRF/session state
	getResp, err := c.HTTP.Get(c.url("/app/links/create"))
	if err != nil {
		return fmt.Errorf("fetching create page: %w", err)
	}
	io.Copy(io.Discard, getResp.Body)
	getResp.Body.Close()

	// Map link type to form value (matches hidden input "link_type")
	linkTypeStr := "url"
	switch params.Type {
	case model.LinkTypeFile:
		linkTypeStr = "file"
	case model.LinkTypeURL:
		linkTypeStr = "url"
	case model.LinkTypeUpload:
		linkTypeStr = "upload"
	case model.LinkTypeQuestionnaire:
		linkTypeStr = "questionnaire"
	}

	data := url.Values{
		"link_type": {linkTypeStr},
	}

	// Type-specific fields
	switch params.Type {
	case model.LinkTypeFile:
		if params.FileID != "" {
			data.Set("file_id", params.FileID)
		}
	case model.LinkTypeURL:
		if params.RedirectURL != "" {
			data.Set("redirect_url", params.RedirectURL)
		}
	case model.LinkTypeUpload:
		if params.Encrypted {
			data.Set("require_encryption", "1")
		}
	case model.LinkTypeQuestionnaire:
		if params.Questionnaire != "" {
			data.Set("questionnaire_markdown", params.Questionnaire)
		}
	}

	// Common fields
	if params.Code != "" {
		data.Set("custom_code", params.Code)
	}
	if params.Password != "" {
		data.Set("password", params.Password)
	}
	if params.Notes != "" {
		data.Set("notes", params.Notes)
	}
	if params.Message != "" {
		data.Set("message", params.Message)
	}
	if params.ExpiresAt != "" {
		data.Set("expires_at", params.ExpiresAt)
	}

	// Max count — field name depends on type
	if params.MaxCount != "" {
		switch params.Type {
		case model.LinkTypeFile:
			data.Set("max_downloads", params.MaxCount)
		case model.LinkTypeUpload:
			data.Set("max_uploads", params.MaxCount)
		case model.LinkTypeQuestionnaire:
			data.Set("max_responses", params.MaxCount)
		}
	}

	if params.WebhookEnabled {
		data.Set("webhook_enabled", "1")
	}

	req, err := http.NewRequest("POST", c.url("/app/links/create"),
		strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", c.BaseURL)
	req.Header.Set("Referer", c.url("/app/links/create"))

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("create link request failed: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	// A successful create typically redirects to the links page
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusSeeOther {
		return nil
	}

	return fmt.Errorf("create link failed (status %d)", resp.StatusCode)
}
