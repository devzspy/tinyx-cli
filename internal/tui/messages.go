package tui

import "github.com/devzspy/tinyx-cli/internal/model"

// CategoryChangedMsg is sent when the user selects a different sidebar category.
type CategoryChangedMsg struct {
	Category string
}

// ItemSelectedMsg is sent when the user moves to a different item in the list.
type ItemSelectedMsg struct {
	UUID     string
	Category string
}

// FilesLoadedMsg contains the result of fetching the file list.
type FilesLoadedMsg struct {
	Files []model.File
	Err   error
}

// LinksLoadedMsg contains the result of fetching the link list.
type LinksLoadedMsg struct {
	Links []model.Link
	Err   error
}

// FileDetailMsg contains the result of fetching a file's details.
type FileDetailMsg struct {
	File *model.File
	Err  error
}

// LinkDetailMsg contains the result of fetching a link's details.
type LinkDetailMsg struct {
	Link *model.Link
	Err  error
}

// AnalyticsMsg contains the result of fetching link analytics.
type AnalyticsMsg struct {
	Analytics *model.Analytics
	Err       error
}

// ErrorMsg represents a general error.
type ErrorMsg struct {
	Err error
}

// LoginSuccessMsg is sent after successful authentication.
type LoginSuccessMsg struct{}

// LoginErrorMsg is sent when authentication fails.
type LoginErrorMsg struct {
	Err error
}

// SessionExpiredMsg is sent when a request detects an expired session.
type SessionExpiredMsg struct{}

// CopiedMsg is sent after a URL is copied to the clipboard.
type CopiedMsg struct {
	URL string
}

// LinkCreatedMsg is sent after a new link is created successfully.
type LinkCreatedMsg struct {
	Link *model.Link
	Err  error
}

// CreateCancelledMsg is sent when the user cancels the create dialog.
type CreateCancelledMsg struct{}

// FileUploadedMsg is sent after an upload completes (or fails).
type FileUploadedMsg struct {
	File *model.File
	Err  error
}

// FileDownloadedMsg is sent after a download completes (or fails).
type FileDownloadedMsg struct {
	Path string
	Err  error
}
