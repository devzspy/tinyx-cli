package scraper

import (
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/devzspy/tinyx-cli/internal/model"
)

var (
	eventsRegex    = regexp.MustCompile(`(\d+)\s+events?`)
	uniqueIPRegex  = regexp.MustCompile(`(\d+)\s+unique\s+IPs?`)
	countriesRegex = regexp.MustCompile(`(\d+)\s+countr`)
)

func ParseAnalytics(r io.Reader) (*model.Analytics, error) {
	doc, err := NewDocument(r)
	if err != nil {
		return nil, err
	}

	a := &model.Analytics{}
	main := doc.Find("main")

	// Extract link code from the page
	a.LinkCode = trimText(main.Find("div").First())
	if !strings.HasPrefix(a.LinkCode, "/") {
		a.LinkCode = ""
	}

	// Parse summary stats from the subtitle text like "13 events · 3 unique IPs · 2 countries"
	main.Find("div, span, p").Each(func(_ int, s *goquery.Selection) {
		text := trimText(s)
		if eventsRegex.MatchString(text) {
			if matches := eventsRegex.FindStringSubmatch(text); len(matches) >= 2 {
				a.TotalEvents, _ = strconv.Atoi(matches[1])
			}
			if matches := uniqueIPRegex.FindStringSubmatch(text); len(matches) >= 2 {
				a.UniqueIPs, _ = strconv.Atoi(matches[1])
			}
			if matches := countriesRegex.FindStringSubmatch(text); len(matches) >= 2 {
				a.Countries, _ = strconv.Atoi(matches[1])
			}
		}
	})

	// Parse event log entries
	// Events appear as groups of metadata after the "Event Log" heading
	// Each event has: Type, Location, IP, ASN, Device, Colo, TLS, HTTP, Language, Time, Date
	eventTypes := map[string]bool{
		"Redirect":        true,
		"Password OK":     true,
		"Password Failed": true,
		"Download":        true,
		"Upload":          true,
		"View":            true,
	}

	// Find all text elements in main after "Event Log"
	var foundEventLog bool
	var currentEvent *model.Event
	var eventTexts []string

	main.Find("div, span, h2").Each(func(_ int, s *goquery.Selection) {
		text := trimText(s)
		if text == "Event Log" {
			foundEventLog = true
			return
		}
		if !foundEventLog {
			return
		}
		// Skip headings and count text
		if s.Is("h2") || strings.HasSuffix(text, "entries") {
			return
		}
		if text == "" {
			return
		}

		// If this text is an event type, it starts a new event
		if eventTypes[text] {
			if currentEvent != nil {
				a.Events = append(a.Events, *currentEvent)
			}
			currentEvent = &model.Event{Type: text}
			eventTexts = nil
			return
		}

		if currentEvent != nil {
			eventTexts = append(eventTexts, text)
			parseEventField(currentEvent, text, eventTexts)
		}
	})

	// Don't forget the last event
	if currentEvent != nil {
		a.Events = append(a.Events, *currentEvent)
	}

	return a, nil
}

func parseEventField(e *model.Event, text string, allTexts []string) {
	// Try to identify the field by its format
	switch {
	case isDateStr(text):
		// Combine with previous time if available
		if e.Timestamp.IsZero() {
			t, _ := time.Parse("2006-01-02", text)
			e.Timestamp = t
		} else {
			// Update the date portion
			d, _ := time.Parse("2006-01-02", text)
			if !d.IsZero() {
				e.Timestamp = time.Date(d.Year(), d.Month(), d.Day(),
					e.Timestamp.Hour(), e.Timestamp.Minute(), e.Timestamp.Second(),
					0, time.UTC)
			}
		}
	case isTimeStr(text):
		t, _ := time.Parse("15:04:05", text)
		if !t.IsZero() {
			e.Timestamp = time.Date(e.Timestamp.Year(), e.Timestamp.Month(), e.Timestamp.Day(),
				t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
		}
	case strings.Contains(text, "AS") && strings.Contains(text, "("):
		e.ASN = text
	case isIPAddress(text):
		e.IP = text
	case strings.HasPrefix(text, "TLS"):
		e.TLS = text
	case strings.HasPrefix(text, "HTTP"):
		e.HTTP = text
	case len(text) == 2 || len(text) == 5:
		// Could be language (en-US) or colo code (EWR)
		if strings.Contains(text, "-") && len(text) <= 6 {
			e.Language = text
		} else if len(text) == 3 {
			e.Colo = text
		}
	case text == "Desktop" || text == "Mobile" || text == "Bot" || text == "Tablet":
		e.Device = text
	case strings.Contains(text, ",") && (strings.Contains(text, "US") || strings.Contains(text, "MX") || strings.Contains(text, "UK")):
		e.Location = text
	case strings.HasPrefix(text, "http"):
		e.Referrer = text
	default:
		// If we don't have a location yet, this might be it
		if e.Location == "" && len(text) > 5 && strings.Contains(text, ",") {
			e.Location = text
		}
	}
}

func isDateStr(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func isTimeStr(s string) bool {
	_, err := time.Parse("15:04:05", s)
	return err == nil
}

func isIPAddress(s string) bool {
	// Simple check for IPv4 or IPv6
	return strings.Count(s, ".") == 3 || strings.Contains(s, ":")
}
