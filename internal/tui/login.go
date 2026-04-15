package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devzspy/tinyx-cli/internal/client"
)

type LoginModel struct {
	client       *client.Client
	usernameInput textinput.Model
	passwordInput textinput.Model
	focusIndex   int // 0 = username, 1 = password
	err          error
	loading      bool
	width        int
	height       int
}

func NewLoginModel(c *client.Client) LoginModel {
	ui := textinput.New()
	ui.Placeholder = "you@example.com"
	ui.Focus()
	ui.CharLimit = 256
	ui.Width = 40

	pi := textinput.New()
	pi.Placeholder = "password"
	pi.EchoMode = textinput.EchoPassword
	pi.CharLimit = 256
	pi.Width = 40

	return LoginModel{
		client:        c,
		usernameInput: ui,
		passwordInput: pi,
		focusIndex:    0,
	}
}

func (m LoginModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab", "down":
			m.focusIndex = (m.focusIndex + 1) % 2
			cmd := m.applyFocus()
			return m, cmd
		case "shift+tab", "up":
			m.focusIndex = (m.focusIndex + 1) % 2
			cmd := m.applyFocus()
			return m, cmd
		case "enter":
			if m.loading {
				return m, nil
			}
			if m.focusIndex == 0 {
				// Move to password field
				m.focusIndex = 1
				cmd := m.applyFocus()
				return m, cmd
			}
			// Attempt login
			m.loading = true
			m.err = nil
			username := m.usernameInput.Value()
			password := m.passwordInput.Value()
			return m, func() tea.Msg {
				err := m.client.Login(username, password)
				if err != nil {
					return LoginErrorMsg{Err: err}
				}
				return LoginSuccessMsg{}
			}
		}

	case LoginSuccessMsg:
		m.loading = false
		return m, tea.Quit

	case LoginErrorMsg:
		m.loading = false
		m.err = msg.Err
		return m, nil
	}

	var cmd tea.Cmd
	if m.focusIndex == 0 {
		m.usernameInput, cmd = m.usernameInput.Update(msg)
	} else {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	}
	return m, cmd
}

func (m *LoginModel) applyFocus() tea.Cmd {
	if m.focusIndex == 0 {
		m.passwordInput.Blur()
		return m.usernameInput.Focus()
	}
	m.usernameInput.Blur()
	return m.passwordInput.Focus()
}

func (m LoginModel) View() string {
	title := loginTitle.Render("  tinyx-cli — Log In")

	form := fmt.Sprintf(
		"%s\n%s\n\n%s\n%s",
		lipgloss.NewStyle().Foreground(brightColor).Bold(true).Render("Username / Email"),
		m.usernameInput.View(),
		lipgloss.NewStyle().Foreground(brightColor).Bold(true).Render("Password"),
		m.passwordInput.View(),
	)

	var status string
	if m.loading {
		status = lipgloss.NewStyle().Foreground(warningColor).Render("  Logging in...")
	} else if m.err != nil {
		status = lipgloss.NewStyle().Foreground(errorColor).Render("  " + m.err.Error())
	} else {
		status = lipgloss.NewStyle().Foreground(dimColor).Render("  Press Enter to log in · Ctrl+C to quit")
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		"",
		title,
		"",
		form,
		"",
		status,
	)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentColor).
		Padding(1, 3).
		Width(50).
		Render(content)

	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		box,
	)
}
