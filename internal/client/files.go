package client

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/devzspy/tinyx-cli/internal/model"
)

type apiFile struct {
	ID          string `json:"id"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	SizeBytes   int    `json:"sizeBytes"`
	IsEncrypted bool   `json:"isEncrypted"`
	IsComplete  bool   `json:"isComplete"`
	CreatedAt   string `json:"createdAt"`
}

type apiFileList struct {
	Data       []apiFile `json:"data"`
	Pagination struct {
		Cursor  *string `json:"cursor"`
		HasMore bool    `json:"hasMore"`
		Limit   int     `json:"limit"`
	} `json:"pagination"`
}

type apiDownload struct {
	URL         string `json:"url"`
	ExpiresAt   string `json:"expiresAt"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	SizeBytes   int    `json:"sizeBytes"`
}

func parseAPITime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func formatBytes(n int) string {
	const u = "BKMGT"
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	i := 0
	for v >= 1000 && i < len(u)-1 {
		v /= 1000
		i++
	}
	return fmt.Sprintf("%.1f %cB", v, u[i])
}

func apiFileToModel(f apiFile) model.File {
	return model.File{
		UUID:        f.ID,
		Name:        f.FileName,
		Size:        formatBytes(f.SizeBytes),
		ContentType: f.ContentType,
		// API doesn't expose uploader on /api/v1/files (always self).
		UploadedBy: "",
		Date:       parseAPITime(f.CreatedAt),
		// API doesn't surface is_shared on the file row today; default to Private.
		Sharing:   "Private",
		Encrypted: f.IsEncrypted,
	}
}

// ListFiles returns the calling user's files. Upstream paginated server-side
// via ?page=N + ?search=term; the new API uses cursor pagination and has no
// search, so we walk all pages here and filter client-side.
//
// `page` is honored only for compat — the TUI only ever calls ListFiles(1, …).
func (c *Client) ListFiles(page int, search string) ([]model.File, error) {
	_ = page // upstream-compat: server-side paging replaced with cursor walk
	var all []apiFile
	cursor := ""
	for {
		path := "/api/v1/files?limit=100"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		var pageResp apiFileList
		if err := c.doJSON(http.MethodGet, path, nil, &pageResp); err != nil {
			return nil, err
		}
		all = append(all, pageResp.Data...)
		if !pageResp.Pagination.HasMore || pageResp.Pagination.Cursor == nil {
			break
		}
		cursor = *pageResp.Pagination.Cursor
		if len(all) > 5000 {
			break // safety bound
		}
	}

	out := make([]model.File, 0, len(all))
	needle := strings.ToLower(strings.TrimSpace(search))
	for _, f := range all {
		if needle != "" && !strings.Contains(strings.ToLower(f.FileName), needle) {
			continue
		}
		out = append(out, apiFileToModel(f))
	}
	return out, nil
}

func (c *Client) GetFile(uuid string) (*model.File, error) {
	var f apiFile
	if err := c.doJSON(http.MethodGet, "/api/v1/files/"+url.PathEscape(uuid), nil, &f); err != nil {
		return nil, err
	}
	m := apiFileToModel(f)
	return &m, nil
}

type apiUploadStart struct {
	FileID        string         `json:"fileId"`
	CompleteToken string         `json:"completeToken"`
	Mode          string         `json:"mode"` // "single" | "multipart"
	PresignedURL  string         `json:"presignedUrl,omitempty"`
	PartURLs      []apiPartURL   `json:"partUrls,omitempty"`
	ChunkSize     int            `json:"chunkSize,omitempty"`
	ExpiresAt     string         `json:"expiresAt"`
}

type apiPartURL struct {
	PartNumber int    `json:"partNumber"`
	URL        string `json:"url"`
}

type apiPart struct {
	PartNumber int    `json:"partNumber"`
	ETag       string `json:"etag"`
}

// UploadFile streams a local file through the presigned-PUT handshake.
// The server picks single-PUT (≤100 MiB) or multipart (≥100 MiB) based on
// size; this client handles both transparently.
//
// Returns the new file's metadata so the TUI can refresh the list view.
func (c *Client) UploadFile(localPath string) (*model.File, error) {
	f, err := os.Open(localPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := int(st.Size())
	contentType := mimeFromExt(strings.ToLower(extOf(localPath)))
	fileName := baseOf(localPath)

	// 1. Start the upload.
	body := map[string]interface{}{
		"fileName":    fileName,
		"sizeBytes":   size,
		"contentType": contentType,
	}
	var start apiUploadStart
	if err := c.doJSON(http.MethodPost, "/api/v1/files/upload", body, &start); err != nil {
		return nil, err
	}

	if start.Mode == "single" {
		// 2a. PUT bytes to R2 directly.
		req, err := http.NewRequest(http.MethodPut, start.PresignedURL, f)
		if err != nil {
			return nil, err
		}
		req.ContentLength = int64(size)
		req.Header.Set("Content-Type", contentType)
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, fmt.Errorf("R2 PUT: %w", err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("R2 PUT returned %d (check R2 token bucket scope)", resp.StatusCode)
		}
	} else {
		// 2b. Multipart: walk parts, PUT each, collect ETags.
		parts := make([]apiPart, 0, len(start.PartURLs))
		buf := make([]byte, start.ChunkSize)
		for _, p := range start.PartURLs {
			n, err := io.ReadFull(f, buf)
			if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
				_ = c.abortMultipart(start.FileID, start.CompleteToken)
				return nil, fmt.Errorf("read part %d: %w", p.PartNumber, err)
			}
			etag, err := c.putPart(p.URL, buf[:n], n)
			if err != nil {
				_ = c.abortMultipart(start.FileID, start.CompleteToken)
				return nil, fmt.Errorf("part %d: %w", p.PartNumber, err)
			}
			parts = append(parts, apiPart{PartNumber: p.PartNumber, ETag: etag})
		}

		// 3a. Complete with the collected parts.
		completeBody := map[string]interface{}{
			"fileId":        start.FileID,
			"completeToken": start.CompleteToken,
			"parts":         parts,
		}
		var completed apiFile
		if err := c.doJSON(http.MethodPost, "/api/v1/files/upload/complete", completeBody, &completed); err != nil {
			return nil, err
		}
		m := apiFileToModel(completed)
		return &m, nil
	}

	// 3b. Single-PUT complete.
	completeBody := map[string]interface{}{
		"fileId":        start.FileID,
		"completeToken": start.CompleteToken,
	}
	var completed apiFile
	if err := c.doJSON(http.MethodPost, "/api/v1/files/upload/complete", completeBody, &completed); err != nil {
		return nil, err
	}
	m := apiFileToModel(completed)
	return &m, nil
}

// putPart uploads a single part and returns the ETag the server needs at
// CompleteMultipartUpload time.
func (c *Client) putPart(presignedURL string, body []byte, sizeBytes int) (string, error) {
	req, err := http.NewRequest(http.MethodPut, presignedURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.ContentLength = int64(sizeBytes)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("R2 part PUT failed: %d", resp.StatusCode)
	}
	etag := resp.Header.Get("ETag")
	if etag == "" {
		return "", fmt.Errorf("R2 part PUT did not return ETag (CORS expose_headers missing?)")
	}
	return etag, nil
}

func (c *Client) abortMultipart(fileID, completeToken string) error {
	body := map[string]interface{}{"fileId": fileID, "completeToken": completeToken}
	return c.doJSON(http.MethodPost, "/api/v1/files/upload/abort", body, nil)
}

// extOf extracts the lowercase extension (with leading dot) from a path. We
// avoid pulling in path/filepath to keep this file's import set minimal.
func extOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		switch p[i] {
		case '.':
			return p[i:]
		case '/', '\\':
			return ""
		}
	}
	return ""
}

func baseOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}

// mimeFromExt mirrors the cli-go helper. Unknown extensions get
// application/octet-stream so R2 accepts the upload.
func mimeFromExt(ext string) string {
	switch ext {
	case ".txt":
		return "text/plain"
	case ".md":
		return "text/markdown"
	case ".json":
		return "application/json"
	case ".html":
		return "text/html"
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".zip":
		return "application/zip"
	case ".tar":
		return "application/x-tar"
	case ".gz":
		return "application/gzip"
	case ".csv":
		return "text/csv"
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".mp3":
		return "audio/mpeg"
	}
	return "application/octet-stream"
}

// DownloadFile fetches the file via the presigned-GET handshake:
//
//	GET /api/v1/files/{id}/download   → JSON {url, …}
//	GET <url>                          → bytes (direct from R2)
//
// Streams the body to disk so memory stays bounded for large files.
func (c *Client) DownloadFile(uuid string, destPath string) error {
	var dl apiDownload
	if err := c.doJSON(http.MethodGet, "/api/v1/files/"+url.PathEscape(uuid)+"/download", nil, &dl); err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodGet, dl.URL, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("downloading file: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("R2 GET failed: %d %s", resp.StatusCode, resp.Status)
	}
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}
