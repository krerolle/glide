# Plan: Terminal Polish - Technical Implementation

**Spec**: 002-terminal-polish
**Date**: 2025-12-05

## Current State Analysis

### Existing Components
- `internal/pty/pty.go` - Basic PTY wrapper, uses `Kill()` which is brutal
- `internal/gui/gui.go` - Main event loop, basic keybinding handling
- `internal/terminal/` - Terminal emulator, no alternate buffer support
- `internal/tabs/` - Tab management, no exit detection
- `internal/config/` - Configuration loading, no hot-reload
- `internal/keybindings/` - Key registry, needs chord mode support

### Known Bugs to Fix
1. **Shell exit doesn't close tab** - Tab stays open with empty prompt
2. **Mouse selection broken** - Random/incorrect selection behavior
3. **Scrollback broken** - Shift+PageUp/Down fails, mouse scroll stuck at top
4. **Click shows white cursor block** - Visual artifact on click

### Key Issues Identified
1. No shell exit detection - Read goroutine doesn't signal tab closure
2. Brutal process kill - Uses SIGKILL, not graceful SIGHUP→SIGTERM→SIGKILL
3. No screen cleanup - `screen.Fini()` called but no explicit cleanup
4. Missing TERM env - PTY doesn't set proper terminal type
5. No alternate buffer - vim/htop won't work correctly
6. No signal handling - SIGWINCH not properly handled
7. Direct keybindings conflict with shell - Need chord-based approach

---

## Architecture Changes

### Package Structure
```
internal/
├── pty/
│   └── pty.go          # Enhanced with graceful shutdown, env setup
├── gui/
│   └── gui.go          # Add signal handling, clean exit, chord mode
├── terminal/
│   ├── terminal.go     # Add alternate buffer support
│   ├── parser.go       # Handle alternate buffer sequences
│   └── links.go        # NEW: URL detection and handling
├── tabs/
│   └── manager.go      # Add tab exit callback
├── config/
│   ├── config.go       # Add hot-reload support
│   └── watcher.go      # NEW: fsnotify config watcher
├── keybindings/
│   └── chord.go        # NEW: Chord-based keybinding state machine
└── selection/
    └── selection.go    # Fix mouse selection bugs
```

---

## Technical Stack

### Dependencies (existing)
- `github.com/creack/pty` - PTY operations
- `github.com/gdamore/tcell/v2` - Terminal UI
- `gopkg.in/yaml.v3` - Configuration

### New Dependencies
- `github.com/fsnotify/fsnotify` - Config file watching for hot-reload

---

## Implementation Phases

### Phase 1: Chord-based Keybindings (Critical)
**Goal**: All Glide commands use Ctrl+G prefix, shell shortcuts pass through

Files to modify:
- `internal/gui/gui.go` - Input handling state machine
- `internal/keybindings/chord.go` - NEW: Chord state machine

Changes:
1. Implement prefix key state machine (Normal → Pending → Execute/Timeout)
2. Ctrl+G enters pending mode, show indicator in status bar
3. T/K/Q after prefix execute Glide commands
4. Other keys or timeout forward Ctrl+G + key to PTY
5. Shift+Arrow exceptions handle directly (no prefix)

### Phase 2: Shell Exit Detection (Critical)
**Goal**: Tabs close when shell exits

Files to modify:
- `internal/gui/gui.go` - Handle PTY read EOF
- `internal/tabs/tab.go` - Add OnClose callback
- `internal/pty/pty.go` - Add Wait() and ExitCode() methods

Changes:
1. PTY read goroutine detects EOF/error → signals tab closure
2. Tab manager removes tab and cleans up
3. If last tab, trigger clean Glide exit

### Phase 3: Clean Application Exit (Critical)
**Goal**: No screen artifacts on exit

Files to modify:
- `internal/gui/gui.go` - Add cleanup sequence
- `internal/pty/pty.go` - Graceful process termination

Changes:
1. Implement graceful shutdown: SIGHUP → wait → SIGTERM → wait → SIGKILL
2. Ensure `screen.Fini()` is called in all exit paths
3. Add explicit screen clear after Fini()
4. Handle panic recovery with cleanup

### Phase 4: Fix Mouse Selection (Critical)
**Goal**: Mouse selection works correctly

Files to modify:
- `internal/selection/selection.go` - Fix selection logic
- `internal/gui/gui.go` - Fix mouse event handling

Changes:
1. Debug and fix coordinate calculation
2. Ensure selection bounds are within buffer
3. Fix PRIMARY clipboard integration
4. Remove white cursor block artifact

### Phase 5: Fix Scrollback (Critical)
**Goal**: Scrollback navigation works

Files to modify:
- `internal/terminal/terminal.go` - Scroll position handling
- `internal/gui/gui.go` - Keyboard and mouse scroll events

Changes:
1. Fix Shift+PageUp/PageDown handling
2. Fix mouse wheel scroll
3. Ensure scroll position resets on new output
4. Add scroll position indicator

### Phase 6: Environment Setup (Important)
**Goal**: Programs detect terminal capabilities correctly

Files to modify:
- `internal/pty/pty.go` - Set environment variables

Changes:
1. Set `TERM=xterm-256color`
2. Set `COLORTERM=truecolor`
3. Set `GLIDE=1` and `GLIDE_TAB=<id>`
4. Ensure `SHELL` is set correctly

### Phase 7: Signal Handling (Important)
**Goal**: Resize works, clean shutdown on signals

Files to modify:
- `internal/gui/gui.go` - Signal handler setup
- `internal/pty/pty.go` - Process group handling

Changes:
1. Set up SIGWINCH handler → resize all PTYs
2. Set up SIGTERM/SIGHUP handlers for clean shutdown
3. Use process groups for proper signal delivery

### Phase 8: Alternate Screen Buffer (Important)
**Goal**: vim, less, git log work correctly

Files to modify:
- `internal/terminal/terminal.go` - Alternate buffer state
- `internal/terminal/parser.go` - Handle escape sequences
- `internal/terminal/buffer.go` - Separate alternate buffer

Changes:
1. Add `alternateScreen` boolean flag
2. Add separate `altBuffer *ScreenBuffer`
3. Handle CSI ?1049h/l sequences
4. Save/restore cursor on buffer switch
5. Disable scrollback in alternate mode

### Phase 9: Clickable Links (Important)
**Goal**: URLs in terminal are clickable

Files to create/modify:
- `internal/terminal/links.go` - NEW: URL detection
- `internal/gui/gui.go` - Ctrl+Click handling

Changes:
1. Regex-based URL detection on rendered content
2. Underline URLs visually
3. Ctrl+Click opens URL with xdg-open

### Phase 10: Hot-Reload Configuration (Important)
**Goal**: Config changes apply without restart

Files to create/modify:
- `internal/config/watcher.go` - NEW: fsnotify watcher
- `internal/config/config.go` - Reload logic
- `internal/gui/gui.go` - Apply reloaded config

Changes:
1. Watch config file with fsnotify
2. On change, re-parse and validate config
3. Apply new keybindings, settings
4. Show status bar message on reload

### Phase 11: Robust PTY Handling (Polish)
**Goal**: Handle edge cases gracefully

Files to modify:
- `internal/gui/gui.go` - Error handling in read loop
- `internal/pty/pty.go` - Better error classification

Changes:
1. Distinguish EOF (normal exit) from errors
2. Rate-limit output processing to prevent UI freeze
3. Add timeout for process termination

---

## Data Model Changes

### Terminal State (terminal.go)
```go
type Terminal struct {
    // Existing fields...

    // New fields for alternate buffer
    mainBuffer      *ScreenBuffer
    altBuffer       *ScreenBuffer
    activeBuffer    *ScreenBuffer  // Points to main or alt
    inAltScreen     bool
    savedCursorMain CursorState
    savedCursorAlt  CursorState
}
```

### PTY Enhancement (pty.go)
```go
type PTY struct {
    cmd       *exec.Cmd
    ptmx      *os.File
    pid       int           // For signal handling
    pgid      int           // Process group ID
    exited    chan struct{} // Signals process exit
    exitCode  int
}
```

### Chord State (keybindings/chord.go)
```go
type ChordState int

const (
    ChordNormal ChordState = iota
    ChordPending  // After prefix key, waiting for command
)

type ChordHandler struct {
    state       ChordState
    prefixKey   tcell.Key
    prefixMod   tcell.ModMask
    timeout     time.Duration
    timer       *time.Timer
    bindings    map[rune]func()  // Key after prefix -> action
}
```

### Config Watcher (config/watcher.go)
```go
type ConfigWatcher struct {
    watcher    *fsnotify.Watcher
    configPath string
    onChange   func(*Config)
    onError    func(error)
}
```

---

## File Changes Summary

| File | Changes | Priority |
|------|---------|----------|
| `internal/gui/gui.go` | Chord mode, exit detection, cleanup, signals | Critical |
| `internal/keybindings/chord.go` | NEW: Chord state machine | Critical |
| `internal/pty/pty.go` | Graceful shutdown, env, process groups | Critical |
| `internal/tabs/tab.go` | OnClose callback | Critical |
| `internal/selection/selection.go` | Fix mouse selection bugs | Critical |
| `internal/terminal/terminal.go` | Fix scrollback, alternate buffer | Critical |
| `internal/terminal/parser.go` | CSI ?1049h/l handling | Important |
| `internal/terminal/links.go` | NEW: URL detection | Important |
| `internal/config/watcher.go` | NEW: Hot-reload watcher | Important |
| `internal/config/config.go` | Reload support | Important |

---

## Testing Strategy

### Manual Testing Checklist

**Transparency & Keybindings**:
- [ ] `Ctrl+C` interrupts running command (passes through)
- [ ] `Ctrl+L` clears screen (passes through)
- [ ] `Ctrl+R` opens reverse search (passes through)
- [ ] Arrow keys work in shell
- [ ] Tab completion works
- [ ] `Ctrl+G, T` creates new tab
- [ ] `Ctrl+G, K` closes current tab
- [ ] `Ctrl+G, Q` quits Glide
- [ ] `Shift+Left/Right` navigates tabs
- [ ] Prefix timeout forwards Ctrl+G to shell

**Shell Exit**:
- [ ] `exit` command closes tab
- [ ] `Ctrl+D` closes tab
- [ ] Closing last tab exits Glide cleanly

**Application Exit**:
- [ ] Screen is clean after exit (no artifacts)
- [ ] `kill <pid>` exits cleanly

**Mouse & Clipboard**:
- [ ] Mouse drag selects text correctly
- [ ] Selection is highlighted visually
- [ ] Middle-click pastes selected text
- [ ] No white cursor block on click

**Scrollback**:
- [ ] Shift+PageUp scrolls up
- [ ] Shift+PageDown scrolls down
- [ ] Mouse wheel scrolls
- [ ] New output resets scroll position

**Applications**:
- [ ] `vim` opens and closes correctly
- [ ] `less` works with scrolling
- [ ] `git log` displays correctly
- [ ] Exit vim restores previous content

**Links**:
- [ ] URLs are underlined in output
- [ ] Ctrl+Click opens URL in browser

**Hot-Reload**:
- [ ] Edit config file, changes apply
- [ ] Status bar shows "Config reloaded"
- [ ] Invalid config shows error, doesn't crash

**Edge Cases**:
- [ ] `yes | head -1000` doesn't freeze UI
- [ ] Rapid tab open/close works
- [ ] Window resize updates all tabs

---

## Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| Chord mode complexity | Medium | Simple state machine, good tests |
| tcell cleanup issues | High | Test on VS Code terminal specifically |
| Process zombie leaks | Medium | Proper Wait() calls |
| Race conditions on exit | Medium | Mutex protection |
| fsnotify reliability | Low | Fallback to polling if needed |
| URL detection performance | Low | Lazy detection, cache results |

---

## Estimated Effort

| Phase | Effort | Priority |
|-------|--------|----------|
| Phase 1: Chord-based Keybindings | 2h | Critical |
| Phase 2: Shell Exit Detection | 2h | Critical |
| Phase 3: Clean Application Exit | 2h | Critical |
| Phase 4: Fix Mouse Selection | 2h | Critical |
| Phase 5: Fix Scrollback | 2h | Critical |
| Phase 6: Environment Setup | 1h | Important |
| Phase 7: Signal Handling | 2h | Important |
| Phase 8: Alternate Screen Buffer | 3h | Important |
| Phase 9: Clickable Links | 2h | Important |
| Phase 10: Hot-Reload Configuration | 2h | Important |
| Phase 11: Robust PTY Handling | 2h | Polish |
| **Total** | **22h** | |

---

## Dependencies Graph

```
Phase 1 (Chord Keybindings) ──┐
                              │
Phase 2 (Exit Detection) ─────┤
         │                    │
         ▼                    │
Phase 3 (Clean Exit) ◄────────┘
         │
         ├──────────────────────────────┐
         ▼                              ▼
Phase 4 (Mouse Selection)        Phase 5 (Scrollback)
         │                              │
         └──────────┬───────────────────┘
                    │
         ┌──────────┼──────────┐
         ▼          ▼          ▼
Phase 6       Phase 7       Phase 8
(Env)        (Signals)    (Alt Buffer)
         │          │          │
         └──────────┼──────────┘
                    ▼
         ┌──────────┴──────────┐
         ▼                     ▼
    Phase 9              Phase 10
   (Links)             (Hot-Reload)
         │                     │
         └──────────┬──────────┘
                    ▼
              Phase 11
            (Robustness)
```
