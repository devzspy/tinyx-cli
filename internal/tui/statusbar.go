package tui

import "github.com/charmbracelet/lipgloss"

type StatusBarModel struct {
	message string
	isError bool
	width   int
}

func NewStatusBarModel() StatusBarModel {
	return StatusBarModel{}
}

func (m *StatusBarModel) SetMessage(msg string) {
	m.message = msg
	m.isError = false
}

func (m *StatusBarModel) SetError(msg string) {
	m.message = msg
	m.isError = true
}

func (m *StatusBarModel) Clear() {
	m.message = ""
	m.isError = false
}

func (m StatusBarModel) View() string {
	helpKeys := lipgloss.NewStyle().
		Foreground(dimColor).
		Render("tab:switch · j/k:nav · r:refresh · C:copy · N:new · U:upload · d:download · q:quit")

	var status string
	if m.message != "" {
		if m.isError {
			status = statusBarError.Render(m.message)
		} else {
			status = statusBarStyle.Render(m.message)
		}
	}

	left := helpKeys
	right := status

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}

	spacer := lipgloss.NewStyle().Width(gap).Render("")

	return lipgloss.JoinHorizontal(lipgloss.Top, left, spacer, right)
}
