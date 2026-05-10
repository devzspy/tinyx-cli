package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/devzspy/tinyx-cli/internal/client"
)

func fetchFiles(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		files, err := c.ListFiles(1, "")
		return FilesLoadedMsg{Files: files, Err: err}
	}
}

func fetchLinks(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		links, err := c.ListLinks()
		return LinksLoadedMsg{Links: links, Err: err}
	}
}

func fetchFileDetail(c *client.Client, uuid string) tea.Cmd {
	return func() tea.Msg {
		file, err := c.GetFile(uuid)
		return FileDetailMsg{File: file, Err: err}
	}
}

func fetchLinkDetail(c *client.Client, uuid string) tea.Cmd {
	return func() tea.Msg {
		link, err := c.GetLink(uuid)
		return LinkDetailMsg{Link: link, Err: err}
	}
}

func fetchAnalytics(c *client.Client, uuid string) tea.Cmd {
	return func() tea.Msg {
		analytics, err := c.GetAnalytics(uuid)
		return AnalyticsMsg{Analytics: analytics, Err: err}
	}
}

// uploadFile drives the presigned-PUT handshake. Returns FileUploadedMsg.
func uploadFile(c *client.Client, localPath string) tea.Cmd {
	return func() tea.Msg {
		f, err := c.UploadFile(localPath)
		return FileUploadedMsg{File: f, Err: err}
	}
}

// downloadFile saves a file's bytes to destPath. Returns FileDownloadedMsg.
func downloadFile(c *client.Client, uuid, destPath string) tea.Cmd {
	return func() tea.Msg {
		err := c.DownloadFile(uuid, destPath)
		return FileDownloadedMsg{Path: destPath, Err: err}
	}
}
