package scraper

import (
	"io"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func NewDocument(r io.Reader) (*goquery.Document, error) {
	return goquery.NewDocumentFromReader(r)
}

type Pagination struct {
	Current int
	Total   int
	Text    string // e.g. "Showing 1–10 of 25"
}

func ParsePagination(doc *goquery.Document) Pagination {
	p := Pagination{Current: 1, Total: 1}

	// Look for "Showing X–Y of Z" text
	doc.Find("main").Each(func(_ int, s *goquery.Selection) {
		s.Contents().Each(func(_ int, c *goquery.Selection) {
			text := strings.TrimSpace(c.Text())
			if strings.HasPrefix(text, "Showing") {
				p.Text = text
				// Parse "Showing 1–10 of 25"
				parts := strings.Split(text, " of ")
				if len(parts) == 2 {
					total, err := strconv.Atoi(strings.TrimSpace(parts[1]))
					if err == nil {
						p.Total = total
					}
				}
			}
		})
	})

	return p
}

func IsLoginPage(doc *goquery.Document) bool {
	// Check if the page has a login form
	return doc.Find("form[action*='/auth/login']").Length() > 0
}

func trimText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}
