package client

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/devzspy/tinyx-cli/internal/model"
)

// TestInspectCreatePage dumps the form structure of /app/links/create so we
// can see the real field names the server expects.
func TestInspectCreatePage(t *testing.T) {
	username := os.Getenv("TINYX_USER")
	password := os.Getenv("TINYX_PASS")
	if username == "" || password == "" {
		t.Skip("Set TINYX_USER and TINYX_PASS to run live tests")
	}

	c, err := NewClient("https://tinyx.co")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if err := c.Login(username, password); err != nil {
		t.Fatalf("Login: %v", err)
	}

	resp, err := c.HTTP.Get(c.url("/app/links/create"))
	if err != nil {
		t.Fatalf("GET create: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %d, body size: %d\n", resp.StatusCode, len(body))

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	fmt.Println("\n=== FORMS ===")
	doc.Find("form").Each(func(i int, f *goquery.Selection) {
		action, _ := f.Attr("action")
		method, _ := f.Attr("method")
		fmt.Printf("Form %d: method=%s action=%s\n", i, method, action)

		f.Find("input, select, textarea, button").Each(func(_ int, inp *goquery.Selection) {
			tag := goquery.NodeName(inp)
			name, _ := inp.Attr("name")
			itype, _ := inp.Attr("type")
			value, _ := inp.Attr("value")
			placeholder, _ := inp.Attr("placeholder")
			id, _ := inp.Attr("id")
			required := ""
			if _, ok := inp.Attr("required"); ok {
				required = " REQUIRED"
			}
			checked := ""
			if _, ok := inp.Attr("checked"); ok {
				checked = " CHECKED"
			}
			selected := ""
			if _, ok := inp.Attr("selected"); ok {
				selected = " SELECTED"
			}
			fmt.Printf("  <%s name=%q type=%q id=%q value=%q placeholder=%q%s%s%s>\n",
				tag, name, itype, id, value, placeholder, required, checked, selected)
		})

		// Tabs / buttons that switch type
		f.Find("[data-type], [x-on\\:click], [\\@click]").Each(func(_ int, t *goquery.Selection) {
			dt, _ := t.Attr("data-type")
			click, _ := t.Attr("@click")
			if click == "" {
				click, _ = t.Attr("x-on:click")
			}
			text := strings.TrimSpace(t.Text())
			if len(text) > 60 {
				text = text[:60]
			}
			if dt != "" || click != "" {
				fmt.Printf("  tab/btn data-type=%q @click=%q text=%q\n", dt, click, text)
			}
		})
	})

	fmt.Println("\n=== ALIPINE/X-DATA REGIONS ===")
	doc.Find("[x-data]").Each(func(_ int, s *goquery.Selection) {
		xd, _ := s.Attr("x-data")
		if len(xd) > 200 {
			xd = xd[:200] + "..."
		}
		fmt.Printf("  x-data=%q\n", xd)
	})
	_ = body
}

// TestInspectEditPage dumps the form on the edit page of the first URL redirect.
func TestInspectEditPage(t *testing.T) {
	username := os.Getenv("TINYX_USER")
	password := os.Getenv("TINYX_PASS")
	if username == "" || password == "" {
		t.Skip("Set TINYX_USER and TINYX_PASS to run live tests")
	}
	c, _ := NewClient("https://tinyx.co")
	if err := c.Login(username, password); err != nil {
		t.Fatalf("Login: %v", err)
	}

	links, err := c.ListLinks()
	if err != nil {
		t.Fatalf("ListLinks: %v", err)
	}

	// Find a URL redirect
	var urlUUID string
	for _, l := range links {
		if l.Type == model.LinkTypeURL {
			urlUUID = l.UUID
			fmt.Printf("Inspecting URL redirect %s (target=%s)\n", l.Code, l.Target)
			break
		}
	}
	if urlUUID == "" {
		t.Skip("no URL redirect found")
	}

	resp, err := c.HTTP.Get(c.url("/app/links/" + urlUUID + "/edit"))
	if err != nil {
		t.Fatalf("GET edit: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(string(body)))

	doc.Find("form").Each(func(i int, f *goquery.Selection) {
		action, _ := f.Attr("action")
		fmt.Printf("Form %d: action=%s\n", i, action)
		f.Find("input, select, textarea").Each(func(_ int, inp *goquery.Selection) {
			tag := goquery.NodeName(inp)
			name, _ := inp.Attr("name")
			itype, _ := inp.Attr("type")
			value, _ := inp.Attr("value")
			fmt.Printf("  <%s name=%q type=%q value=%q>\n", tag, name, itype, value)
			if tag == "select" {
				inp.Find("option").Each(func(_ int, o *goquery.Selection) {
					val, _ := o.Attr("value")
					_, selected := o.Attr("selected")
					txt := strings.TrimSpace(o.Text())
					sel := ""
					if selected {
						sel = " SELECTED"
					}
					fmt.Printf("    option value=%q text=%q%s\n", val, txt, sel)
				})
			}
		})
	})
}

// TestLiveCreateURL actually creates a URL redirect to verify the form posts.
// Set TINYX_CREATE=1 to opt in (to avoid polluting the account on every run).
func TestLiveCreateURL(t *testing.T) {
	if os.Getenv("TINYX_CREATE") != "1" {
		t.Skip("Set TINYX_CREATE=1 to actually create a link")
	}
	username := os.Getenv("TINYX_USER")
	password := os.Getenv("TINYX_PASS")
	if username == "" || password == "" {
		t.Skip("Set TINYX_USER and TINYX_PASS")
	}
	c, _ := NewClient("https://tinyx.co")
	if err := c.Login(username, password); err != nil {
		t.Fatalf("Login: %v", err)
	}

	before, _ := c.ListLinks()
	fmt.Printf("Before: %d links\n", len(before))

	err := c.CreateLink(CreateLinkParams{
		Type:        model.LinkTypeURL,
		RedirectURL: "https://example.com/test-from-cli",
		Notes:       "created by tinyx-cli integration test",
	})
	if err != nil {
		t.Fatalf("CreateLink: %v", err)
	}

	after, _ := c.ListLinks()
	fmt.Printf("After: %d links\n", len(after))

	if len(after) <= len(before) {
		t.Fatalf("link count did not increase: %d -> %d", len(before), len(after))
	}

	// Find the new link
	for _, l := range after {
		if l.Target == "https://example.com/test-from-cli" {
			fmt.Printf("  New link: %s -> %s (UUID %s)\n", l.Code, l.Target, l.UUID)
			return
		}
	}
	fmt.Println("  Created but couldn't match by target")
}
