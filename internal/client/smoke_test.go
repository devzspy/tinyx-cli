package client

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/devzspy/tinyx-cli/internal/model"
)

// TestSmoke exercises every method of the API-backed client against a real
// deployed instance. Skipped unless TINYX_HOST + TINYX_TOKEN are both set.
//
//	TINYX_HOST=https://tinyx-ng-api-dev.31337.workers.dev \
//	TINYX_TOKEN=$(cat /tmp/alice-token) \
//	go test -run TestSmoke -v ./internal/client/
func TestSmoke(t *testing.T) {
	host := os.Getenv("TINYX_HOST")
	token := os.Getenv("TINYX_TOKEN")
	if host == "" || token == "" {
		t.Skip("set TINYX_HOST and TINYX_TOKEN to run smoke test")
	}

	c, err := NewClient(host)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.LoadSession(token)

	if !c.IsAuthenticated() {
		t.Fatalf("IsAuthenticated false after LoadSession — token rejected")
	}
	t.Log("✓ IsAuthenticated")

	links, err := c.ListLinks()
	if err != nil {
		t.Fatalf("ListLinks: %v", err)
	}
	t.Logf("✓ ListLinks → %d link(s)", len(links))

	files, err := c.ListFiles(1, "")
	if err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
	t.Logf("✓ ListFiles → %d file(s)", len(files))

	// Create a redirect link, fetch it, get analytics, delete via API directly
	// (the upstream client has no Delete; we hit the API directly here just
	// to clean up).
	created, err := createTempLink(c)
	if err != nil {
		t.Fatalf("CreateLink (URL): %v", err)
	}
	t.Logf("✓ CreateLink (URL) → code=%s", created.Code)

	got, err := c.GetLink(created.Code)
	if err != nil {
		t.Fatalf("GetLink: %v", err)
	}
	if got.Type != model.LinkTypeURL {
		t.Errorf("expected LinkTypeURL, got %v", got.Type)
	}
	if got.Target != "https://example.com/cli-tui-smoke" {
		t.Errorf("unexpected target %q", got.Target)
	}
	t.Log("✓ GetLink")

	an, err := c.GetAnalytics(created.Code)
	if err != nil {
		t.Fatalf("GetAnalytics: %v", err)
	}
	t.Logf("✓ GetAnalytics → %d events", an.TotalEvents)

	// Cleanup via direct API call (DELETE /api/v1/links/<code>) — keeping the
	// upstream client surface unchanged means there's no Delete in the
	// public API for this package; cleanup here is local.
	if err := c.doJSON("DELETE", "/api/v1/links/"+created.Code, nil, nil); err != nil {
		t.Errorf("cleanup DELETE: %v", err)
	}
	t.Log("✓ DELETE cleanup")

	// Upload roundtrip: write a temp file, upload it, list, download, diff.
	tmp, _ := os.CreateTemp("", "tinyx-up-*.txt")
	const payload = "tinyx-cli-tui upload roundtrip\n"
	tmp.WriteString(payload)
	tmp.Close()
	defer os.Remove(tmp.Name())

	uploaded, err := c.UploadFile(tmp.Name())
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	t.Logf("✓ UploadFile → fileId=%s name=%s size=%s", uploaded.UUID, uploaded.Name, uploaded.Size)

	dl, _ := os.CreateTemp("", "tinyx-dl-*.txt")
	dl.Close()
	defer os.Remove(dl.Name())
	if err := c.DownloadFile(uploaded.UUID, dl.Name()); err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}
	gotBytes, err := os.ReadFile(dl.Name())
	if err != nil {
		t.Fatalf("read downloaded: %v", err)
	}
	if string(gotBytes) != payload {
		t.Errorf("byte mismatch on roundtrip: got %q want %q", string(gotBytes), payload)
	} else {
		t.Logf("✓ Upload → Download → byte-perfect (%d bytes)", len(gotBytes))
	}

	// Verify a file roundtrip on any pre-existing file too.
	if len(files) > 0 {
		first := files[0]
		gf, err := c.GetFile(first.UUID)
		if err != nil {
			t.Fatalf("GetFile: %v", err)
		}
		if gf.UUID != first.UUID {
			t.Errorf("UUID drift on GetFile: %q vs %q", gf.UUID, first.UUID)
		}
		t.Logf("✓ GetFile → %s (%s)", gf.Name, gf.Size)
	}

	// Surface errors cleanly: a bogus link ID should produce a 404 ProblemDetails.
	if _, err := c.GetLink("bogus-id-that-does-not-exist"); err == nil {
		t.Errorf("expected error on missing link")
	} else if !strings.Contains(err.Error(), "Not Found") && !strings.Contains(err.Error(), "404") {
		t.Errorf("expected Not Found in error, got %q", err.Error())
	} else {
		t.Logf("✓ ProblemDetails surfaced: %v", err)
	}

	fmt.Println("\nAll smoke checks passed against", host)
}

func createTempLink(c *Client) (*model.Link, error) {
	if err := c.CreateLink(CreateLinkParams{
		Type:        model.LinkTypeURL,
		RedirectURL: "https://example.com/cli-tui-smoke",
		Notes:       "tinyx-cli-tui smoke test",
	}); err != nil {
		return nil, err
	}
	// CreateLink returns void in the upstream signature; fetch the most recent
	// link instead to get its code. The list is in created_at DESC order.
	links, err := c.ListLinks()
	if err != nil {
		return nil, err
	}
	for _, l := range links {
		if l.Target == "https://example.com/cli-tui-smoke" {
			return &l, nil
		}
	}
	return nil, fmt.Errorf("freshly created link not found in list")
}
