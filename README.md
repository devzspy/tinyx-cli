# tinyx-cli

A [lazydocker](https://github.com/jesseduffield/lazydocker)-style terminal UI for managing your [tinyx.co](https://tinyx.co) account from the command line. Browse your files and short links, inspect details, create new links, and copy share URLs — all without leaving the terminal.

Built with [Go](https://go.dev) and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

---

## Disclaimer

This is an **unofficial, community-built** tool. It is **not endorsed by, sponsored by, or affiliated with tinyx.co** in any way. It works by scraping the tinyx.co web interface and submitting the same forms a browser would. Because there is no public API, changes to the tinyx.co website may break this tool without notice. Use at your own risk.

---

## Features

- **Three-pane layout** — sidebar (categories) · item list · detail pane
- **Five categories** — Files, File Links, URL Redirects, Upload Links, Questionnaires
- **Session persistence** — login once; session cookie is cached locally
- **Create new links** — interactive form for all four link types
- **Copy share URL** — one key to copy `https://tinyx.co/x/<code>` to the clipboard
- **Type-aware details** — URL redirects show "Redirects To"; File links show the filename; etc.

---

## Keybindings

| Key           | Action                           |
| ------------- | -------------------------------- |
| `Tab` / `⇧Tab`| Switch focus between panes       |
| `↑` / `k`     | Move up                          |
| `↓` / `j`     | Move down                        |
| `Enter`       | Select / confirm                 |
| `r`           | Refresh the current category     |
| `C`           | Copy the selected link's URL     |
| `N`           | New link (opens creation dialog) |
| `Esc`         | Cancel the create dialog         |
| `q` / `Ctrl+C`| Quit                             |

---

## Installation

### Requirements

- [Go 1.22+](https://go.dev/dl/) (only needed to build from source)
- A valid account at [tinyx.co](https://tinyx.co)

### Build from source

Clone the repo:

```bash
git clone https://github.com/devzspy/tinyx-cli.git
cd tinyx-cli
```

Then build for your platform:

#### Linux

```bash
go build -o tinyx-cli .
./tinyx-cli
```

Install system-wide (optional):

```bash
sudo install -m 0755 tinyx-cli /usr/local/bin/
```

#### macOS

```bash
go build -o tinyx-cli .
./tinyx-cli
```

Install system-wide (optional):

```bash
sudo install -m 0755 tinyx-cli /usr/local/bin/
```

On Apple Silicon you may want to force the native arch:

```bash
GOARCH=arm64 go build -o tinyx-cli .
```

#### Windows

Using PowerShell:

```powershell
go build -o tinyx-cli.exe .
.\tinyx-cli.exe
```

Or using Git Bash / MSYS2:

```bash
go build -o tinyx-cli.exe .
./tinyx-cli.exe
```

> **Heads-up for Windows 11 users:** Smart App Control may flag the unsigned binary on first run. You can either run it anyway ("More info" → "Run anyway"), or temporarily turn Smart App Control off. If you plan to distribute the binary, codesigning is recommended.

### Cross-compilation

Go makes it trivial to build for other platforms:

```bash
# Linux (amd64)
GOOS=linux   GOARCH=amd64 go build -o dist/tinyx-cli-linux-amd64 .

# macOS (Intel)
GOOS=darwin  GOARCH=amd64 go build -o dist/tinyx-cli-darwin-amd64 .

# macOS (Apple Silicon)
GOOS=darwin  GOARCH=arm64 go build -o dist/tinyx-cli-darwin-arm64 .

# Windows (amd64)
GOOS=windows GOARCH=amd64 go build -o dist/tinyx-cli-windows-amd64.exe .
```

---

## Usage

### First run

Launch the binary:

```bash
./tinyx-cli          # macOS / Linux
tinyx-cli.exe        # Windows
```

You'll be prompted for your tinyx.co username and password. On success, the session token is saved to the config file so you won't need to log in again until the session expires.

### Layout

```
┌─────────────┬──────────────────┬────────────────────────────────────┐
│ tinyx-cli   │ URL Redirects    │ /abc123                            │
│             │                  │                                    │
│   Files     │ ▸ /abc123        │ Link         https://tinyx.co/x/.. │
│   File Links│   URL · Active · │ Type         URL                   │
│ ▸ URL Redir.│   10 hits        │ Status       Active                │
│   Upload    │   /xyz789        │ Redirects To https://example.com   │
│   Questionn.│   URL · Active · │ Accesses     10                    │
│             │   3 hits         │ Expiration   No expiry             │
│             │                  │ Created      Apr 8, 2026 03:43 AM  │
└─────────────┴──────────────────┴────────────────────────────────────┘
tab:switch pane · j/k:navigate · r:refresh · C:copy link · N:new link · q:quit
```

- **Left sidebar** — fixed list of categories.
- **Middle pane** — items in the selected category (files or links of the chosen type).
- **Right pane** — details for the currently highlighted item.

Use `Tab` to cycle focus between panes. The focused pane has a highlighted border.

### Creating a new link

Press **`N`** to open the creation dialog:

1. Pick a link type with `↑` / `↓` and confirm with `Enter`.
2. Fill in the fields (`Tab` to move forward, `⇧Tab` to go back).
3. Move focus to the **Submit** button and press `Enter` to create the link.
4. Press `Esc` at any time to cancel.

Field reference:

| Type          | Target field              | Notes                                                  |
| ------------- | ------------------------- | ------------------------------------------------------ |
| File Link     | File UUID                 | Copy the UUID from the **Files** category              |
| URL Redirect  | Destination URL           | e.g. `https://example.com`                             |
| Upload Link   | Require encryption        | Enter `yes` or `no`                                    |
| Questionnaire | Markdown content          | See tinyx.co's documentation for the markdown syntax   |

All types share: **Custom Code**, **Password**, **Notes**, **Message**, **Expiry** (`YYYY-MM-DDTHH:MM`), and a **Max** counter (downloads / uploads / responses).

### Copying a share URL

Highlight a link in the middle pane and press **`C`**. The full short URL (e.g. `https://tinyx.co/x/abc123`) is placed on your system clipboard.

### Refreshing

Press **`r`** to re-fetch the currently visible category. Useful if you've made changes in another browser tab.

---

## Configuration

The config file is stored at:

| OS      | Path                                                   |
| ------- | ------------------------------------------------------ |
| Linux   | `~/.config/tinyx-cli/config.toml`                      |
| macOS   | `~/Library/Application Support/tinyx-cli/config.toml`  |
| Windows | `%AppData%\tinyx-cli\config.toml`                      |

Example contents:

```toml
[server]
base_url = "https://tinyx.co"

[session]
cookie = "eyJhbGciOi..."   # your session_token JWT
```

You normally don't need to edit this by hand — logging in through the TUI will populate it for you. To force a fresh login, delete the `[session]` block.

---

## Development

### Project layout

```
tinyx-cli/
├── main.go
├── internal/
│   ├── client/       # HTTP client + auth + endpoints
│   ├── config/       # TOML config load/save
│   ├── model/        # Domain types (File, Link, Analytics)
│   ├── scraper/      # HTML parsers (goquery)
│   └── tui/          # Bubble Tea models & views
└── go.mod
```

### Running tests

The live integration tests talk to the real tinyx.co servers and require credentials:

```bash
TINYX_USER="you@example.com" TINYX_PASS="hunter2" go test ./...
```

To run the test that **actually creates a link** on your account, also set `TINYX_CREATE=1`.

### Contributing

Issues and pull requests are welcome. Please keep in mind that this project has no affiliation with tinyx.co, so feature requests should be scoped to what the public web interface already supports.

---

## License

MIT — see `LICENSE` if present, otherwise assume MIT terms.

---

## Acknowledgments

- [Charm](https://charm.sh) for [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), and [Lip Gloss](https://github.com/charmbracelet/lipgloss).
- [goquery](https://github.com/PuerkitoBio/goquery) for making HTML scraping pleasant.
- [atotto/clipboard](https://github.com/atotto/clipboard) for cross-platform clipboard access.
