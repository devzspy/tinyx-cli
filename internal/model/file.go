package model

import "time"

type File struct {
	UUID        string
	Name        string
	Size        string
	ContentType string
	UploadedBy  string
	Date        time.Time
	Sharing     string // "Private" or "Public"
	Encrypted   bool
}
