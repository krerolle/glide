# Implementation Plan: Modern Terminal Multiplexer

**Branch**: `001-terminal-multiplexer` | **Date**: 2025-12-05 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-terminal-multiplexer/spec.md`

## Summary

Build a modern terminal multiplexer in Go using the Lazygit TUI framework patterns (jesseduffield/gocui + tcell/v2). The application provides pane management, easy scrollback navigation (mouse + keyboard), clean copy/paste with system clipboard integration, session persistence, and extensive YAML-based customization. Key differentiator from tmux/screen/zellij is improved UX for scrollback and copy operations.

## Technical Context

**Language/Version**: Go 1.21+ with modules enabled
**Primary Dependencies**: jesseduffield/gocui (forked), gdamore/tcell/v2, creack/pty, gopkg.in/yaml.v3, cobra
**Storage**: File-based (YAML for config, JSON for sessions)
**Testing**: Go standard testing package with testify/assert, testify/mock. All test files require `//go:build tests` tag.
**Target Platform**: Linux, macOS, Windows (via WSL) - any terminal with PTY support
**Project Type**: Single CLI application
**Performance Goals**: 60fps rendering, <200ms startup, 100k+ lines scrollback without stutter
**Constraints**: <50MB memory for 10 panes, <16ms frame time, keyboard-only fallback required
**Scale/Scope**: Single-user desktop application, ~15-20k LOC estimated

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Component-Based Architecture | ✅ PASS | Design uses separate packages: gui, views, contexts, layout, keybindings, config, pty, clipboard |
| II. Go Best Practices | ✅ PASS | Interfaces for testability, dependency injection, explicit error handling |
| III. Terminal Compatibility First | ✅ PASS | Using tcell/v2 + creack/pty, graceful degradation for mouse/color |
| IV. Test-Driven Quality | ✅ PASS | Unit tests per component, integration tests for PTY, benchmarks for scrolling |
| V. User Experience Standards | ✅ PASS | YAML config, discoverable keybindings, <100ms feedback, scroll-off margins |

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
│   ├── gui.go           # Main GUI struct, event loop
│   ├── layout.go        # Layout calculation on resize
│   └── gui_test.go
├── views/
│   ├── pane.go          # Terminal pane view implementation
│   ├── statusbar.go     # Status bar view
│   ├── help.go          # Help overlay view
│   └── pane_test.go
├── contexts/
│   ├── manager.go       # Context stack management
│   ├── normal.go        # Normal mode context
│   ├── copy.go          # Copy/selection mode context
│   ├── resize.go        # Resize mode context
│   └── manager_test.go
├── layout/
│   ├── tree.go          # Binary tree layout structure
│   ├── split.go         # Split operations (horizontal/vertical) + resize logic
│   └── tree_test.go
├── keybindings/
│   ├── registry.go      # Keybinding registration
│   ├── actions.go       # Action implementations
│   ├── presets.go       # Preset keybinding sets (default, tmux)
│   └── registry_test.go
├── config/
│   ├── config.go        # Configuration struct and loading
│   ├── defaults.go      # Default configuration values
│   ├── validate.go      # Configuration validation
│   └── config_test.go
├── pty/
│   ├── pty.go           # PTY wrapper using creack/pty
│   ├── shell.go         # Shell process management
│   └── pty_test.go
├── clipboard/
│   ├── clipboard.go     # Clipboard interface
│   ├── clipboard_linux.go   # Linux implementation (xclip/xsel)
│   ├── clipboard_darwin.go  # macOS implementation (pbcopy)
│   └── clipboard_test.go
├── scrollback/
│   ├── buffer.go        # Ring buffer for scrollback
│   ├── renderer.go      # Scrollback rendering with viewport
│   └── buffer_test.go
└── session/
    ├── session.go       # Session save/restore logic
    ├── serializer.go    # JSON serialization
    └── session_test.go

tests/
├── integration/
│   ├── pane_test.go     # Multi-pane integration tests
│   ├── scroll_test.go   # Scrollback integration tests
│   └── clipboard_test.go
└── benchmark/
    ├── scroll_bench_test.go
    └── render_bench_test.go

docs/
├── user-guide.md
├── configuration.md
└── keybindings.md
```

**Structure Decision**: Single project structure chosen as this is a standalone CLI application with no separate frontend/backend. Go package organization follows Lazygit patterns with internal/ for private packages.

## Complexity Tracking

> No violations - design aligns with all Constitution principles.
