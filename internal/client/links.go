package client

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/devzspy/tinyx-cli/internal/model"
)

// CreateLinkParams holds the fields for creating a new link. Field set is
// preserved verbatim from the upstream so the create.go TUI is unmodified.
type CreateLinkParams struct {
	Type           model.LinkType
	Code           string // custom_code — custom short code (optional)
	FileID         string // file_id — file UUID for file links
	RedirectURL    string // redirect_url — URL for url redirects
	Questionnaire  string // questionnaire_markdown — markdown content for questionnaires
	Encrypted      bool   // require_encryption — upload links
	Password       string // password — optional password
	Notes          string // notes — internal notes
	Message        string // message — message shown to visitor
	ExpiresAt      string // expires_at — expiry datetime (YYYY-MM-DDTHH:MM)
	MaxCount       string // max_downloads / max_uploads / max_responses depending on type
	WebhookEnabled bool   // webhook_enabled — notify on activity
}

type apiLink struct {
	ID              string  `json:"id"`
	Code            string  `json:"code"`
	Target          *string `json:"target"`
	FileID          *string `json:"fileId"`
	IsEncrypted     bool    `json:"isEncrypted"`
	EncryptionSalt  *string `json:"encryptionSalt"`
	IsUploadLink    bool    `json:"isUploadLink"`
	IsQuestionnaire bool    `json:"isQuestionnaire"`
	DisplayMode     string  `json:"displayMode"`
	Password        bool    `json:"password"`
	ExpiresAt       *string `json:"expiresAt"`
	MaxDownloads    *int    `json:"maxDownloads"`
	AccessCount     int     `json:"accessCount"`
	DownloadCount   int     `json:"downloadCount"`
	Notes           *string `json:"notes"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

type apiLinkList struct {
	Data       []apiLink `json:"data"`
	Pagination struct {
		Cursor  *string `json:"cursor"`
		HasMore bool    `json:"hasMore"`
		Limit   int     `json:"limit"`
	} `json:"pagination"`
}

func apiLinkToModel(l apiLink) model.Link {
	target := ""
	if l.Target != nil {
		target = *l.Target
	}
	notes := ""
	if l.Notes != nil {
		notes = *l.Notes
	}

	// Derive LinkType from the API's flags.
	t := model.LinkTypeURL
	switch {
	case l.IsQuestionnaire:
		t = model.LinkTypeQuestionnaire
	case l.IsUploadLink:
		t = model.LinkTypeUpload
	case l.FileID != nil:
		t = model.LinkTypeFile
		// For file links the upstream displays the file name; we don't have
		// it on the link row directly, so leave Target empty here. The TUI
		// only shows it in the list — detail view fetches the file
		// separately when needed.
		target = ""
	}

	createdAt := parseAPITime(l.CreatedAt)
	var createdAtPtr *time.Time
	if !createdAt.IsZero() {
		createdAtPtr = &createdAt
	}
	var expires *time.Time
	if l.ExpiresAt != nil {
		t := parseAPITime(*l.ExpiresAt)
		if !t.IsZero() {
			expires = &t
		}
	}

	return model.Link{
		UUID:              l.ID,
		Code:              l.Code,
		Type:              t,
		Active:            true, // API doesn't expose is_active today; default true
		Target:            target,
		Downloads:         l.DownloadCount,
		Expiry:            expires,
		PasswordProtected: l.Password,
		Notes:             notes,
		Message:           "",
		MaxDownloads:      l.MaxDownloads,
		NotifyOnActivity:  false, // API doesn't expose webhook_enabled on the link row today
		CreatedAt:         createdAtPtr,
	}
}

// ListLinks returns the calling user's links. Cursor-paginated under the hood.
func (c *Client) ListLinks() ([]model.Link, error) {
	var all []apiLink
	cursor := ""
	for {
		path := "/api/v1/links?limit=100"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		var page apiLinkList
		if err := c.doJSON(http.MethodGet, path, nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Data...)
		if !page.Pagination.HasMore || page.Pagination.Cursor == nil {
			break
		}
		cursor = *page.Pagination.Cursor
		if len(all) > 5000 {
			break // safety bound
		}
	}
	out := make([]model.Link, 0, len(all))
	for _, l := range all {
		out = append(out, apiLinkToModel(l))
	}
	return out, nil
}

func (c *Client) GetLink(uuid string) (*model.Link, error) {
	var l apiLink
	if err := c.doJSON(http.MethodGet, "/api/v1/links/"+url.PathEscape(uuid), nil, &l); err != nil {
		return nil, err
	}
	m := apiLinkToModel(l)
	return &m, nil
}

// CreateLink translates the upstream form-style params into the API's typed
// JSON request. Some link types upstream supported aren't yet exposed via
// /api/v1; we surface a clear error so the TUI can show it.
func (c *Client) CreateLink(params CreateLinkParams) error {
	body := map[string]interface{}{}

	switch params.Type {
	case model.LinkTypeURL:
		if params.RedirectURL == "" {
			return fmt.Errorf("redirect URL required")
		}
		body["target"] = params.RedirectURL
	case model.LinkTypeFile:
		if params.FileID == "" {
			return fmt.Errorf("file ID required")
		}
		body["fileId"] = params.FileID
	case model.LinkTypeUpload:
		body["isUploadLink"] = true
		if params.Encrypted {
			body["requireEncryption"] = true
		}
	case model.LinkTypeQuestionnaire:
		if params.Questionnaire == "" {
			return fmt.Errorf("questionnaire markdown required")
		}
		body["isQuestionnaire"] = true
		body["questionnaireMarkdown"] = params.Questionnaire
	default:
		return fmt.Errorf("unknown link type")
	}

	if params.Code != "" {
		body["code"] = params.Code
	}
	if params.Password != "" {
		body["password"] = params.Password
	}
	if params.Notes != "" {
		body["notes"] = params.Notes
	}
	if params.Message != "" {
		body["message"] = params.Message
	}
	if params.ExpiresAt != "" {
		// Upstream form sends "YYYY-MM-DDTHH:MM"; the API expects RFC 3339.
		// Append :00Z if there's no second/zone suffix already.
		v := params.ExpiresAt
		if len(v) == 16 { // YYYY-MM-DDTHH:MM
			v += ":00Z"
		}
		body["expiresAt"] = v
	}
	if params.MaxCount != "" {
		if n, err := strconv.Atoi(params.MaxCount); err == nil && n > 0 {
			switch params.Type {
			case model.LinkTypeFile:
				body["maxDownloads"] = n
			case model.LinkTypeUpload:
				body["maxUploads"] = n
			case model.LinkTypeQuestionnaire:
				body["maxResponses"] = n
			}
		}
	}
	if params.WebhookEnabled {
		body["webhookEnabled"] = true
	}
	// `Encrypted` for non-upload-link types still drops here: the v1 API
	// requires an explicit `encryptionSalt` (32 random bytes hex-encoded)
	// the upstream form doesn't capture. Encrypted links are still
	// dashboard-only for now; that lands when the TUI grows a
	// password-prompt + salt-generator dialog.

	var out struct{}
	return c.doJSON(http.MethodPost, "/api/v1/links", body, &out)
}
