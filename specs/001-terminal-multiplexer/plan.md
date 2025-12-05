# Implementation Plan: Modern Terminal Multiplexer

**Branch**: `001-terminal-multiplexer` | **Date**: 2025-12-05 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-terminal-multiplexer/spec.md`

## Summary

Build a **minimalist tabbed terminal multiplexer** in Go. The application provides tab management, transparent terminal experience (native copy/paste/scroll), session persistence, and a stylish status bar with Nerd Font icons. Key differentiator: feels like a native terminal with added tab organization—no modes, no complex UI, just tabs and terminal.

## Technical Context

**Language/Version**: Go 1.21+ with modules enabled
**Primary Dependencies**: gdamore/tcell/v2, creack/pty, gopkg.in/yaml.v3, cobra
**Storage**: File-based (YAML for config, JSON for sessions)
**Testing**: Go standard testing package with testify/assert, testify/mock. All test files require `//go:build tests` tag.
**Target Platform**: Linux, macOS, Windows (via WSL) - any terminal with PTY support
**Project Type**: Single CLI application
**Performance Goals**: 60fps rendering, <200ms startup, 100k+ lines scrollback without stutter
**Constraints**: <50MB memory for 10 tabs, <16ms frame time, Nerd Fonts required for icons
**Scale/Scope**: Single-user desktop application, ~10-15k LOC estimated

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Component-Based Architecture | ✅ PASS | Separate packages: gui, tabs, statusbar, terminal, config, clipboard, session |
| II. Go Best Practices | ✅ PASS | Interfaces for testability, dependency injection, explicit error handling |
| III. Terminal Compatibility First | ✅ PASS | Using tcell/v2 + creack/pty, graceful degradation for missing features |
| IV. Test-Driven Quality | ✅ PASS | Unit tests per component, integration tests for PTY/clipboard |
| V. User Experience Standards | ✅ PASS | Transparent terminal feel, intuitive shortcuts, Nerd Font icons |

**Gate Result**: ✅ PASS - All principles satisfied

## Project Structure

### Documentation (this feature)

```text
specs/001-terminal-multiplexer/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (internal APIs)
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
cmd/glide/
└── main.go              # Entry point, Cobra CLI commands, initialization

internal/
├── gui/
│   ├── gui.go           # Main GUI struct, event loop, screen management
│   ├── input.go         # Input handling (keyboard/mouse dispatch)
│   └── gui_test.go
├── tabs/
│   ├── manager.go       # Tab list management (create, close, navigate, reorder)
│   ├── tab.go           # Single tab struct with terminal session
│   └── manager_test.go
├── statusbar/
│   ├── statusbar.go     # Status bar rendering
│   ├── icons.go         # Nerd Font icon mapping
│   ├── colors.go        # Color scheme definitions
│   └── statusbar_test.go
├── terminal/
│   ├── terminal.go      # VT100/ANSI terminal emulator
│   ├── buffer.go        # Screen buffer with scrollback
│   ├── selection.go     # Text selection (single/double/triple click)
│   ├── renderer.go      # Render buffer to tcell screen
│   └── terminal_test.go
├── pty/
│   ├── pty.go           # PTY wrapper using creack/pty
│   ├── shell.go         # Shell process management
│   └── pty_test.go
├── clipboard/
│   ├── clipboard.go     # Clipboard interface
│   ├── clipboard_linux.go   # Linux: xclip/xsel + PRIMARY selection
│   ├── clipboard_darwin.go  # macOS: pbcopy/pbpaste
│   └── clipboard_test.go
├── config/
│   ├── config.go        # Configuration struct and loading
│   ├── defaults.go      # Default configuration values
│   ├── validate.go      # Configuration validation
│   └── config_test.go
├── keybindings/
│   ├── registry.go      # Keybinding registration
│   ├── actions.go       # Action implementations
│   └── registry_test.go
└── session/
    ├── session.go       # Session save/restore logic
    ├── serializer.go    # JSON serialization
    └── session_test.go

tests/
├── integration/
│   ├── tabs_test.go     # Tab lifecycle integration tests
│   ├── selection_test.go # Text selection tests
│   └── session_test.go  # Session persistence tests
└── benchmark/
    ├── scroll_bench_test.go
    └── render_bench_test.go

docs/
├── user-guide.md
├── configuration.md
└── keybindings.md
```

**Structure Decision**: Simplified from previous split-based architecture. `tabs/` replaces `layout/` as tabs are linear (not tree). `terminal/` is new—proper VT100 emulation. `statusbar/` is dedicated package for the main UI element.

## Key Architectural Decisions

### 1. Tab-Based Instead of Tree Layout

**Previous**: Binary tree for splits (horizontal/vertical panes)
**New**: Simple ordered list of tabs

```go
// internal/tabs/manager.go
type Manager struct {
    tabs       []*Tab
    activeIdx  int
    onChanged  func()
}

func (m *Manager) CreateTab() *Tab
func (m *Manager) CloseTab(idx int) error
func (m *Manager) NextTab()
func (m *Manager) PrevTab()
func (m *Manager) MoveTab(from, to int)
```

### 2. Transparent Terminal (No Modes)

**Previous**: Normal/Copy/Resize modes with explicit transitions
**New**: Terminal always in "normal" mode—all input goes to shell except reserved shortcuts

Reserved shortcuts (configurable):
- `Ctrl+T` - New tab
- `Ctrl+W` - Close tab  
- `Shift+Left/Right` - Navigate tabs
- `Shift+PageUp/Down` - Scroll
- Tab reorder/rename shortcuts (TBD)

### 3. Native Selection Behavior

**Previous**: Copy mode with visual selection
**New**: X11-style selection—mouse select = auto copy to PRIMARY

```go
// internal/terminal/selection.go
type Selection struct {
    Start, End Position
    Active     bool
}

func (s *Selection) OnMouseDown(pos Position)      // Start selection
func (s *Selection) OnMouseDrag(pos Position)      // Extend selection
func (s *Selection) OnMouseUp()                     // Copy to clipboard
func (s *Selection) OnDoubleClick(pos Position)   // Select word
func (s *Selection) OnTripleClick(pos Position)   // Select line
```

### 4. Status Bar as Primary UI

Single row with:
```
[Session Icon + Name] | [Tab1] [Tab2*] [Tab3] |
                         ^active (highlighted)
```

Position configurable: top or bottom of screen.

### 5. Session Persistence

Auto-save on exit:
```json
{
  "name": "dev",
  "tabs": [
    {"name": null, "cwd": "/home/user/dev/glide", "customName": false},
    {"name": "server", "cwd": "/home/user/dev/api", "customName": true}
  ],
  "activeTab": 0
}
```

## Complexity Tracking

> No violations - simplified architecture compared to split-based design.

## Migration Notes

The existing implementation (Phase 1-3 from previous spec) includes:
- `internal/layout/` - Binary tree layout → **TO BE REPLACED** by `internal/tabs/`
- `internal/views/pane.go` - Pane view → **TO BE REFACTORED** into `internal/terminal/`
- `internal/contexts/` - Mode management → **TO BE REMOVED** (no modes)
- `internal/gui/` - GUI framework → **TO BE SIMPLIFIED**
- `internal/scrollback/` - Ring buffer → **TO BE MERGED** into `internal/terminal/buffer.go`

Existing code to keep:
- `internal/config/` - Configuration (needs updates for new options)
- `internal/pty/` - PTY wrapper (works as-is)
- `internal/keybindings/` - Registry (needs new default bindings)
- `cmd/glide/main.go` - CLI structure (needs updates)
