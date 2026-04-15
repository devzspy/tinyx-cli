package scraper

import (
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/devzspy/tinyx-cli/internal/model"
)

var uuidRegex = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

func ParseFileList(r io.Reader) ([]model.File, error) {
	doc, err := NewDocument(r)
	if err != nil {
		return nil, err
	}

	var files []model.File

	doc.Find(".file-card").Each(func(_ int, card *goquery.Selection) {
		f := model.File{}

		// Extract name from the semibold span
		f.Name = trimText(card.Find(".text-sm.font-semibold"))

		// Extract sharing status from badge
		badge := trimText(card.Find(".rounded-full"))
		f.Sharing = badge
		if badge == "" {
			f.Sharing = "Public"
		}

		// Check encrypted from data attribute
		if enc, exists := card.Attr("data-encrypted"); exists && enc == "1" {
			f.Encrypted = true
		}

		// Extract metadata from the small text spans
		metaSpans := card.Find(".text-xs span")
		metaTexts := []string{}
		metaSpans.Each(func(_ int, s *goquery.Selection) {
			t := trimText(s)
			if t != "" && t != "·" {
				metaTexts = append(metaTexts, t)
			}
		})

		// Typically: size, username, date
		if len(metaTexts) >= 1 {
			f.Size = metaTexts[0]
		}
		if len(metaTexts) >= 2 {
			f.UploadedBy = metaTexts[1]
		}
		if len(metaTexts) >= 3 {
			f.Date = parseDate(metaTexts[2])
		}

		// Extract UUID from any link containing a UUID pattern
		card.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
			href, _ := a.Attr("href")
			if match := uuidRegex.FindString(href); match != "" {
				f.UUID = match
			}
		})
		// Also check form actions for UUID
		if f.UUID == "" {
			card.Find("form[action]").Each(func(_ int, form *goquery.Selection) {
				action, _ := form.Attr("action")
				if match := uuidRegex.FindString(action); match != "" {
					f.UUID = match
				}
			})
		}

		if f.UUID != "" {
			files = append(files, f)
		}
	})

	return files, nil
}

func ParseFileDetail(r io.Reader) (*model.File, error) {
	doc, err := NewDocument(r)
	if err != nil {
		return nil, err
	}

	f := &model.File{}

	// The file name is in the h1 heading
	f.Name = trimText(doc.Find("main h1"))

	// Extract key-value pairs from the detail page
	// The page has pairs of divs: label then value
	main := doc.Find("main")
	main.Children().Each(func(_ int, s *goquery.Selection) {
		text := trimText(s)
		switch text {
		case "Size":
			f.Size = trimText(s.Next())
		case "Type":
			f.ContentType = trimText(s.Next())
		case "Uploaded by":
			f.UploadedBy = trimText(s.Next())
		case "Date":
			f.Date = parseDate(trimText(s.Next()))
		case "Sharing":
			f.Sharing = trimText(s.Next())
		}
	})

	// Also try finding by looking at all text nodes in main
	if f.Size == "" {
		extractKeyValuePairs(main, f)
	}

	// Extract UUID from links on the page
	main.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		if strings.Contains(href, "/app/files/") {
			if match := uuidRegex.FindString(href); match != "" {
				f.UUID = match
			}
		}
	})

	return f, nil
}

func extractKeyValuePairs(main *goquery.Selection, f *model.File) {
	allDivs := main.Find("div, span, p")
	allDivs.Each(func(i int, s *goquery.Selection) {
		text := trimText(s)
		switch text {
		case "Size":
			next := allDivs.Eq(i + 1)
			if next.Length() > 0 {
				f.Size = trimText(next)
			}
		case "Type":
			next := allDivs.Eq(i + 1)
			if next.Length() > 0 {
				f.ContentType = trimText(next)
			}
		case "Uploaded by":
			next := allDivs.Eq(i + 1)
			if next.Length() > 0 {
				f.UploadedBy = trimText(next)
			}
		case "Date":
			next := allDivs.Eq(i + 1)
			if next.Length() > 0 {
				f.Date = parseDate(trimText(next))
			}
		case "Sharing":
			next := allDivs.Eq(i + 1)
			if next.Length() > 0 {
				f.Sharing = trimText(next)
			}
		}
	})
}

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	// Try common formats from tinyx.co: "Apr 10, 2026, 01:00 AM"
	formats := []string{
		"Jan 2, 2006, 03:04 PM",
		"Jan 02, 2006, 03:04 PM",
		"Jan 2, 2006",
		"2006-01-02",
		"2006-01-02T15:04:05Z",
	}
	for _, fmt := range formats {
		if t, err := time.Parse(fmt, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
