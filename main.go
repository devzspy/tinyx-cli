package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/devzspy/tinyx-cli/internal/client"
	"github.com/devzspy/tinyx-cli/internal/config"
	"github.com/devzspy/tinyx-cli/internal/tui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	c, err := client.NewClient(cfg.Server.BaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating client: %v\n", err)
		os.Exit(1)
	}

	// Try to restore session from config
	authenticated := false
	if cfg.Session.Cookie != "" {
		c.LoadSession(cfg.Session.Cookie)
		if c.IsAuthenticated() {
			authenticated = true
		}
	}

	if !authenticated {
		// Run login TUI
		loginModel := tui.NewLoginModel(c)
		p := tea.NewProgram(loginModel, tea.WithAltScreen())
		finalModel, err := p.Run()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// Check if login was successful by checking the final message type
		_ = finalModel

		// Verify authentication after login TUI
		if !c.IsAuthenticated() {
			fmt.Fprintf(os.Stderr, "Authentication failed. Exiting.\n")
			os.Exit(1)
		}

		// Save session
		cfg.Session.Cookie = c.ExportSession()
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not save session: %v\n", err)
		}
	}

	// Run main app TUI
	appModel := tui.NewAppModel(c)
	p := tea.NewProgram(appModel, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Save session on exit
	cfg.Session.Cookie = c.ExportSession()
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not save session: %v\n", err)
	}
}
