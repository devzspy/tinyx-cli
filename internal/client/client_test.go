package client

import (
	"fmt"
	"os"
	"testing"
)

func TestLiveLogin(t *testing.T) {
	username := os.Getenv("TINYX_USER")
	password := os.Getenv("TINYX_PASS")
	if username == "" || password == "" {
		t.Skip("Set TINYX_USER and TINYX_PASS to run live tests")
	}

	c, err := NewClient("https://tinyx.co")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Test login
	fmt.Println("=== Login ===")
	err = c.Login(username, password)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	fmt.Println("OK")

	cookie := c.ExportSession()
	fmt.Printf("Session cookie: %s... (len=%d)\n", cookie[:min(20, len(cookie))], len(cookie))

	// Test auth check
	fmt.Println("\n=== Auth Check ===")
	if !c.IsAuthenticated() {
		t.Fatal("IsAuthenticated returned false after login")
	}
	fmt.Println("OK")

	// Test list files
	fmt.Println("\n=== List Files ===")
	files, err := c.ListFiles(1, "")
	if err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
	fmt.Printf("%d files\n", len(files))
	for _, f := range files {
		fmt.Printf("  - %-30s [%s] %-10s %s (UUID: %s)\n", f.Name, f.Size, f.Sharing, f.Date.Format("2006-01-02"), f.UUID)
	}

	// Test list links
	fmt.Println("\n=== List Links ===")
	links, err := c.ListLinks()
	if err != nil {
		t.Fatalf("ListLinks: %v", err)
	}
	fmt.Printf("%d links\n", len(links))
	for _, l := range links {
		status := "active"
		if !l.Active {
			status = "inactive"
		}
		fmt.Printf("  - %-10s [%-6s] %-8s -> %-30s (%d dl) UUID: %s\n", l.Code, l.Type, status, l.Target, l.Downloads, l.UUID)
	}

	// Test file detail
	if len(files) > 0 {
		fmt.Println("\n=== File Detail ===")
		detail, err := c.GetFile(files[0].UUID)
		if err != nil {
			t.Fatalf("GetFile: %v", err)
		}
		fmt.Printf("  Name:        %s\n", detail.Name)
		fmt.Printf("  Size:        %s\n", detail.Size)
		fmt.Printf("  Type:        %s\n", detail.ContentType)
		fmt.Printf("  Uploaded By: %s\n", detail.UploadedBy)
		fmt.Printf("  Date:        %s\n", detail.Date.Format("2006-01-02 15:04"))
		fmt.Printf("  Sharing:     %s\n", detail.Sharing)
		fmt.Printf("  Encrypted:   %v\n", detail.Encrypted)
	}

	// Test link detail
	if len(links) > 0 {
		fmt.Println("\n=== Link Detail ===")
		detail, err := c.GetLink(links[0].UUID)
		if err != nil {
			t.Fatalf("GetLink: %v", err)
		}
		fmt.Printf("  Code:        %s\n", detail.Code)
		fmt.Printf("  Type:        %s\n", detail.Type)
		fmt.Printf("  Active:      %v\n", detail.Active)
		fmt.Printf("  Target:      %s\n", detail.Target)
		fmt.Printf("  Downloads:   %d\n", detail.Downloads)
		fmt.Printf("  Password:    %v\n", detail.PasswordProtected)
		if detail.Expiry != nil {
			fmt.Printf("  Expiry:      %s\n", detail.Expiry.Format("2006-01-02 15:04"))
		} else {
			fmt.Printf("  Expiry:      none\n")
		}
		if detail.MaxDownloads != nil {
			fmt.Printf("  Max DL:      %d\n", *detail.MaxDownloads)
		} else {
			fmt.Printf("  Max DL:      unlimited\n")
		}
	}

	// Test analytics — use the link with most downloads
	bestLink := 0
	for i, l := range links {
		if l.Downloads > links[bestLink].Downloads {
			bestLink = i
		}
	}
	if len(links) > 0 {
		fmt.Printf("\n=== Analytics (%s) ===\n", links[bestLink].Code)
		a, err := c.GetAnalytics(links[bestLink].UUID)
		if err != nil {
			t.Fatalf("GetAnalytics: %v", err)
		}
		fmt.Printf("  Events:    %d\n", a.TotalEvents)
		fmt.Printf("  Unique IP: %d\n", a.UniqueIPs)
		fmt.Printf("  Countries: %d\n", a.Countries)
		fmt.Printf("  Log entries: %d\n", len(a.Events))
		for i, e := range a.Events {
			if i >= 3 {
				fmt.Printf("  ... and %d more\n", len(a.Events)-3)
				break
			}
			fmt.Printf("  - [%-16s] %s  %s (%s)\n", e.Type, e.Timestamp.Format("2006-01-02 15:04"), e.Location, e.Device)
		}
	}

	fmt.Println("\n=== All tests passed! ===")
}
