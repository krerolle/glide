# Data Model: Modern Terminal Multiplexer

**Feature**: 001-terminal-multiplexer
**Date**: 2025-12-05
**Updated**: 2025-12-05

## Core Entities

### Tab

A terminal session displayed in the tab bar.

| Field | Type | Description |
|-------|------|-------------|
| ID | string | Unique identifier (UUID) |
| Name | string | Display name (custom or auto-generated) |
| CustomName | bool | Whether name was set by user |
| CWD | string | Current working directory |
| Process | string | Current foreground process name |
| Terminal | *Terminal | Terminal emulator instance |
| PTY | *PTY | Pseudo-terminal connection |

**States**: Active (shell running) → Exited (shell terminated) → Closed (removed)

**Auto-generated Name Format**:
- Default: ` ~/path/to/dir` (icon + shortened CWD)
- With process: ` nvim ~/path` (icon + process + shortened CWD)
- Custom: User-defined string

---

### TabManager

Manages the ordered list of tabs.

| Field | Type | Description |
|-------|------|-------------|
| Tabs | []*Tab | Ordered list of tabs |
| ActiveIndex | int | Index of currently active tab |
| OnChange | func() | Callback when tabs change |

**Operations**:
- `CreateTab() *Tab` - Create new tab at end
- `CloseTab(idx int)` - Close tab at index
- `NextTab()` - Activate next tab (wrap)
- `PrevTab()` - Activate previous tab (wrap)
- `MoveLeft()` - Move active tab left
- `MoveRight()` - Move active tab right
- `RenameTab(idx int, name string)` - Set custom name

---

### Terminal

VT100/ANSI terminal emulator for a single tab.

| Field | Type | Description |
|-------|------|-------------|
| Screen | *ScreenBuffer | Current visible screen |
| Scrollback | *ScrollbackBuffer | History above screen |
| Cursor | Position | Cursor position |
| Selection | *Selection | Active text selection |
| Width | int | Terminal width in columns |
| Height | int | Terminal height in rows |

**Responsibilities**:
- Parse ANSI escape sequences
- Maintain screen buffer and scrollback
- Handle text selection
- Render to tcell screen

---

### ScreenBuffer

The visible terminal screen content.

| Field | Type | Description |
|-------|------|-------------|
| Cells | [][]Cell | 2D grid of cells |
| Width | int | Number of columns |
| Height | int | Number of rows |
| DirtyLines | []bool | Lines that need redraw |

---

### ScrollbackBuffer

Ring buffer storing terminal output history.

| Field | Type | Description |
|-------|------|-------------|
| Lines | []Line | Pre-allocated line storage |
| Capacity | int | Maximum lines (configurable, default 10000) |
| Head | int | Index of oldest line |
| Tail | int | Index of newest line |
| Count | int | Current number of lines |

---

### Line

A single line of terminal output.

| Field | Type | Description |
|-------|------|-------------|
| Cells | []Cell | Character cells with attributes |
| Wrapped | bool | Whether line was soft-wrapped |

---

### Cell

A single character cell with styling.

| Field | Type | Description |
|-------|------|-------------|
| Rune | rune | Unicode character |
| Style | tcell.Style | Foreground, background, attributes |

---

### Selection

Text selection state for copy operations.

| Field | Type | Description |
|-------|------|-------------|
| Start | Position | Selection start (inclusive) |
| End | Position | Selection end (inclusive) |
| Active | bool | Whether selection is in progress |
| Type | SelectionType | Character, Word, or Line |

**SelectionType Enum**:
- `Character` - Single click drag
- `Word` - Double click
- `Line` - Triple click

---

### Position

A position in terminal coordinates.

| Field | Type | Description |
|-------|------|-------------|
| Row | int | Row index (0-based, can be negative for scrollback) |
| Col | int | Column index (0-based) |

---

### StatusBar

The status bar UI element.

| Field | Type | Description |
|-------|------|-------------|
| Position | BarPosition | Top or Bottom |
| SessionName | string | Current session name |
| SessionIcon | string | Nerd Font icon for session |
| TabManager | *TabManager | Reference to tab manager |
| Colors | StatusBarColors | Color scheme |

**BarPosition Enum**:
- `Top` - Status bar at top of screen
- `Bottom` - Status bar at bottom of screen (default)

---

### StatusBarColors

Color configuration for status bar.

| Field | Type | Description |
|-------|------|-------------|
| Background | tcell.Color | Bar background |
| TabActive | tcell.Color | Active tab background |
| TabInactive | tcell.Color | Inactive tab background |
| TextActive | tcell.Color | Active tab text |
| TextInactive | tcell.Color | Inactive tab text |
| SessionBg | tcell.Color | Session section background |
| SessionFg | tcell.Color | Session section text |

---

### Session

Persistent session state for save/restore.

| Field | Type | Description |
|-------|------|-------------|
| Name | string | Session name |
| Tabs | []TabState | Saved tab states |
| ActiveTabIndex | int | Which tab was active |
| SavedAt | time.Time | When session was saved |

---

### TabState

Serializable state of a single tab.

| Field | Type | Description |
|-------|------|-------------|
| Name | string | Tab display name |
| CustomName | bool | Whether name was user-set |
| CWD | string | Working directory to restore |

---

### Config

User configuration loaded from YAML.

| Field | Type | Description |
|-------|------|-------------|
| General | GeneralConfig | General settings |
| StatusBar | StatusBarConfig | Status bar settings |
| Keybindings | KeybindingsConfig | Keyboard shortcuts |
| Colors | ColorsConfig | Color scheme |

---

### GeneralConfig

| Field | Type | Description |
|-------|------|-------------|
| Shell | string | Default shell (default: $SHELL) |
| ScrollbackLines | int | Scrollback buffer size (default: 10000) |
| SessionDir | string | Directory for session files |
| SessionName | string | Default session name |
| ConfirmOnExit | bool | Ask before closing last tab |

---

### StatusBarConfig

| Field | Type | Description |
|-------|------|-------------|
| Position | string | "top" or "bottom" |
| SessionSection | string | "left" or "right" |
| ShowIcons | bool | Use Nerd Font icons |
| IconFallback | bool | Use Unicode fallback if no Nerd Fonts |

---

### KeybindingsConfig

| Field | Type | Description |
|-------|------|-------------|
| NewTab | string | Shortcut for new tab (default: "ctrl+t") |
| CloseTab | string | Shortcut for close tab (default: "ctrl+w") |
| NextTab | string | Shortcut for next tab (default: "shift+right") |
| PrevTab | string | Shortcut for previous tab (default: "shift+left") |
| MoveTabLeft | string | Shortcut to move tab left |
| MoveTabRight | string | Shortcut to move tab right |
| RenameTab | string | Shortcut to rename tab |
| ScrollUp | string | Shortcut for scroll up (default: "shift+pageup") |
| ScrollDown | string | Shortcut for scroll down (default: "shift+pagedown") |

---

## Nerd Font Icons

| Context | Icon | Fallback |
|---------|------|----------|
| Session | `` (nf-oct-terminal) | `>` |
| Shell (zsh) | `` (nf-dev-terminal) | `$` |
| Shell (bash) | `` (nf-dev-terminal) | `$` |
| Vim/Neovim | `` (nf-custom-vim) | `V` |
| Git | `` (nf-dev-git) | `G` |
| Python | `` (nf-dev-python) | `P` |
| Node | `` (nf-dev-nodejs_small) | `N` |
| Docker | `` (nf-dev-docker) | `D` |
| SSH | `` (nf-md-server) | `S` |
| Default | `` (nf-cod-circle_filled) | `○` |

---

## State Diagram

```
Tab Lifecycle:
┌─────────┐     CreateTab()     ┌─────────┐
│  None   │ ──────────────────► │ Active  │
└─────────┘                     └────┬────┘
                                     │
                          Shell exits│ or CloseTab()
                                     ▼
                                ┌─────────┐
                                │ Closed  │
                                └─────────┘

Selection Lifecycle:
┌─────────┐   MouseDown    ┌───────────┐   MouseUp    ┌──────────┐
│  None   │ ─────────────► │ Selecting │ ───────────► │ Selected │
└─────────┘                └───────────┘              └────┬─────┘
     ▲                          │                         │
     │                     MouseDrag                      │
     │                     (extends)                      │
     │                                                    │
     └────────────────────────────────────────────────────┘
                        Click elsewhere
```
