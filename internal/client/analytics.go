package client

import (
	"fmt"

	"github.com/devzspy/tinyx-cli/internal/model"
	"github.com/devzspy/tinyx-cli/internal/scraper"
)

func (c *Client) GetAnalytics(uuid string) (*model.Analytics, error) {
	resp, err := c.HTTP.Get(c.url("/app/links/" + uuid + "/logs"))
	if err != nil {
		return nil, fmt.Errorf("fetching analytics: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d fetching analytics", resp.StatusCode)
	}

	return scraper.ParseAnalytics(resp.Body)
}
