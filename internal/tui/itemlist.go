package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devzspy/tinyx-cli/internal/model"
)

// ListItem is a generic item for the item list panel.
type ListItem struct {
	uuid     string
	title    string
	desc     string
	category string
}

type ItemListModel struct {
	items    []ListItem
	cursor   int
	width    int
	height   int
	focused  bool
	offset   int // scroll offset
	category string
}

func NewItemListModel() ItemListModel {
	return ItemListModel{}
}

func (m *ItemListModel) SetFiles(files []model.File) {
	m.items = make([]ListItem, len(files))
	for i, f := range files {
		m.items[i] = ListItem{
			uuid:     f.UUID,
			title:    f.Name,
			desc:     fmt.Sprintf("%s · %s", f.Size, f.Sharing),
			category: "Files",
		}
	}
	m.cursor = 0
	m.offset = 0
	m.category = "Files"
}

func (m *ItemListModel) SetLinks(links []model.Link, category string) {
	m.items = make([]ListItem, len(links))
	for i, l := range links {
		status := "Active"
		if !l.Active {
			status = "Inactive"
		}
		m.items[i] = ListItem{
			uuid:     l.UUID,
			title:    l.Code,
			desc:     fmt.Sprintf("%s · %s · %d hits", l.Type.String(), status, l.Downloads),
			category: category,
		}
	}
	m.cursor = 0
	m.offset = 0
	m.category = category
}

func (m ItemListModel) SelectedItem() *ListItem {
	if len(m.items) == 0 || m.cursor < 0 || m.cursor >= len(m.items) {
		return nil
	}
	return &m.items[m.cursor]
}

func (m ItemListModel) Update(msg tea.Msg) (ItemListModel, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
				m.ensureVisible()
				return m, m.emitSelection()
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.items)-1 {
				m.cursor++
				m.ensureVisible()
				return m, m.emitSelection()
			}
		}
	}

	return m, nil
}

func (m *ItemListModel) ensureVisible() {
	visibleLines := m.height - 4 // border + header
	if visibleLines < 1 {
		visibleLines = 1
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleLines {
		m.offset = m.cursor - visibleLines + 1
	}
}

func (m ItemListModel) emitSelection() tea.Cmd {
	item := m.SelectedItem()
	if item == nil {
		return nil
	}
	return func() tea.Msg {
		return ItemSelectedMsg{
			UUID:     item.uuid,
			Category: item.category,
		}
	}
}

func (m ItemListModel) View() string {
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(accentColor).
		Padding(0, 1).
		Render(m.category)

	visibleLines := m.height - 4
	if visibleLines < 1 {
		visibleLines = 1
	}

	var list string
	if len(m.items) == 0 {
		list = lipgloss.NewStyle().
			Foreground(dimColor).
			Padding(0, 1).
			Render("No items")
	} else {
		end := m.offset + visibleLines
		if end > len(m.items) {
			end = len(m.items)
		}
		visible := m.items[m.offset:end]
		for i, item := range visible {
			idx := m.offset + i
			var line string
			if idx == m.cursor {
				title := itemSelected.Render("▸ " + item.title)
				desc := lipgloss.NewStyle().Foreground(accentColor).Render("  " + item.desc)
				line = title + "\n" + desc
			} else {
				title := itemTitle.Render("  " + item.title)
				desc := itemDesc.Render("  " + item.desc)
				line = title + "\n" + desc
			}
			list += line + "\n"
		}
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		list,
	)

	style := unfocusedBorder
	if m.focused {
		style = focusedBorder
	}

	return style.
		Width(m.width - 2).
		Height(m.height - 2).
		Render(content)
}
