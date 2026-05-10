// Package tui — single-textinput overlay used by the upload/download flows.
//
// Far simpler than the multi-field create dialog (which routes Tab/ShiftTab
// between fields). This is one input + Enter/Esc only. The caller decides
// what to do with the submitted value via the returned PromptSubmitMsg.
package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// PromptKind identifies which flow opened the prompt — the AppModel uses it
// to decide which command to dispatch on submit.
type PromptKind int

const (
	PromptUpload PromptKind = iota + 1
	PromptDownload
)

func (k PromptKind) String() string {
	switch k {
	case PromptUpload:
		return "upload"
	case PromptDownload:
		return "download"
	}
	return ""
}

// PromptSubmitMsg is sent when the user presses Enter on the prompt overlay.
type PromptSubmitMsg struct {
	Kind  PromptKind
	Value string
	// Context the AppModel passed in when opening the prompt — for
	// downloads, this carries the file UUID we're saving.
	Context string
}

// PromptCancelledMsg is sent on Esc or Ctrl+C inside the prompt.
type PromptCancelledMsg struct{}

// PromptModel is a minimal one-line textinput overlay.
type PromptModel struct {
	kind     PromptKind
	context  string // e.g. file UUID for downloads
	title    string
	hint     string
	input    textinput.Model
	width    int
	height   int
}

// NewPrompt constructs a fresh overlay. `placeholder` shows in the input
// before the user types; `seed` pre-fills the input (used by the download
// flow to suggest a sensible default save path).
func NewPrompt(kind PromptKind, title, hint, placeholder, seed, context string) PromptModel {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.SetValue(seed)
	ti.Focus()
	ti.CharLimit = 4096
	ti.Width = 60
	return PromptModel{
		kind:    kind,
		context: context,
		title:   title,
		hint:    hint,
		input:   ti,
	}
}

func (m *PromptModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	if w > 8 {
		m.input.Width = w - 8
	}
}

func (m PromptModel) Update(msg tea.Msg) (PromptModel, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc":
			return m, func() tea.Msg { return PromptCancelledMsg{} }
		case "enter":
			value := m.input.Value()
			kind := m.kind
			ctx := m.context
			return m, func() tea.Msg {
				return PromptSubmitMsg{Kind: kind, Value: value, Context: ctx}
			}
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m PromptModel) View() string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		Width(m.width - 4)

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	hintStyle := lipgloss.NewStyle().Faint(true)

	body := lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render(m.title),
		"",
		m.input.View(),
		"",
		hintStyle.Render(m.hint),
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box.Render(body))
}
