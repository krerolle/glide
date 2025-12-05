# Building a Modern Terminal Multiplexer Using Lazygit UI Patterns

A comprehensive analysis of the lazygit TUI framework and what it would take to build a modern terminal multiplexer with easy scrollback, clean copy/paste, and extensive customization.

## Table of Contents

- [Overview](#overview)
- [The Core UI Framework](#the-core-ui-framework)
- [Key Architecture Components](#key-architecture-components)
  - [Main GUI Structure](#1-main-gui-structure)
  - [View/Context System](#2-viewcontext-system)
  - [Scrolling & Mouse Handling](#3-scrolling--mouse-handling)
  - [Layout System](#4-layout-system)
  - [Configuration System](#5-configuration-system)
- [What You'd Need to Build](#what-youd-need-to-build)
  - [Component Comparison](#component-comparison)
  - [Critical Additions for Copy/Paste](#critical-additions-for-copypaste)
  - [Scrollback Implementation Strategy](#scrollback-implementation-strategy)
- [Estimated Development Effort](#estimated-development-effort)
- [Advantages of This Approach](#advantages-of-this-approach)
- [Alternative Frameworks](#alternative-frameworks)
- [Code References](#code-references)

---

## Overview

[Lazygit](https://github.com/jesseduffield/lazygit) is a terminal UI for git commands that demonstrates excellent patterns for building sophisticated terminal applications in Go. Its UI framework provides:

- Flexible view/pane management
- Comprehensive mouse support
- Smooth scrolling with configurable behavior
- YAML-based configuration
- Context-aware keybindings
- PTY integration for running commands

These patterns can be adapted to build a modern terminal multiplexer that improves upon tools like `screen`, `tmux`, and `zellij`.

---

## The Core UI Framework

### Primary Dependencies

Lazygit uses a **forked and enhanced version of gocui** paired with tcell for low-level terminal handling:

```go
// From go. mod
github.com/jesseduffield/gocui v0. 3.1-0.20251002151855-67e0e55ff42a
github.com/gdamore/tcell/v2 v2.9.0
```

### Why This Stack?

| Library | Purpose | Benefits |
|---------|---------|----------|
| **jesseduffield/gocui** | View management, layout, events | Battle-tested fork with significant enhancements for lazygit's needs |
| **tcell/v2** | Low-level terminal I/O | Excellent terminal compatibility, true color support, mouse handling |
| **creack/pty** | PTY management | Already used by lazygit for running git commands in pseudo-terminals |

---

## Key Architecture Components

### 1.  Main GUI Structure

The central `Gui` struct orchestrates the entire application:

```go
// From pkg/gui/gui.go
type Gui struct {
    *common.Common
    g          *gocui. Gui                    // The underlying gocui instance
    gitVersion *git_commands.GitVersion
    git        *commands.GitCommand
    os         *oscommands.OSCommand

    // Application state for the current repo
    State *GuiRepoState

    // Configuration
    Config config.AppConfigurer

    // View management
    Views                types.Views
    viewBufferManagerMap map[string]*tasks.ViewBufferManager

    // PTY mappings - CRITICAL for terminal multiplexer
    viewPtmxMap map[string]*os.File

    // Thread safety
    Mutexes types.Mutexes

    // Context management
    PopupHandler types.IPopupHandler

    // Layout tracking
    PrevLayout PrevLayout

    // Background tasks
    BackgroundRoutineMgr *BackgroundRoutineMgr
}
```

**For a multiplexer adaptation:**
- Replace git-specific state (`git`, `gitVersion`) with session/pane management
- Heavily leverage `viewPtmxMap` for managing multiple PTYs (one per terminal pane)
- Extend `Views` to represent terminal panes instead of git panels

### 2.  View/Context System

Lazygit has a sophisticated context system for managing focus and layered UI elements:

```go
// From pkg/gui/context.go
type ContextMgr struct {
    ContextStack []types.Context
    sync.RWMutex
    gui         *Gui
    allContexts *context. ContextTree
}

func NewContextMgr(gui *Gui, allContexts *context.ContextTree) *ContextMgr {
    return &ContextMgr{
        ContextStack: []types.Context{},
        RWMutex:      sync.RWMutex{},
        gui:          gui,
        allContexts:  allContexts,
    }
}

// Push a new context onto the stack (e.g., opening a popup)
func (self *ContextMgr) Push(c types.Context, opts types.OnFocusOpts) {
    if ! c.IsFocusable() {
        return
    }
    contextsToDeactivate, contextToActivate := self. pushToContextStack(c)
    for _, contextToDeactivate := range contextsToDeactivate {
        self.deactivate(contextToDeactivate, types.OnFocusLostOpts{NewContextKey: c.GetKey()})
    }
    if contextToActivate != nil {
        self. Activate(contextToActivate, opts)
    }
}
```

**For a multiplexer adaptation:**
- Each terminal pane becomes a context
- Context stack handles overlays like:
  - Command palette
  - Session switcher
  - Pane selector
  - Configuration editor

### 3.  Scrolling & Mouse Handling

This is crucial for the "easy scrollback" requirement.  Lazygit implements comprehensive scroll handling:

```go
// From pkg/gui/controllers/vertical_scroll_controller.go
type VerticalScrollController struct {
    baseController
    c       *ControllerCommon
    context types.Context
}

func (self *VerticalScrollController) GetMouseKeybindings(opts types.KeybindingsOpts) []*gocui.ViewMouseBinding {
    return []*gocui.ViewMouseBinding{
        {
            ViewName: self.context.GetViewName(),
            Key:      gocui.MouseWheelUp,
            Handler: func(gocui.ViewMouseBindingOpts) error {
                return self.HandleScrollUp()
            },
        },
        {
            ViewName: self.context.GetViewName(),
            Key:      gocui.MouseWheelDown,
            Handler: func(gocui.ViewMouseBindingOpts) error {
                return self.HandleScrollDown()
            },
        },
    }
}

func (self *VerticalScrollController) HandleScrollUp() error {
    self.context.GetViewTrait().ScrollUp(self.c. UserConfig(). Gui.ScrollHeight)
    return nil
}

func (self *VerticalScrollController) HandleScrollDown() error {
    scrollHeight := self.c.UserConfig(). Gui.ScrollHeight
    self.context. GetViewTrait(). ScrollDown(scrollHeight)

    if manager := self.c.GetViewBufferManagerForView(self. context.GetView()); manager != nil {
        manager. ReadLines(scrollHeight)
    }
    return nil
}
```

**Scroll-off margin behavior** (from documentation):

> When the selected line gets close to the bottom of the window and you hit down-arrow, there's a feature called "scroll-off margin" that lets the view scroll a little earlier so that you can see a bit of what's coming in the direction that you are moving.  This is controlled by the `gui.scrollOffMargin` setting (default: 2).

### 4. Layout System

Dynamic view positioning happens on every render:

```go
// From pkg/gui/layout. go
func (gui *Gui) layout(g *gocui. Gui) error {
    if ! gui.ViewsSetup {
        gui.printCommandLogHeader()
        if _, err := gui.g.SetCurrentView(gui.defaultSideContext(). GetViewName()); err != nil {
            return err
        }
    }

    g.Highlight = true
    width, height := g. Size()

    informationStr := gui.informationStr()
    appStatus := gui.helpers.AppStatus. GetStatusString()
    viewDimensions := gui.getWindowDimensions(informationStr, appStatus)

    // Handle resize - read more lines into buffers
    prevMainView := gui.Views.Main
    if prevMainView != nil {
        prevMainHeight := prevMainView. Height()
        newMainHeight := viewDimensions["main"]. Y1 - viewDimensions["main"].Y0 + 1
        heightDiff := newMainHeight - prevMainHeight
        if heightDiff > 0 {
            if manager := gui.getViewBufferManagerForView(gui.Views.Main); manager != nil {
                manager.ReadLines(heightDiff)
            }
        }
    }

    // Position each view based on dimensions
    for _, context := range gui.State. Contexts. Flatten() {
        if ! context.HasControlledBounds() {
            continue
        }
        _, err := setViewFromDimensions(context)
        if err != nil && ! errors.Is(err, gocui.ErrUnknownView) {
            return err
        }
    }

    // Handle minimum size constraints
    minimumHeight := 9
    minimumWidth := 10
    gui.Views. Limit. Visible = height < minimumHeight || width < minimumWidth

    return nil
}
```

### 5.  Configuration System

YAML-based configuration with live reload support:

```go
// From pkg/config/user_config.go
type UserConfig struct {
    // UI configuration
    Gui GuiConfig `yaml:"gui"`

    // Keybindings
    Keybinding KeybindingConfig `yaml:"keybinding"`

    // Custom commands
    CustomCommands []CustomCommand `yaml:"customCommands" jsonschema:"uniqueItems=true"`

    // OS-specific settings
    OS OSConfig `yaml:"os,omitempty"`

    // Behavior settings
    ConfirmOnQuit        bool `yaml:"confirmOnQuit"`
    QuitOnTopLevelReturn bool `yaml:"quitOnTopLevelReturn"`
}

type GuiConfig struct {
    // Scrolling behavior
    ScrollHeight      int    `yaml:"scrollHeight"`
    ScrollOffMargin   int    `yaml:"scrollOffMargin"`
    ScrollOffBehavior string `yaml:"scrollOffBehavior"` // "margin" or "jump"

    // Appearance
    AuthorColors        map[string]string `yaml:"authorColors"`
    BranchColorPatterns map[string]string `yaml:"branchColorPatterns"`

    // Layout
    ScreenMode string `yaml:"screenMode"` // "normal", "half", "full"
}
```

---

## What You'd Need to Build

### Component Comparison

| Component | Lazygit Has | Multiplexer Needs | Modification Required |
|-----------|-------------|-------------------|----------------------|
| **PTY Management** | ✅ Basic (for git commands) | Full PTY lifecycle, shell spawning, signal forwarding | Significant extension |
| **Mouse Support** | ✅ Excellent | Selection/copy integration with PTY output | Add selection layer |
| **Scrollback Buffer** | ✅ View-based | Larger configurable buffers, search in scrollback | Extend buffer management |
| **Keyboard Handling** | ✅ Comprehensive | Pass-through mode for terminal panes | Add mode switching |
| **Layout Engine** | ✅ Flexible | Splits (horizontal/vertical), tabs, floating panes | Extend layout system |
| **Configuration** | ✅ YAML-based | Session definitions, saved layouts, per-pane config | Extend config schema |
| **Theming** | ✅ Color support | Extended 24-bit color, transparency, custom borders | Extend theme system |
| **Session Management** | ❌ Not applicable | Detach/attach, session persistence, naming | New feature |

### Critical Additions for Copy/Paste

Lazygit uses `github.com/atotto/clipboard` for system clipboard integration. For a multiplexer, you'd need:

```go
// Conceptual structure for selection and copy
type SelectionState struct {
    Active      bool
    StartLine   int
    StartCol    int
    EndLine     int
    EndCol      int
    Mode        SelectionMode // Normal, Block/Rectangle, Line
}

type SelectionMode int

const (
    SelectionModeNormal SelectionMode = iota
    SelectionModeBlock      // Rectangle selection
    SelectionModeLine       // Full line selection
)

type CopyHandler struct {
    clipboard    clipboard.Clipboard
    osc52Support bool  // For remote terminal copy support
}

func (c *CopyHandler) CopySelection(pane *TerminalPane, sel SelectionState) error {
    text := pane.GetTextInSelection(sel)

    // Try OSC 52 first for remote terminals
    if c. osc52Support {
        return c.copyViaOSC52(text)
    }

    // Fall back to system clipboard
    return clipboard.WriteAll(text)
}
```

**Required capabilities:**
1. **Visual selection mode** (vim-like, triggered by prefix key)
2. **Rectangle/block selection** support
3. **OSC 52** escape sequence support for remote copy
4. **Mouse drag selection** with automatic copy
5. **Integration with system clipboard** (X11, Wayland, macOS, Windows)

### Scrollback Implementation Strategy

```go
// Enhanced scrollback buffer for terminal panes
type TerminalPane struct {
    view             *gocui. View
    pty              *os.File

    // Scrollback management
    scrollbackBuffer *RingBuffer     // Configurable size ring buffer
    maxScrollback    int             // Lines to keep (e.g., 10000)
    frozenOutput     bool            // True when in scrollback mode

    // Search in scrollback
    searchState      *SearchState
    searchMatches    []Match
    currentMatch     int

    // Selection
    selectionState   *SelectionState

    // Metadata
    title           string
    workingDir      string
    shellPID        int
}

type RingBuffer struct {
    lines    [][]byte
    head     int
    tail     int
    capacity int
}

func (p *TerminalPane) EnterScrollbackMode() {
    p.frozenOutput = true
    p.view. Editable = false

    // Show scrollback indicator in status line
    p.updateStatusLine("[SCROLLBACK] Use / to search, q to exit")

    // Enable mouse selection
    p.selectionState = &SelectionState{Active: false}
}

func (p *TerminalPane) ExitScrollbackMode() {
    p.frozenOutput = false
    p.selectionState = nil

    // Scroll to bottom and resume output
    p.view.ScrollToBottom()
    p.updateStatusLine("")
}

func (p *TerminalPane) SearchScrollback(pattern string) error {
    regex, err := regexp. Compile(pattern)
    if err != nil {
        return err
    }

    p.searchMatches = nil
    for i, line := range p. scrollbackBuffer.AllLines() {
        matches := regex.FindAllIndex(line, -1)
        for _, m := range matches {
            p.searchMatches = append(p.searchMatches, Match{
                Line:  i,
                Start: m[0],
                End:   m[1],
            })
        }
    }

    if len(p.searchMatches) > 0 {
        p.currentMatch = 0
        p. jumpToMatch(0)
    }

    return nil
}
```

---

## Estimated Development Effort

| Task | Effort | Dependencies | Notes |
|------|--------|--------------|-------|
| **Core PTY multiplexing** | 2-3 weeks | creack/pty | Multiple shells, proper lifecycle, signal handling |
| **Layout system (splits/tabs)** | 1-2 weeks | gocui | Leverage existing view system, add split logic |
| **Scrollback with search** | 1-2 weeks | - | Ring buffer, regex search, match highlighting |
| **Mouse selection & copy** | 1 week | atotto/clipboard | Character/block selection, OSC 52 support |
| **Configuration system** | 1 week | gopkg. in/yaml.v3 | Extend lazygit patterns, add session configs |
| **Keybinding system** | 1 week | - | Pass-through mode, leader keys, vim-style |
| **Session management** | 1-2 weeks | - | Detach/attach, persistence, naming |
| **Status line & UI chrome** | 1 week | - | Pane titles, tabs, indicators |
| **Testing & polish** | 2-3 weeks | - | Edge cases, terminal compatibility |

**Total estimated time: 10-16 weeks** for a single developer to reach MVP.

---

## Advantages of This Approach

### 1. Go's Simplicity
- **Single binary distribution** - No runtime dependencies
- **Cross-platform** - Windows, macOS, Linux from same codebase
- **Fast compilation** - Quick iteration during development

### 2. gocui's Maturity
- **Battle-tested** in lazygit (100k+ GitHub stars project)
- **Active maintenance** by Jesse Duffield
- **Comprehensive feature set** for TUI applications

### 3. tcell's Terminal Support
- **Wide terminal compatibility** - xterm, iTerm2, Windows Terminal, etc.
- **True color support** - 24-bit colors where available
- **Proper mouse handling** - Including scroll wheel, drag, etc.

### 4. Existing Patterns to Reuse
- Context management system
- View/layout management
- Configuration parsing and live reload
- Keybinding system with custom commands
- Background routine management

---

## Alternative Frameworks

While gocui (as enhanced by lazygit) is an excellent choice, consider these alternatives:

### Bubbletea (charmbracelet/bubbletea)

```go
// Elm-architecture style TUI framework
type Model struct {
    panes    []Pane
    focused  int
    // ...
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea. KeyMsg:
        // Handle key press
    case tea. MouseMsg:
        // Handle mouse event
    }
    return m, nil
}

func (m Model) View() string {
    // Render the UI
    return lipgloss.JoinHorizontal(
        lipgloss.Left,
        m. renderPane(0),
        m.renderPane(1),
    )
}
```

**Pros:**
- Modern Elm-architecture (functional, predictable)
- Excellent documentation
- Active community (Charm ecosystem)
- Beautiful default styling with Lipgloss

**Cons:**
- Less fine-grained control over rendering
- Escape sequence handling requires more work
- Newer, less battle-tested for complex apps

### tview (rivo/tview)

```go
// Widget-based TUI library
app := tview.NewApplication()
grid := tview.NewGrid()
    . SetRows(0, 1)    // Flexible row, status bar
    .SetColumns(0, 0) // Two equal columns

terminal1 := tview. NewTextView()
terminal2 := tview.NewTextView()

grid.AddItem(terminal1, 0, 0, 1, 1, 0, 0, true)
grid.AddItem(terminal2, 0, 1, 1, 1, 0, 0, false)

app.SetRoot(grid, true). Run()
```

**Pros:**
- Higher-level widgets (forms, tables, trees)
- Built-in layout primitives
- Good for form-heavy applications

**Cons:**
- Less control for terminal emulation needs
- Widget abstraction may fight against PTY requirements

### Recommendation

**For a terminal multiplexer, gocui (lazygit's fork) is the best choice** because:

1.  It provides the lowest-level control needed for proper PTY integration
2.  Lazygit has already solved many similar problems (view management, scrolling, mouse)
3. The patterns are proven at scale
4. You can study and adapt working code

---

## Code References

### Essential Files to Study in Lazygit

| File | Purpose | Relevance to Multiplexer |
|------|---------|-------------------------|
| `pkg/gui/gui.go` | Main GUI orchestration | Core structure to adapt |
| `pkg/gui/layout.go` | View positioning and resize | Layout system foundation |
| `pkg/gui/context.go` | Focus and context management | Pane focus management |
| `pkg/gui/controllers/vertical_scroll_controller.go` | Scrolling implementation | Scrollback behavior |
| `pkg/gui/controllers/list_controller.go` | Mouse handling patterns | Selection patterns |
| `pkg/gui/context/view_trait.go` | View abstraction layer | View interface patterns |
| `pkg/config/user_config. go` | Configuration structure | Config system patterns |
| `pkg/gui/global_handlers.go` | Global key handlers | Keybinding patterns |

### Key External Dependencies

```go
// go.mod essentials for a multiplexer
require (
    github. com/jesseduffield/gocui v0. 3.1  // Or fork your own
    github. com/gdamore/tcell/v2 v2.9.0     // Terminal handling
    github.com/creack/pty v1.1.11          // PTY management
    github.com/atotto/clipboard v0.1.4     // System clipboard
    gopkg.in/yaml.v3 v3.0.1                // Configuration
    github.com/samber/lo v1.31.0           // Go utilities
)
```

---

## Next Steps

1. **Fork jesseduffield/gocui** - You'll likely need custom modifications
2. **Create minimal PTY wrapper** - Test basic shell spawning and I/O
3.  **Prototype single-pane terminal** - Get basic rendering working
4. **Add split layout** - Horizontal and vertical splits
5.  **Implement scrollback** - Ring buffer with mouse wheel support
6. **Add selection and copy** - Mouse and keyboard selection
7. **Build configuration system** - YAML-based with hot reload
8. **Session management** - Detach/attach functionality
---
---

## Resources

- [Lazygit Repository](https://github. com/jesseduffield/lazygit)
- [gocui (lazygit fork)](https://github. com/jesseduffield/gocui)
- [tcell Documentation](https://github.com/gdamore/tcell)
- [PTY package](https://github.com/creack/pty)
- [Bubbletea](https://github.com/charmbracelet/bubbletea) - Alternative framework
- [tview](https://github.com/rivo/tview) - Alternative framework

---
