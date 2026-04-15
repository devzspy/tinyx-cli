package model

import "time"

type LinkType int

const (
	LinkTypeFile LinkType = iota
	LinkTypeURL
	LinkTypeUpload
	LinkTypeQuestionnaire
)

func (lt LinkType) String() string {
	switch lt {
	case LinkTypeFile:
		return "File"
	case LinkTypeURL:
		return "URL"
	case LinkTypeUpload:
		return "Upload"
	case LinkTypeQuestionnaire:
		return "Questionnaire"
	default:
		return "Unknown"
	}
}

func ParseLinkType(s string) LinkType {
	switch s {
	case "file":
		return LinkTypeFile
	case "url":
		return LinkTypeURL
	case "upload":
		return LinkTypeUpload
	case "questionnaire":
		return LinkTypeQuestionnaire
	default:
		return LinkTypeURL
	}
}

type Link struct {
	UUID              string
	Code              string
	Type              LinkType
	Active            bool
	Target            string // filename or URL
	Downloads         int
	Expiry            *time.Time
	PasswordProtected bool
	Notes             string
	Message           string
	MaxDownloads      *int
	NotifyOnActivity  bool
	CreatedAt         *time.Time
}
