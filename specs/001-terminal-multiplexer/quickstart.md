# Quickstart: Glide Terminal Multiplexer

**Feature**: 001-terminal-multiplexer
**Date**: 2025-12-05

## Prerequisites

- Go 1.21 or later
- A terminal emulator with PTY support
- Linux, macOS, or Windows (WSL)

## Installation

```bash
# Clone the repository
git clone https://github.com/your-org/glide.git
cd glide

# Build the application
go build -o glide ./cmd/glide

# Install to PATH (optional)
go install ./cmd/glide
```

## First Run

```bash
# Launch with a single pane
./glide

# Launch and restore previous session
./glide --restore

# Launch with a specific session
./glide --session dev
```

## Basic Usage

### Pane Management

| Action | Default Keybinding | Description |
|--------|-------------------|-------------|
| Split Horizontal | `Ctrl+B %` | Split pane left/right |
| Split Vertical | `Ctrl+B "` | Split pane top/bottom |
| Close Pane | `Ctrl+B x` | Close current pane |
| Navigate Left | `Ctrl+B ←` | Focus pane to the left |
| Navigate Right | `Ctrl+B →` | Focus pane to the right |
| Navigate Up | `Ctrl+B ↑` | Focus pane above |
| Navigate Down | `Ctrl+B ↓` | Focus pane below |

### Scrolling

| Action | Default Keybinding | Description |
|--------|-------------------|-------------|
| Scroll Up | `Mouse Wheel Up` or `Page Up` | Scroll view up |
| Scroll Down | `Mouse Wheel Down` or `Page Down` | Scroll view down |
| Jump to Bottom | `Ctrl+B G` | Return to latest output |
| Half Page Up | `Ctrl+U` | Scroll half page up |
| Half Page Down | `Ctrl+D` | Scroll half page down |

### Copy/Paste

| Action | Default Keybinding | Description |
|--------|-------------------|-------------|
| Enter Copy Mode | `Ctrl+B [` | Start selection mode |
| Start Selection | `v` (in copy mode) | Begin text selection |
| Rectangle Select | `Ctrl+V` (in copy mode) | Toggle rectangle mode |
| Copy | `y` (in copy mode) | Copy selection to clipboard |
| Exit Copy Mode | `Escape` | Return to normal mode |
| Paste | `Ctrl+B ]` | Paste from clipboard |

### Session Management

| Action | Default Keybinding | Description |
|--------|-------------------|-------------|
| Save Session | `Ctrl+B Ctrl+S` | Save current layout |
| Detach | `Ctrl+B d` | Exit but keep session |

## Configuration

Configuration file location: `~/.config/glide/config.yaml`

### Example Configuration

```yaml
general:
  scrollback_lines: 100000
  scroll_off_margin: 2
  scroll_height: 3
  confirm_on_exit: true
  shell: ""  # Empty = use $SHELL

keybindings:
  normal:
    split_horizontal: "ctrl+b %"
    split_vertical: "ctrl+b \""
    close_pane: "ctrl+b x"
    navigate_left: "ctrl+b left"
    navigate_right: "ctrl+b right"
    navigate_up: "ctrl+b up"
    navigate_down: "ctrl+b down"
    enter_copy_mode: "ctrl+b ["
    paste: "ctrl+b ]"

  copy:
    start_selection: "v"
    toggle_rectangle: "ctrl+v"
    copy: "y"
    cancel: "escape"

colors:
  focused_border: "#00ff00"
  unfocused_border: "#444444"
  selection: "#264f78"
  status_bar_bg: "#1e1e1e"
  status_bar_fg: "#cccccc"

presets:
  active: "default"  # Options: "default", "tmux", "vim"
```

### Using tmux Preset

To use tmux-compatible keybindings:

```yaml
presets:
  active: "tmux"
```

## Integration Scenarios

### Scenario 1: Basic Development Setup

```bash
# Launch glide
./glide

# Split into 3 panes: editor left, terminal top-right, logs bottom-right
# 1. Split horizontal (Ctrl+B %)
# 2. Navigate right (Ctrl+B →)
# 3. Split vertical (Ctrl+B ")
# 4. Run your editor in left pane
# 5. Run commands in top-right
# 6. Tail logs in bottom-right
```

### Scenario 2: Reviewing Long Output

```bash
# Run a command that produces lots of output
find / -name "*.go" 2>/dev/null

# Scroll up to review (Mouse wheel or Page Up)
# Notice the "NEW" indicator when scrolled up
# Jump back to bottom (Ctrl+B G)
```

### Scenario 3: Copying Terminal Output

```bash
# Run a command
ls -la

# Enter copy mode (Ctrl+B [)
# Navigate to start of selection
# Start selection (v)
# Navigate to end of selection
# Copy (y)
# Paste elsewhere (Ctrl+V in other apps)
```

### Scenario 4: Session Persistence

```bash
# Create a complex layout
# Save session (Ctrl+B Ctrl+S)
# Exit (Ctrl+D in all panes or Ctrl+B d to detach)

# Later, restore the session
./glide --restore

# Or restore a specific named session
./glide --session my-project
```

## Troubleshooting

### Mouse Not Working

Check your terminal emulator settings:
- iTerm2: Preferences → Profiles → Terminal → Enable mouse reporting
- Gnome Terminal: Usually enabled by default
- Over SSH: Ensure your SSH client forwards mouse events

### Colors Look Wrong

```yaml
# In config.yaml, try forcing 256 color mode:
general:
  color_mode: "256"  # Options: "true", "256", "16"
```

### Clipboard Not Working

For X11 Linux:
```bash
# Install xclip
sudo apt install xclip
```

For Wayland Linux:
```bash
# Install wl-clipboard
sudo apt install wl-clipboard
```

### Performance Issues

```yaml
# Reduce scrollback if memory is an issue:
general:
  scrollback_lines: 10000
```

## Next Steps

1. Read the [User Guide](../../docs/user-guide.md) for detailed documentation
2. Explore [Configuration Options](../../docs/configuration.md)
3. Check [Keybinding Reference](../../docs/keybindings.md) for all available shortcuts
