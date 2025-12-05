# Research: Modern Terminal Multiplexer

**Feature**: 001-terminal-multiplexer
**Date**: 2025-12-05

## TUI Framework Selection

### Decision: jesseduffield/gocui fork with tcell/v2

**Rationale**:
- Battle-tested in Lazygit with millions of users
- Excellent view management and layout system
- Built-in mouse support and scrolling infrastructure
- Already uses tcell/v2 for terminal I/O
- Comprehensive event handling system

**Alternatives Considered**:
| Framework | Pros | Cons | Why Rejected |
|-----------|------|------|--------------|
| tview | Popular, good documentation | Less flexible layout, no Lazygit patterns | Doesn't match our architecture inspiration |
| bubbletea | Modern, Elm-inspired | Different paradigm, steeper learning curve | Would require rethinking entire approach |
| termbox-go | Simple, lightweight | Deprecated, limited features | No longer maintained |
| Raw tcell | Full control | More code to write | Too low-level for this scope |

## PTY Management

### Decision: creack/pty

**Rationale**:
- Standard Go library for PTY operations
- Cross-platform support (Linux, macOS, BSD)
- Already used by Lazygit successfully
- Simple API for spawning shells and managing I/O

**Key Implementation Notes**:
- Use `pty.Start()` to spawn shell with PTY
- Handle window resize with `pty.Setsize()`
- Non-blocking read with goroutines
- Proper cleanup on pane close

## Scrollback Buffer Design

### Decision: Custom ring buffer implementation

**Rationale**:
- Need efficient append and truncation for 100k+ lines
- Must support viewport rendering without copying
- Standard library doesn't provide suitable structure

**Design**:
```
RingBuffer[Line]
├── capacity: int (configurable, default 100,000)
├── head: int (oldest line index)
├── tail: int (newest line index)
├── lines: []Line (pre-allocated)
└── Methods:
    ├── Append(line Line)
    ├── GetRange(start, end int) []Line
    └── Len() int
```

**Performance Considerations**:
- Pre-allocate full capacity to avoid GC pressure
- Viewport rendering reads slice without copy
- Truncation is O(1) - just move head pointer

## Clipboard Integration

### Decision: Platform-specific implementations with interface

**Rationale**:
- No reliable cross-platform Go clipboard library
- Need to handle headless/SSH scenarios
- OSC 52 escape sequence as fallback

**Implementation Strategy**:
| Platform | Primary Method | Fallback |
|----------|---------------|----------|
| Linux (X11) | xclip/xsel | OSC 52 |
| Linux (Wayland) | wl-copy/wl-paste | OSC 52 |
| macOS | pbcopy/pbpaste | OSC 52 |
| Windows/WSL | clip.exe | OSC 52 |

**Interface**:
```go
type Clipboard interface {
    Copy(text string) error
    Paste() (string, error)
    Available() bool
}
```

## Layout Algorithm

### Decision: Binary tree with relative sizing

**Rationale**:
- Matches tmux/Lazygit mental model
- Efficient resize propagation
- Natural split hierarchy

**Structure**:
```
LayoutNode
├── Type: Leaf | HSplit | VSplit
├── Ratio: float64 (0.0-1.0, position of split)
├── Left/Top: *LayoutNode
├── Right/Bottom: *LayoutNode
└── Pane: *Pane (only for Leaf nodes)
```

**Resize Algorithm**:
1. On window resize, recalculate from root
2. Propagate dimensions down tree
3. Each node calculates children based on ratio
4. Leaf nodes resize their pane views

## Configuration Format

### Decision: YAML with gopkg.in/yaml.v3

**Rationale**:
- Human-readable and editable
- Supports comments (unlike JSON)
- Good Go library support
- Familiar to tmux users

**Config Structure**:
```yaml
# ~/.config/glide/config.yaml
general:
  scrollback_lines: 100000
  scroll_off_margin: 2
  confirm_on_exit: true

keybindings:
  normal:
    split_horizontal: "ctrl+b %"
    split_vertical: "ctrl+b \""
    close_pane: "ctrl+b x"
  copy:
    start_selection: "v"
    copy: "y"

colors:
  focused_border: "#00ff00"
  unfocused_border: "#444444"

presets:
  active: "default"  # or "tmux"
```

## Mouse Handling

### Decision: tcell mouse events with mode-aware handling

**Rationale**:
- tcell provides consistent mouse event API
- Need different behavior per mode (normal vs copy)
- Must support graceful degradation

**Event Handling**:
| Event | Normal Mode | Copy Mode |
|-------|-------------|-----------|
| Wheel Up/Down | Scroll viewport | Scroll viewport |
| Click | Focus pane | Set selection anchor |
| Drag | (none) | Extend selection |
| Double-click | Select word | Select word |
| Triple-click | Select line | Select line |

## Session Serialization

### Decision: JSON for session files

**Rationale**:
- Structured data (not user-edited)
- Good for programmatic read/write
- Simpler than YAML for nested structures

**Session File Structure**:
```json
{
  "name": "dev",
  "created": "2025-12-05T10:00:00Z",
  "layout": {
    "type": "hsplit",
    "ratio": 0.5,
    "left": { "type": "leaf", "cwd": "/home/user/project" },
    "right": { "type": "leaf", "cwd": "/home/user/project/src" }
  }
}
```

## Testing Strategy

### Decision: Table-driven tests with testify

**Rationale**:
- Go standard practice
- Good assertion library
- Mock support for interfaces

**Test Categories**:
1. **Unit Tests**: Per-package, mock dependencies
2. **Integration Tests**: Multi-component, real PTY where possible
3. **Benchmarks**: Scroll performance, render performance

**Mocking Approach**:
- Define interfaces for external dependencies
- Use testify/mock for test doubles
- Real PTY for integration tests (Linux CI only)
