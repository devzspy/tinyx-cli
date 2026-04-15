package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	accentColor    = lipgloss.Color("#7C3AED")
	dimColor       = lipgloss.Color("#6B7280")
	brightColor    = lipgloss.Color("#F9FAFB")
	errorColor     = lipgloss.Color("#EF4444")
	successColor   = lipgloss.Color("#10B981")
	warningColor   = lipgloss.Color("#F59E0B")
	borderColor    = lipgloss.Color("#374151")
	focusBorder    = lipgloss.Color("#7C3AED")
	surfaceColor   = lipgloss.Color("#1F2937")
	headerBgColor  = lipgloss.Color("#7C3AED")

	// Pane borders
	focusedBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(focusBorder)

	unfocusedBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor)

	// Sidebar styles
	sidebarTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(brightColor).
			Padding(0, 1)

	sidebarItem = lipgloss.NewStyle().
			Padding(0, 2)

	sidebarItemSelected = lipgloss.NewStyle().
				Foreground(accentColor).
				Bold(true).
				Padding(0, 1).
				PaddingLeft(1)

	sidebarItemNormal = lipgloss.NewStyle().
				Foreground(dimColor).
				Padding(0, 1).
				PaddingLeft(2)

	// Detail view styles
	detailLabel = lipgloss.NewStyle().
			Foreground(dimColor).
			Bold(true).
			Width(18)

	detailValue = lipgloss.NewStyle().
			Foreground(brightColor)

	detailHeader = lipgloss.NewStyle().
			Foreground(brightColor).
			Bold(true).
			Underline(true).
			MarginBottom(1)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(dimColor).
			Padding(0, 1)

	statusBarError = lipgloss.NewStyle().
			Foreground(errorColor).
			Padding(0, 1)

	// Login screen
	loginTitle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true).
			MarginBottom(1)

	loginLabel = lipgloss.NewStyle().
			Foreground(brightColor).
			Bold(true)

	// Item list
	itemTitle = lipgloss.NewStyle().
			Foreground(brightColor)

	itemDesc = lipgloss.NewStyle().
			Foreground(dimColor)

	itemSelected = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	// Badges
	badgeActive = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	badgeInactive = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	badgeType = lipgloss.NewStyle().
			Foreground(warningColor)

	_ = sidebarTitle
	_ = sidebarItem
	_ = surfaceColor
	_ = headerBgColor
	_ = badgeType
	_ = loginLabel
)
