package client

import (
	"fmt"
	"io"
	"net/url"
	"os"

	"github.com/devzspy/tinyx-cli/internal/model"
	"github.com/devzspy/tinyx-cli/internal/scraper"
)

func (c *Client) ListFiles(page int, search string) ([]model.File, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", fmt.Sprintf("%d", page))
	}
	if search != "" {
		params.Set("search", search)
	}

	u := c.url("/app/files")
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	resp, err := c.HTTP.Get(u)
	if err != nil {
		return nil, fmt.Errorf("fetching files: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d fetching files", resp.StatusCode)
	}

	return scraper.ParseFileList(resp.Body)
}

func (c *Client) GetFile(uuid string) (*model.File, error) {
	resp, err := c.HTTP.Get(c.url("/app/files/" + uuid))
	if err != nil {
		return nil, fmt.Errorf("fetching file detail: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d fetching file detail", resp.StatusCode)
	}

	f, err := scraper.ParseFileDetail(resp.Body)
	if err != nil {
		return nil, err
	}
	if f.UUID == "" {
		f.UUID = uuid
	}
	return f, nil
}

func (c *Client) DownloadFile(uuid string, destPath string) error {
	resp, err := c.HTTP.Get(c.url("/app/files/" + uuid + "/download"))
	if err != nil {
		return fmt.Errorf("downloading file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("unexpected status %d downloading file", resp.StatusCode)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}
