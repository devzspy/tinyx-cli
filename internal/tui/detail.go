package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devzspy/tinyx-cli/internal/model"
)

type DetailModel struct {
	file      *model.File
	link      *model.Link
	analytics *model.Analytics
	category  string
	width     int
	height    int
	focused   bool
	loading   bool
}

func NewDetailModel() DetailModel {
	return DetailModel{}
}

func (m *DetailModel) SetFile(f *model.File) {
	m.file = f
	m.link = nil
	m.analytics = nil
	m.loading = false
}

func (m *DetailModel) SetLink(l *model.Link) {
	m.link = l
	m.file = nil
	m.analytics = nil
	m.loading = false
}

func (m *DetailModel) SetAnalytics(a *model.Analytics) {
	m.analytics = a
	m.loading = false
}

func (m *DetailModel) SetLoading(loading bool) {
	m.loading = loading
}

func (m *DetailModel) Clear() {
	m.file = nil
	m.link = nil
	m.analytics = nil
	m.loading = false
}

func (m DetailModel) Update(msg tea.Msg) (DetailModel, tea.Cmd) {
	return m, nil
}

func (m DetailModel) View() string {
	var content string

	if m.loading {
		content = lipgloss.NewStyle().
			Foreground(warningColor).
			Padding(1, 1).
			Render("Loading...")
	} else if m.file != nil {
		content = m.renderFileDetail()
	} else if m.link != nil {
		content = m.renderLinkDetail()
	} else {
		content = lipgloss.NewStyle().
			Foreground(dimColor).
			Padding(1, 1).
			Render("Select an item to view details")
	}

	style := unfocusedBorder
	if m.focused {
		style = focusedBorder
	}

	return style.
		Width(m.width - 2).
		Height(m.height - 2).
		Render(content)
}

func (m DetailModel) renderFileDetail() string {
	f := m.file
	header := detailHeader.Render(f.Name)

	encrypted := "No"
	if f.Encrypted {
		encrypted = "Yes"
	}

	dateStr := "Unknown"
	if !f.Date.IsZero() {
		dateStr = f.Date.Format("Jan 2, 2006 03:04 PM")
	}

	rows := []struct{ label, value string }{
		{"Name", f.Name},
		{"File Size", f.Size},
		{"Date Uploaded", dateStr},
		{"Private/Encrypted", fmt.Sprintf("%s / %s", f.Sharing, encrypted)},
		{"Content Type", f.ContentType},
		{"Sharing Status", f.Sharing},
		{"Uploaded By", f.UploadedBy},
	}

	var detail string
	for _, r := range rows {
		if r.value == "" {
			continue
		}
		label := detailLabel.Render(r.label)
		value := detailValue.Render(r.value)
		detail += label + value + "\n"
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		detail,
	)
}

func (m DetailModel) renderLinkDetail() string {
	l := m.link

	header := detailHeader.Render(l.Code)

	status := badgeActive.Render("Active")
	if !l.Active {
		status = badgeInactive.Render("Inactive")
	}

	expiry := "No expiry"
	if l.Expiry != nil {
		expiry = l.Expiry.Format("Jan 2, 2006 03:04 PM")
	}

	passwordStr := "No"
	if l.PasswordProtected {
		passwordStr = "Yes"
	}

	maxDl := "Unlimited"
	if l.MaxDownloads != nil {
		maxDl = fmt.Sprintf("%d", *l.MaxDownloads)
	}

	createdStr := ""
	if l.CreatedAt != nil {
		createdStr = l.CreatedAt.Format("Jan 2, 2006 03:04 PM")
	}

	// Build rows based on link type
	var rows []struct{ label, value string }

	rows = append(rows, struct{ label, value string }{"Link", "https://tinyx.co/x" + l.Code})
	rows = append(rows, struct{ label, value string }{"Type", l.Type.String()})
	rows = append(rows, struct{ label, value string }{"Status", status})

	// Use type-specific labels for the target
	switch l.Type {
	case model.LinkTypeURL:
		rows = append(rows, struct{ label, value string }{"Redirects To", l.Target})
		rows = append(rows, struct{ label, value string }{"Accesses", fmt.Sprintf("%d", l.Downloads)})
	case model.LinkTypeFile:
		rows = append(rows, struct{ label, value string }{"File", l.Target})
		rows = append(rows, struct{ label, value string }{"Downloads", fmt.Sprintf("%d", l.Downloads)})
	case model.LinkTypeUpload:
		rows = append(rows, struct{ label, value string }{"Target", l.Target})
		rows = append(rows, struct{ label, value string }{"Uploads", fmt.Sprintf("%d", l.Downloads)})
	case model.LinkTypeQuestionnaire:
		rows = append(rows, struct{ label, value string }{"Target", l.Target})
		rows = append(rows, struct{ label, value string }{"Responses", fmt.Sprintf("%d", l.Downloads)})
	default:
		rows = append(rows, struct{ label, value string }{"Target", l.Target})
		rows = append(rows, struct{ label, value string }{"Downloads", fmt.Sprintf("%d", l.Downloads)})
	}

	rows = append(rows, struct{ label, value string }{"Expiration", expiry})
	rows = append(rows, struct{ label, value string }{"Password", passwordStr})
	rows = append(rows, struct{ label, value string }{"Max Downloads", maxDl})
	rows = append(rows, struct{ label, value string }{"Created", createdStr})
	rows = append(rows, struct{ label, value string }{"Notes", l.Notes})
	rows = append(rows, struct{ label, value string }{"Message", l.Message})

	var detail string
	for _, r := range rows {
		if r.value == "" {
			continue
		}
		label := detailLabel.Render(r.label)
		value := detailValue.Render(r.value)
		detail += label + value + "\n"
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		detail,
	)
}
