package tui

import (
	"os"
	"path/filepath"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devzspy/tinyx-cli/internal/client"
	"github.com/devzspy/tinyx-cli/internal/model"
)

const (
	paneSidebar  = 0
	paneItemList = 1
	paneDetail   = 2

	sidebarWidth = 22
)

type AppModel struct {
	client    *client.Client
	sidebar   SidebarModel
	itemList  ItemListModel
	detail    DetailModel
	statusBar StatusBarModel

	focusedPane int
	width       int
	height      int

	// Cached data
	cachedFiles []model.File
	cachedLinks []model.Link

	// State
	ready     bool
	creating  bool
	create    CreateModel
	prompting bool
	prompt    PromptModel
}

func NewAppModel(c *client.Client) AppModel {
	sidebar := NewSidebarModel()
	sidebar.focused = true

	return AppModel{
		client:      c,
		sidebar:     sidebar,
		itemList:    NewItemListModel(),
		detail:      NewDetailModel(),
		statusBar:   NewStatusBarModel(),
		focusedPane: paneSidebar,
	}
}

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		fetchFiles(m.client),
		fetchLinks(m.client),
	)
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Single-line prompt overlay (upload / download). Routed first so its
	// Esc handler fires before the create dialog's, and so Tab/Enter keys
	// don't fall through to global handlers.
	if m.prompting {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.updatePaneSizes()
			m.prompt.SetSize(m.width, m.height)
			return m, nil
		case tea.KeyMsg:
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		case PromptCancelledMsg:
			m.prompting = false
			m.statusBar.Clear()
			return m, nil
		case PromptSubmitMsg:
			m.prompting = false
			value := stripTilde(msg.Value)
			if value == "" {
				m.statusBar.SetError("path required")
				return m, nil
			}
			switch msg.Kind {
			case PromptUpload:
				m.statusBar.SetMessage("Uploading " + filepath.Base(value) + "…")
				return m, uploadFile(m.client, value)
			case PromptDownload:
				m.statusBar.SetMessage("Downloading to " + value + "…")
				return m, downloadFile(m.client, msg.Context, value)
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.prompt, cmd = m.prompt.Update(msg)
		return m, cmd
	}

	// If in create dialog mode, route messages there
	if m.creating {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.updatePaneSizes()
			m.create.SetSize(m.width, m.height)
			return m, nil
		case tea.KeyMsg:
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		case CreateCancelledMsg:
			m.creating = false
			return m, nil
		case LinkCreatedMsg:
			m.creating = false
			if msg.Err != nil {
				m.statusBar.SetError("Create failed: " + msg.Err.Error())
				return m, nil
			}
			m.statusBar.SetMessage("Link created! Refreshing...")
			return m, fetchLinks(m.client)
		}
		var cmd tea.Cmd
		m.create, cmd = m.create.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updatePaneSizes()
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, keys.Tab):
			m.focusedPane = (m.focusedPane + 1) % 3
			m.updateFocus()
			return m, nil

		case key.Matches(msg, keys.ShiftTab):
			m.focusedPane = (m.focusedPane + 2) % 3
			m.updateFocus()
			return m, nil

		case key.Matches(msg, keys.Copy):
			return m.handleCopy()

		case key.Matches(msg, keys.New):
			m.creating = true
			m.create = NewCreateModel(m.client)
			m.create.SetSize(m.width, m.height)
			return m, nil

		case key.Matches(msg, keys.Upload):
			// Upload only makes sense from the Files category.
			if m.sidebar.SelectedCategory() != "Files" {
				m.statusBar.SetError("Switch to the Files category to upload")
				return m, nil
			}
			m.prompting = true
			m.prompt = NewPrompt(
				PromptUpload,
				"Upload a file",
				"enter to upload · esc to cancel",
				"/path/to/file",
				"",
				"",
			)
			m.prompt.SetSize(m.width, m.height)
			return m, nil

		case key.Matches(msg, keys.Download):
			if m.sidebar.SelectedCategory() != "Files" {
				m.statusBar.SetError("Switch to the Files category to download")
				return m, nil
			}
			item := m.itemList.SelectedItem()
			if item == nil {
				m.statusBar.SetError("No file selected")
				return m, nil
			}
			// Pre-fill with $HOME/Downloads/<filename> if it exists, else cwd.
			defaultDir := defaultDownloadDir()
			seed := filepath.Join(defaultDir, item.title)
			m.prompting = true
			m.prompt = NewPrompt(
				PromptDownload,
				"Download "+item.title,
				"enter to save · esc to cancel",
				"~/Downloads/file.ext",
				seed,
				item.uuid,
			)
			m.prompt.SetSize(m.width, m.height)
			return m, nil

		case key.Matches(msg, keys.Refresh):
			m.statusBar.SetMessage("Refreshing...")
			category := m.sidebar.SelectedCategory()
			if category == "Files" {
				return m, fetchFiles(m.client)
			}
			return m, fetchLinks(m.client)
		}

	// Data loaded messages
	case FilesLoadedMsg:
		if msg.Err != nil {
			m.statusBar.SetError("Error: " + msg.Err.Error())
			return m, nil
		}
		m.cachedFiles = msg.Files
		m.statusBar.Clear()
		if m.sidebar.SelectedCategory() == "Files" {
			m.itemList.SetFiles(m.cachedFiles)
			// Auto-select first item
			if item := m.itemList.SelectedItem(); item != nil {
				m.detail.SetLoading(true)
				return m, fetchFileDetail(m.client, item.uuid)
			}
		}
		return m, nil

	case LinksLoadedMsg:
		if msg.Err != nil {
			m.statusBar.SetError("Error: " + msg.Err.Error())
			return m, nil
		}
		m.cachedLinks = msg.Links
		m.statusBar.Clear()
		category := m.sidebar.SelectedCategory()
		if category != "Files" {
			filtered := m.filterLinks(category)
			m.itemList.SetLinks(filtered, category)
			if item := m.itemList.SelectedItem(); item != nil {
				m.detail.SetLoading(true)
				return m, fetchLinkDetail(m.client, item.uuid)
			}
		}
		return m, nil

	case CategoryChangedMsg:
		m.detail.Clear()
		if msg.Category == "Files" {
			if len(m.cachedFiles) > 0 {
				m.itemList.SetFiles(m.cachedFiles)
				if item := m.itemList.SelectedItem(); item != nil {
					m.detail.SetLoading(true)
					return m, fetchFileDetail(m.client, item.uuid)
				}
			} else {
				m.statusBar.SetMessage("Loading files...")
				return m, fetchFiles(m.client)
			}
		} else {
			if len(m.cachedLinks) > 0 {
				filtered := m.filterLinks(msg.Category)
				m.itemList.SetLinks(filtered, msg.Category)
				if item := m.itemList.SelectedItem(); item != nil {
					m.detail.SetLoading(true)
					return m, fetchLinkDetail(m.client, item.uuid)
				}
			} else {
				m.statusBar.SetMessage("Loading links...")
				return m, fetchLinks(m.client)
			}
		}
		return m, nil

	case ItemSelectedMsg:
		m.detail.SetLoading(true)
		if msg.Category == "Files" {
			return m, fetchFileDetail(m.client, msg.UUID)
		}
		return m, fetchLinkDetail(m.client, msg.UUID)

	case FileDetailMsg:
		if msg.Err != nil {
			m.statusBar.SetError("Error: " + msg.Err.Error())
			m.detail.SetLoading(false)
			return m, nil
		}
		m.detail.SetFile(msg.File)
		m.statusBar.Clear()
		return m, nil

	case LinkDetailMsg:
		if msg.Err != nil {
			m.statusBar.SetError("Error: " + msg.Err.Error())
			m.detail.SetLoading(false)
			return m, nil
		}
		m.detail.SetLink(msg.Link)
		m.statusBar.Clear()
		return m, nil

	case SessionExpiredMsg:
		m.statusBar.SetError("Session expired. Please restart and log in again.")
		return m, nil

	case FileUploadedMsg:
		if msg.Err != nil {
			m.statusBar.SetError("Upload failed: " + msg.Err.Error())
			return m, nil
		}
		m.statusBar.SetMessage("✓ Uploaded " + msg.File.Name + " — refreshing")
		return m, fetchFiles(m.client)

	case FileDownloadedMsg:
		if msg.Err != nil {
			m.statusBar.SetError("Download failed: " + msg.Err.Error())
			return m, nil
		}
		m.statusBar.SetMessage("✓ Saved to " + msg.Path)
		return m, nil
	}

	// Route messages to focused pane
	switch m.focusedPane {
	case paneSidebar:
		var cmd tea.Cmd
		m.sidebar, cmd = m.sidebar.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	case paneItemList:
		var cmd tea.Cmd
		m.itemList, cmd = m.itemList.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	case paneDetail:
		var cmd tea.Cmd
		m.detail, cmd = m.detail.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m AppModel) handleCopy() (tea.Model, tea.Cmd) {
	// Get selected item from the item list
	item := m.itemList.SelectedItem()
	if item == nil {
		m.statusBar.SetError("No item selected")
		return m, nil
	}

	category := m.sidebar.SelectedCategory()
	if category == "Files" {
		m.statusBar.SetError("Copy is only available for links")
		return m, nil
	}

	// The item title is the link code
	linkURL := "https://tinyx.co/x" + item.title

	err := clipboard.WriteAll(linkURL)
	if err != nil {
		m.statusBar.SetError("Copy failed: " + err.Error())
		return m, nil
	}

	m.statusBar.SetMessage("Copied: " + linkURL)
	return m, nil
}

func (m AppModel) View() string {
	if !m.ready {
		return "Loading..."
	}

	// Show prompt overlay (upload/download path input)
	if m.prompting {
		return m.prompt.View()
	}

	// Show create dialog as overlay
	if m.creating {
		return m.create.View()
	}

	sidebar := m.sidebar.View()
	itemList := m.itemList.View()
	detail := m.detail.View()

	mainView := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, itemList, detail)

	m.statusBar.width = m.width
	statusBar := m.statusBar.View()

	return lipgloss.JoinVertical(lipgloss.Left, mainView, statusBar)
}

func (m *AppModel) updatePaneSizes() {
	remainingWidth := m.width - sidebarWidth
	itemListWidth := remainingWidth * 35 / 100
	detailWidth := remainingWidth - itemListWidth

	contentHeight := m.height - 1 // status bar

	m.sidebar.width = sidebarWidth
	m.sidebar.height = contentHeight
	m.itemList.width = itemListWidth
	m.itemList.height = contentHeight
	m.detail.width = detailWidth
	m.detail.height = contentHeight
}

func (m *AppModel) updateFocus() {
	m.sidebar.focused = m.focusedPane == paneSidebar
	m.itemList.focused = m.focusedPane == paneItemList
	m.detail.focused = m.focusedPane == paneDetail
}

// stripTilde expands a leading ~ to the user's home directory. The home
// resolver lives in os.UserHomeDir; we don't pull in a path package for one
// substring case.
func stripTilde(s string) string {
	if len(s) == 0 || s[0] != '~' {
		return s
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return s
	}
	if s == "~" {
		return home
	}
	if len(s) > 1 && (s[1] == '/' || s[1] == '\\') {
		return filepath.Join(home, s[2:])
	}
	return s
}

// defaultDownloadDir returns ~/Downloads if it exists, falling back to cwd.
// Used to seed the download prompt with a sensible default save path.
func defaultDownloadDir() string {
	home, err := os.UserHomeDir()
	if err == nil {
		dl := filepath.Join(home, "Downloads")
		if st, err := os.Stat(dl); err == nil && st.IsDir() {
			return dl
		}
	}
	cwd, _ := os.Getwd()
	return cwd
}

func (m *AppModel) filterLinks(category string) []model.Link {
	var linkType model.LinkType
	switch category {
	case "File Links":
		linkType = model.LinkTypeFile
	case "URL Redirects":
		linkType = model.LinkTypeURL
	case "Upload Links":
		linkType = model.LinkTypeUpload
	case "Questionnaires":
		linkType = model.LinkTypeQuestionnaire
	default:
		return m.cachedLinks
	}

	var filtered []model.Link
	for _, l := range m.cachedLinks {
		if l.Type == linkType {
			filtered = append(filtered, l)
		}
	}
	return filtered
}
