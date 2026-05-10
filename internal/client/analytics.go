package client

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/devzspy/tinyx-cli/internal/model"
)

// apiAccessLog mirrors the v1 schema. Field names match
// /api/v1/links/{idOrCode}/access-logs.
type apiAccessLog struct {
	ID          int    `json:"id"`
	LinkID      string `json:"linkId"`
	Action      string `json:"action"`
	Success     bool   `json:"success"`
	IPAddress   string `json:"ipAddress"`
	Country     string `json:"country"`
	City        string `json:"city"`
	Referrer    string `json:"referrer"`
	UserAgent   string `json:"userAgent"`
	DeviceType  string `json:"deviceType"`
	BrowserName string `json:"browserName"`
	OSName      string `json:"osName"`
	CreatedAt   string `json:"createdAt"`
}

type apiAccessLogList struct {
	Data       []apiAccessLog `json:"data"`
	Pagination struct {
		Cursor  *string `json:"cursor"`
		HasMore bool    `json:"hasMore"`
		Limit   int     `json:"limit"`
	} `json:"pagination"`
}

// GetAnalytics maps the API's access-log endpoint into the upstream's
// Analytics shape. Aggregates (TotalEvents / UniqueIPs / Countries) are
// computed client-side since the API doesn't pre-roll them.
//
// The detail.go view uses Analytics.LinkCode to render the section header.
// The API works on link id OR code, so we pass the uuid through and let
// the server resolve. The returned LinkCode is left empty here (the TUI
// already has the code on the parent Link object — detail.go doesn't read
// LinkCode out of Analytics).
func (c *Client) GetAnalytics(uuid string) (*model.Analytics, error) {
	var all []apiAccessLog
	cursor := ""
	for {
		path := "/api/v1/links/" + url.PathEscape(uuid) + "/access-logs?limit=100"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		var page apiAccessLogList
		if err := c.doJSON(http.MethodGet, path, nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Data...)
		if !page.Pagination.HasMore || page.Pagination.Cursor == nil {
			break
		}
		cursor = *page.Pagination.Cursor
		if len(all) > 5000 {
			break
		}
	}

	uniqueIPs := map[string]struct{}{}
	countries := map[string]struct{}{}
	events := make([]model.Event, 0, len(all))
	for _, l := range all {
		if l.IPAddress != "" {
			uniqueIPs[l.IPAddress] = struct{}{}
		}
		if l.Country != "" {
			countries[l.Country] = struct{}{}
		}
		events = append(events, model.Event{
			Type:      mapAction(l.Action, l.Success),
			Location:  joinNonEmpty(", ", l.City, l.Country),
			IP:        l.IPAddress,
			ASN:       "",
			Device:    joinNonEmpty(" / ", l.DeviceType, l.OSName, l.BrowserName),
			Colo:      "",
			TLS:       "",
			HTTP:      "",
			Language:  "",
			Referrer:  l.Referrer,
			Timestamp: parseAPITime(l.CreatedAt),
		})
	}

	return &model.Analytics{
		LinkCode:    "",
		TotalEvents: len(all),
		UniqueIPs:   len(uniqueIPs),
		Countries:   len(countries),
		Events:      events,
	}, nil
}

func mapAction(action string, success bool) string {
	switch action {
	case "redirect", "view", "download":
		if success {
			return strings.Title(action)
		}
		return strings.Title(action) + " Failed"
	case "password_attempt":
		if success {
			return "Password OK"
		}
		return "Password Failed"
	default:
		if !success {
			return action + " (failed)"
		}
		return action
	}
}

func joinNonEmpty(sep string, parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}
