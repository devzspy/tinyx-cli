package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var categories = []string{
	"Files",
	"File Links",
	"URL Redirects",
	"Upload Links",
	"Questionnaires",
}

type SidebarModel struct {
	cursor  int
	width   int
	height  int
	focused bool
}

func NewSidebarModel() SidebarModel {
	return SidebarModel{
		cursor: 0,
	}
}

func (m SidebarModel) SelectedCategory() string {
	if m.cursor >= 0 && m.cursor < len(categories) {
		return categories[m.cursor]
	}
	return categories[0]
}

func (m SidebarModel) Update(msg tea.Msg) (SidebarModel, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
				return m, func() tea.Msg {
					return CategoryChangedMsg{Category: m.SelectedCategory()}
				}
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(categories)-1 {
				m.cursor++
				return m, func() tea.Msg {
					return CategoryChangedMsg{Category: m.SelectedCategory()}
				}
			}
		}
	}

	return m, nil
}

func (m SidebarModel) View() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(accentColor).
		Padding(0, 1).
		Render("tinyx-cli")

	var items string
	for i, cat := range categories {
		var line string
		if i == m.cursor {
			line = sidebarItemSelected.Render(fmt.Sprintf("▸ %s", cat))
		} else {
			line = sidebarItemNormal.Render(fmt.Sprintf("  %s", cat))
		}
		items += line + "\n"
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		title,
		"",
		items,
	)

	style := unfocusedBorder
	if m.focused {
		style = focusedBorder
	}

	return style.
		Width(m.width - 2). // account for border
		Height(m.height - 2).
		Render(content)
}
