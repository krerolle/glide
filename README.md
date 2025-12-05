# Glide

A modern tab-based terminal multiplexer written in Go.

## Features

- **Tab-Based Interface**: Simple, focused tab management
- **Native X11 Selection**: Auto-copy on mouse select (PRIMARY clipboard)
- **Stylish Status Bar**: Nerd Font icons with configurable color schemes
- **Session Persistence**: Auto-save and restore tabs across restarts
- **Smooth Scrollback**: Mouse wheel and keyboard navigation through history
- **Transparent Feel**: No modes - your shell works exactly as expected

## Installation

```bash
go install github.com/glide-term/glide/cmd/glide@latest
```

Or build from source:

```bash
git clone https://github.com/glide-term/glide.git
cd glide
make build
```

## Requirements

- Go 1.21+
- A terminal with true color support
- [Nerd Font](https://www.nerdfonts.com/) installed (optional, for icons)
- `xclip` for clipboard on Linux

## Keybindings

### Tab Management

| Key | Action |
|-----|--------|
| `Ctrl+T` | New tab |
| `Ctrl+W` | Close tab |
| `Shift+Left` | Previous tab |
| `Shift+Right` | Next tab |
| `Ctrl+Shift+Left` | Move tab left |
| `Ctrl+Shift+Right` | Move tab right |

### Scrolling

| Key | Action |
|-----|--------|
| `Ctrl+Shift+PageUp` | Scroll page up |
| `Ctrl+Shift+PageDown` | Scroll page down |
| `Ctrl+Shift+Home` | Scroll to top |
| `Ctrl+Shift+End` | Scroll to bottom |
| Mouse wheel | Scroll up/down |

### Selection

| Action | Behavior |
|--------|----------|
| Click + Drag | Select text |
| Double-click | Select word |
| Triple-click | Select line |
| Release mouse | Auto-copy to PRIMARY clipboard |

## Usage

```bash
# Start with default session
glide

# Start with named session
glide --session work

# Restore previous session
glide --restore

# Show config location
glide config path

# Show current configuration
glide config show
```

## Configuration

Configuration file location: `~/.config/glide/config.yaml`

Example configuration:

```yaml
general:
  scrollback_lines: 10000
  shell: /bin/zsh
  color_mode: auto

status_bar:
  position: bottom
  use_nerd_fonts: true
  color_scheme: gruvbox  # default, gruvbox, tokyonight

session:
  auto_save: true
  auto_restore: false

keybindings:
  tabs:
    new_tab: ctrl+t
    close_tab: ctrl+w
    next_tab: shift+right
    prev_tab: shift+left

colors:
  selection: blue
  status_bar_bg: "#282828"
  status_bar_fg: "#ebdbb2"
  status_bar_active_bg: "#458588"
  status_bar_active_fg: "#ffffff"
```

## Status Bar

The status bar displays:
- Session name (left)
- Tab list with icons (center)
- Active tab highlighted

Tab icons are automatically determined by:
- Process name (vim, nvim, git, docker, etc.)
- Falls back to directory icon

## License

MIT License
