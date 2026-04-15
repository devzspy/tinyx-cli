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

var downloadsRegex = regexp.MustCompile(`(\d+)\s+(downloads?|accesses?)`)

func ParseLinkList(r io.Reader) ([]model.Link, error) {
	doc, err := NewDocument(r)
	if err != nil {
		return nil, err
	}

	var links []model.Link

	doc.Find(".link-card").Each(func(_ int, card *goquery.Selection) {
		l := model.Link{}

		// Type from data-type attribute
		if dt, exists := card.Attr("data-type"); exists {
			l.Type = model.ParseLinkType(dt)
		}

		// Active status from data-active attribute
		if da, exists := card.Attr("data-active"); exists {
			l.Active = da == "1"
		}

		// Code from the first button text (e.g. "/z8nxbr")
		codeBtn := card.Find("button").First()
		code := trimText(codeBtn)
		if strings.HasPrefix(code, "/") {
			l.Code = code
		}

		// Extract UUID from edit/logs links
		card.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
			href, _ := a.Attr("href")
			if strings.Contains(href, "/app/links/") {
				if match := uuidRegex.FindString(href); match != "" {
					l.UUID = match
				}
			}
		})
		// Also check delete form action
		if l.UUID == "" {
			card.Find("form[action]").Each(func(_ int, form *goquery.Selection) {
				action, _ := form.Attr("action")
				if match := uuidRegex.FindString(action); match != "" {
					l.UUID = match
				}
			})
		}

		// Parse the card text to extract target, downloads, expiry
		cardText := trimText(card)

		// Extract download/access count
		if matches := downloadsRegex.FindStringSubmatch(cardText); len(matches) >= 2 {
			if count, err := strconv.Atoi(matches[1]); err == nil {
				l.Downloads = count
			}
		}

		// Target: filename or URL shown in the card
		// Use data-search attribute which contains: "code target_url notes"
		if search, exists := card.Attr("data-search"); exists {
			parts := strings.Fields(search)
			// First part is the code, rest is the target info
			if len(parts) >= 2 {
				// Skip the code (first part), join remaining as target
				target := strings.Join(parts[1:], " ")
				target = strings.TrimSpace(target)
				if target != "" {
					l.Target = target
				}
			}
		}

		// Fallback: find target from leaf-level spans inside the card
		if l.Target == "" {
			typeText := l.Type.String()
			card.Find("div.flex-1 span, div.flex-1 > div > span").Each(func(_ int, s *goquery.Selection) {
				// Only match leaf elements (no children elements)
				if s.Children().Length() > 0 {
					return
				}
				t := trimText(s)
				if t == "" || t == "Active" || t == "Inactive" || t == typeText || t == l.Code {
					return
				}
				if downloadsRegex.MatchString(t) || t == "No expiry" || strings.Contains(t, "·") {
					return
				}
				if t == "Copy" || t == "QR Code" || t == "Logs" || t == "Edit" {
					return
				}
				if l.Target == "" && len(t) > 2 {
					l.Target = t
				}
			})
		}

		// Check expiry
		if strings.Contains(cardText, "No expiry") {
			l.Expiry = nil
		}
		// TODO: parse actual expiry dates if present

		if l.UUID != "" {
			links = append(links, l)
		}
	})

	return links, nil
}

func ParseLinkDetail(r io.Reader) (*model.Link, error) {
	doc, err := NewDocument(r)
	if err != nil {
		return nil, err
	}

	l := &model.Link{}

	main := doc.Find("main")

	// URL shown on the edit page — normalize to "/code" (no /x/ prefix)
	main.Find("a[href*='/x/']").Each(func(_ int, a *goquery.Selection) {
		code := strings.TrimPrefix(trimText(a), "https://tinyx.co/x/")
		code = strings.TrimPrefix(code, "/x/")
		code = strings.TrimPrefix(code, "/")
		if code == "" {
			href, _ := a.Attr("href")
			code = strings.TrimPrefix(href, "/x/")
			code = strings.TrimPrefix(code, "/")
		}
		if code != "" {
			l.Code = "/" + code
		}
	})

	// Extract UUID from form action
	main.Find("form[action]").Each(func(_ int, form *goquery.Selection) {
		action, _ := form.Attr("action")
		if strings.Contains(action, "/app/links/") {
			if match := uuidRegex.FindString(action); match != "" {
				l.UUID = match
			}
		}
	})

	// Parse key-value pairs
	allElements := main.Find("div, span, p")
	allElements.Each(func(i int, s *goquery.Selection) {
		text := trimText(s)
		switch text {
		case "File":
			next := allElements.Eq(i + 1)
			if next.Length() > 0 {
				t := trimText(next)
				if t != "" && t != "File Link" {
					l.Target = t
					l.Type = model.LinkTypeFile
				}
			}
		case "URL":
			// Check if this is a link detail label
			next := allElements.Eq(i + 1)
			if next.Length() > 0 {
				href := trimText(next)
				if strings.HasPrefix(href, "http") {
					l.Target = href
					l.Type = model.LinkTypeURL
				}
			}
		case "Downloads", "Views":
			next := allElements.Eq(i + 1)
			if next.Length() > 0 {
				if count, err := strconv.Atoi(trimText(next)); err == nil {
					l.Downloads = count
				}
			}
		case "Created":
			next := allElements.Eq(i + 1)
			if next.Length() > 0 {
				t := parseDate(trimText(next))
				if !t.IsZero() {
					l.CreatedAt = &t
				}
			}
		}
	})

	// Parse form fields for editable properties
	form := main.Find("form")

	// Detect link type and target from type-specific form fields.
	// This is more reliable than scanning label text which can collide
	// with other occurrences of the same word ("File", "URL") on the page.
	if redirect := form.Find("input[name='redirect_url']").First(); redirect.Length() > 0 {
		l.Type = model.LinkTypeURL
		if v, ok := redirect.Attr("value"); ok {
			l.Target = v
		}
	} else if fileSel := form.Find("select[name='file_id']").First(); fileSel.Length() > 0 {
		l.Type = model.LinkTypeFile
		sel := fileSel.Find("option[selected]").First()
		if sel.Length() > 0 {
			l.Target = trimText(sel)
		}
	} else if qm := form.Find("textarea[name='questionnaire_markdown']").First(); qm.Length() > 0 {
		l.Type = model.LinkTypeQuestionnaire
		l.Target = trimText(qm)
	} else if form.Find("input[name='require_encryption']").Length() > 0 {
		l.Type = model.LinkTypeUpload
	}

	// Status from select
	status := form.Find("select option[selected]")
	if status.Length() > 0 {
		val, _ := status.Attr("value")
		l.Active = val == "1"
	}

	// Password - check the hint text
	form.Find("div, span, p").Each(func(_ int, s *goquery.Selection) {
		text := trimText(s)
		if strings.Contains(text, "Not password-protected") {
			l.PasswordProtected = false
		} else if strings.Contains(text, "password-protected") || strings.Contains(text, "Password is set") {
			l.PasswordProtected = true
		}
	})

	// Notes from textarea
	form.Find("textarea, input[placeholder]").Each(func(_ int, s *goquery.Selection) {
		placeholder, _ := s.Attr("placeholder")
		val := trimText(s)
		if val == "" {
			val, _ = s.Attr("value")
		}
		switch {
		case strings.Contains(placeholder, "Internal notes"):
			l.Notes = val
		case strings.Contains(placeholder, "Public message"):
			l.Message = val
		}
	})

	// Max downloads
	form.Find("input[type='number']").Each(func(_ int, s *goquery.Selection) {
		val, _ := s.Attr("value")
		if val != "" {
			if n, err := strconv.Atoi(val); err == nil {
				l.MaxDownloads = &n
			}
		}
	})

	// Expiration from datetime-local input
	form.Find("input[type='datetime-local']").Each(func(_ int, s *goquery.Selection) {
		val, _ := s.Attr("value")
		if val != "" {
			if t, err := time.Parse("2006-01-02T15:04", val); err == nil {
				l.Expiry = &t
			}
		}
	})

	// Notify checkbox
	form.Find("input[type='checkbox']").Each(func(_ int, s *goquery.Selection) {
		_, checked := s.Attr("checked")
		// Look at the associated label
		parent := s.Parent()
		labelText := trimText(parent)
		if strings.Contains(labelText, "Notify") {
			l.NotifyOnActivity = checked
		}
	})

	return l, nil
}
