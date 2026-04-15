package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devzspy/tinyx-cli/internal/client"
	"github.com/devzspy/tinyx-cli/internal/model"
)

// createStep tracks which step of the creation wizard we're on.
type createStep int

const (
	stepSelectType createStep = iota
	stepFillForm
)

// field indices for each link type's form
const (
	fieldCode         = 0
	fieldTarget       = 1
	fieldPassword     = 2
	fieldNotes        = 3
	fieldMessage      = 4
	fieldExpiry       = 5
	fieldMaxDownloads = 6
)

type CreateModel struct {
	client     *client.Client
	step       createStep
	linkType   model.LinkType
	typeCursor int
	width      int
	height     int

	// Form fields
	inputs     []textinput.Model
	labels     []string
	focusIndex int
	err        error
	submitting bool
}

var linkTypeChoices = []struct {
	label    string
	linkType model.LinkType
}{
	{"File Link", model.LinkTypeFile},
	{"URL Redirect", model.LinkTypeURL},
	{"Upload Link", model.LinkTypeUpload},
	{"Questionnaire", model.LinkTypeQuestionnaire},
}

func NewCreateModel(c *client.Client) CreateModel {
	return CreateModel{
		client:     c,
		step:       stepSelectType,
		typeCursor: 0,
	}
}

func (m *CreateModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m CreateModel) Update(msg tea.Msg) (CreateModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Escape cancels at any step
		if msg.String() == "esc" {
			return m, func() tea.Msg { return CreateCancelledMsg{} }
		}

		switch m.step {
		case stepSelectType:
			return m.updateTypeSelect(msg)
		case stepFillForm:
			return m.updateForm(msg)
		}

	case LinkCreatedMsg:
		m.submitting = false
		if msg.Err != nil {
			m.err = msg.Err
			return m, nil
		}
		// Success — the parent will handle this message
		return m, nil
	}

	return m, nil
}

func (m CreateModel) updateTypeSelect(msg tea.KeyMsg) (CreateModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Up):
		if m.typeCursor > 0 {
			m.typeCursor--
		}
	case key.Matches(msg, keys.Down):
		if m.typeCursor < len(linkTypeChoices)-1 {
			m.typeCursor++
		}
	case msg.String() == "enter":
		m.linkType = linkTypeChoices[m.typeCursor].linkType
		m.step = stepFillForm
		m.initForm()
		return m, m.inputs[0].Focus()
	}
	return m, nil
}

func (m *CreateModel) initForm() {
	switch m.linkType {
	case model.LinkTypeURL:
		m.labels = []string{"Custom Code", "Destination URL", "Password", "Notes", "Message", "Expiry", "Max Accesses"}
	case model.LinkTypeFile:
		m.labels = []string{"Custom Code", "File (name or UUID)", "Password", "Notes", "Message", "Expiry", "Max Downloads"}
	case model.LinkTypeUpload:
		m.labels = []string{"Custom Code", "Require Encryption (yes/no)", "Password", "Notes", "Message", "Expiry", "Max Uploads"}
	case model.LinkTypeQuestionnaire:
		m.labels = []string{"Custom Code", "Questionnaire (markdown)", "Password", "Notes", "Message", "Expiry", "Max Responses"}
	}

	m.inputs = make([]textinput.Model, len(m.labels))
	for i, label := range m.labels {
		ti := textinput.New()
		ti.CharLimit = 512
		ti.Width = 40
		switch i {
		case fieldCode:
			ti.Placeholder = "auto-generated if empty"
		case fieldTarget:
			switch m.linkType {
			case model.LinkTypeURL:
				ti.Placeholder = "https://example.com"
			case model.LinkTypeFile:
				ti.Placeholder = "file UUID (from Files list)"
			case model.LinkTypeUpload:
				ti.Placeholder = "yes / no"
			case model.LinkTypeQuestionnaire:
				ti.Placeholder = "markdown content"
			}
		case fieldPassword:
			ti.Placeholder = "leave empty for none"
			ti.EchoMode = textinput.EchoPassword
		case fieldNotes:
			ti.Placeholder = "internal notes"
		case fieldMessage:
			ti.Placeholder = "message for visitor"
		case fieldExpiry:
			ti.Placeholder = "YYYY-MM-DD HH:MM (optional)"
		case fieldMaxDownloads:
			ti.Placeholder = "unlimited if empty"
		}
		_ = label
		m.inputs[i] = ti
	}
	m.focusIndex = 0
}

func (m CreateModel) updateForm(msg tea.KeyMsg) (CreateModel, tea.Cmd) {
	switch msg.String() {
	case "tab", "down":
		m.inputs[m.focusIndex].Blur()
		m.focusIndex = (m.focusIndex + 1) % (len(m.inputs) + 1) // +1 for submit button
		if m.focusIndex < len(m.inputs) {
			return m, m.inputs[m.focusIndex].Focus()
		}
		return m, nil
	case "shift+tab", "up":
		m.inputs[m.focusIndex].Blur()
		m.focusIndex = (m.focusIndex - 1 + len(m.inputs) + 1) % (len(m.inputs) + 1)
		if m.focusIndex < len(m.inputs) {
			return m, m.inputs[m.focusIndex].Focus()
		}
		return m, nil
	case "enter":
		if m.submitting {
			return m, nil
		}
		// If on the submit "button" or pressing enter, submit the form
		if m.focusIndex == len(m.inputs) {
			return m.submit()
		}
		// Move to next field
		m.inputs[m.focusIndex].Blur()
		m.focusIndex++
		if m.focusIndex < len(m.inputs) {
			return m, m.inputs[m.focusIndex].Focus()
		}
		return m, nil
	default:
		// Forward to focused input
		if m.focusIndex < len(m.inputs) {
			var cmd tea.Cmd
			m.inputs[m.focusIndex], cmd = m.inputs[m.focusIndex].Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m CreateModel) submit() (CreateModel, tea.Cmd) {
	params := client.CreateLinkParams{
		Type:     m.linkType,
		Code:     m.inputs[fieldCode].Value(),
		Password: m.inputs[fieldPassword].Value(),
		Notes:    m.inputs[fieldNotes].Value(),
		Message:  m.inputs[fieldMessage].Value(),
		ExpiresAt: m.inputs[fieldExpiry].Value(),
		MaxCount: m.inputs[fieldMaxDownloads].Value(),
	}

	target := m.inputs[fieldTarget].Value()
	switch m.linkType {
	case model.LinkTypeURL:
		params.RedirectURL = target
	case model.LinkTypeFile:
		params.FileID = target
	case model.LinkTypeQuestionnaire:
		params.Questionnaire = target
	case model.LinkTypeUpload:
		// Upload links use the "target" slot for encryption toggle ("yes"/"no")
		if target == "yes" || target == "y" || target == "1" || target == "true" {
			params.Encrypted = true
		}
	}

	m.submitting = true
	m.err = nil

	c := m.client
	return m, func() tea.Msg {
		err := c.CreateLink(params)
		if err != nil {
			return LinkCreatedMsg{Err: err}
		}
		return LinkCreatedMsg{}
	}
}

func (m CreateModel) View() string {
	var content string

	switch m.step {
	case stepSelectType:
		content = m.viewTypeSelect()
	case stepFillForm:
		content = m.viewForm()
	}

	// Center the dialog in the available space
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentColor).
		Padding(1, 3).
		Width(60).
		Render(content)

	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		box,
	)
}

func (m CreateModel) viewTypeSelect() string {
	title := lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true).
		Render("  Create New Link")

	subtitle := lipgloss.NewStyle().
		Foreground(dimColor).
		Render("  Select link type:")

	var items string
	for i, choice := range linkTypeChoices {
		style := lipgloss.NewStyle().Foreground(dimColor).Padding(0, 2)
		if i == m.typeCursor {
			style = lipgloss.NewStyle().Foreground(accentColor).Bold(true).Padding(0, 1)
			items += style.Render("▸ " + choice.label) + "\n"
		} else {
			items += style.Render("  " + choice.label) + "\n"
		}
	}

	hint := lipgloss.NewStyle().
		Foreground(dimColor).
		Render("  ↑/↓ select · enter confirm · esc cancel")

	return lipgloss.JoinVertical(lipgloss.Left,
		"",
		title,
		"",
		subtitle,
		"",
		items,
		"",
		hint,
	)
}

func (m CreateModel) viewForm() string {
	typeName := linkTypeChoices[m.typeCursor].label
	title := lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true).
		Render(fmt.Sprintf("  New %s", typeName))

	var form string
	for i, label := range m.labels {
		labelStyle := lipgloss.NewStyle().Foreground(brightColor).Bold(true)
		if i == m.focusIndex {
			labelStyle = labelStyle.Foreground(accentColor)
		}
		form += labelStyle.Render(label) + "\n"
		form += m.inputs[i].View() + "\n\n"
	}

	// Submit button
	submitStyle := lipgloss.NewStyle().Foreground(dimColor)
	if m.focusIndex == len(m.inputs) {
		submitStyle = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	}
	form += submitStyle.Render("[ Submit ]") + "\n"

	var status string
	if m.submitting {
		status = lipgloss.NewStyle().Foreground(warningColor).Render("  Creating link...")
	} else if m.err != nil {
		status = lipgloss.NewStyle().Foreground(errorColor).Render("  " + m.err.Error())
	} else {
		status = lipgloss.NewStyle().Foreground(dimColor).Render("  tab/↓ next · esc cancel")
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		"",
		title,
		"",
		form,
		status,
	)
}
