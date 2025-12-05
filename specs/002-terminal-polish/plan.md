# Plan: Terminal Polish - Technical Implementation

**Spec**: 002-terminal-polish  
**Date**: 2025-12-05

## Current State Analysis

### Existing Components
- `internal/pty/pty.go` - Basic PTY wrapper, uses `Kill()` which is brutal
- `internal/gui/gui.go` - Main event loop, no signal handling
- `internal/terminal/` - Terminal emulator, no alternate buffer support
- `internal/tabs/` - Tab management, no exit detection

### Key Issues Identified
1. **No shell exit detection** - Read goroutine doesn't signal tab closure
2. **Brutal process kill** - Uses SIGKILL, not graceful SIGHUP→SIGTERM→SIGKILL
3. **No screen cleanup** - `screen.Fini()` called but no explicit cleanup
4. **Missing TERM env** - PTY doesn't set proper terminal type
5. **No alternate buffer** - vim/htop won't work correctly
6. **No signal handling** - SIGWINCH, SIGINT not properly handled

---

## Architecture Changes

### Package Structure (no new packages)
```
internal/
├── pty/
│   └── pty.go          # Enhanced with graceful shutdown, env setup
├── gui/
│   └── gui.go          # Add signal handling, clean exit
├── terminal/
│   ├── terminal.go     # Add alternate buffer support
│   └── parser.go       # Handle alternate buffer sequences
└── tabs/
    └── manager.go      # Add tab exit callback
```

---

## Technical Stack

### Dependencies (existing)
- `github.com/creack/pty` - PTY operations
- `github.com/gdamore/tcell/v2` - Terminal UI

### New Dependencies
- `golang.org/x/sys/unix` - For signal handling and process groups (optional, can use syscall)

---

## Implementation Phases

### Phase 1: Shell Exit Detection (Critical)
**Goal**: Tabs close when shell exits

Files to modify:
- `internal/gui/gui.go` - Handle PTY read EOF
- `internal/tabs/tab.go` - Add OnClose callback

Changes:
1. PTY read goroutine detects EOF/error → signals tab closure
2. Tab manager removes tab and cleans up
3. If last tab, trigger clean Glide exit

### Phase 2: Clean Application Exit (Critical)
**Goal**: No screen artifacts on exit

Files to modify:
- `internal/gui/gui.go` - Add cleanup sequence
- `internal/pty/pty.go` - Graceful process termination

Changes:
1. Implement graceful shutdown: SIGHUP → wait → SIGTERM → wait → SIGKILL
2. Ensure `screen.Fini()` is called in all exit paths
3. Add explicit screen clear after Fini()
4. Handle panic recovery with cleanup

### Phase 3: Environment Setup (Important)
**Goal**: Programs detect terminal capabilities correctly

Files to modify:
- `internal/pty/pty.go` - Set environment variables

Changes:
1. Set `TERM=xterm-256color`
2. Set `COLORTERM=truecolor`
3. Set `GLIDE=1` and `GLIDE_TAB=<id>`
4. Ensure `SHELL` is set correctly

### Phase 4: Signal Handling (Important)
**Goal**: Ctrl+C works, resize works

Files to modify:
- `internal/gui/gui.go` - Signal handler setup
- `internal/pty/pty.go` - Process group handling

Changes:
1. Set up SIGWINCH handler → resize all PTYs
2. Ensure Ctrl+C is forwarded (already works via PTY, verify)
3. Set up SIGTERM/SIGINT handlers for clean shutdown
4. Use process groups for proper signal delivery

### Phase 5: Alternate Screen Buffer (Important)
**Goal**: vim, htop, less work correctly

Files to modify:
- `internal/terminal/terminal.go` - Alternate buffer state
- `internal/terminal/parser.go` - Handle escape sequences
- `internal/terminal/buffer.go` - Separate alternate buffer

Changes:
1. Add `alternateScreen` boolean flag
2. Add separate `altBuffer *ScreenBuffer`
3. Handle CSI ?1049h/l sequences
4. Save/restore cursor on buffer switch

### Phase 6: Robust PTY Handling (Polish)
**Goal**: Handle edge cases gracefully

Files to modify:
- `internal/gui/gui.go` - Error handling in read loop
- `internal/pty/pty.go` - Better error classification

Changes:
1. Distinguish EOF (normal exit) from errors
2. Rate-limit output processing to prevent UI freeze
3. Handle EAGAIN/EWOULDBLOCK properly
4. Add timeout for process termination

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

---

## File Changes Summary

| File | Changes | Priority |
|------|---------|----------|
| `internal/gui/gui.go` | Exit detection, cleanup, signals | Critical |
| `internal/pty/pty.go` | Graceful shutdown, env, process groups | Critical |
| `internal/tabs/tab.go` | OnClose callback | Critical |
| `internal/tabs/manager.go` | Tab removal on exit | Critical |
| `internal/terminal/terminal.go` | Alternate buffer | Important |
| `internal/terminal/parser.go` | CSI ?1049h/l handling | Important |
| `internal/terminal/buffer.go` | Alt buffer allocation | Important |

---

## Testing Strategy

### Manual Testing Checklist
- [ ] `exit` command closes tab
- [ ] `Ctrl+D` closes tab  
- [ ] Closing last tab exits Glide cleanly
- [ ] Screen is clean after exit (no artifacts)
- [ ] `vim` opens and closes correctly
- [ ] `htop` displays and exits correctly
- [ ] `less` works with scrolling
- [ ] `Ctrl+C` interrupts `sleep 100`
- [ ] Window resize updates all tabs
- [ ] `cat /dev/urandom | head -c 1000000` doesn't crash

### Unit Tests (if time permits)
- PTY graceful shutdown sequence
- Alternate buffer switching
- Environment variable setup

---

## Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| tcell cleanup issues | High | Test on multiple terminals |
| Process zombie leaks | Medium | Proper Wait() calls |
| Race conditions on exit | Medium | Mutex protection |
| Alternate buffer edge cases | Low | Focus on common programs |

---

## Estimated Effort

| Phase | Effort | Priority |
|-------|--------|----------|
| Phase 1: Shell Exit Detection | 2h | Critical |
| Phase 2: Clean Application Exit | 2h | Critical |
| Phase 3: Environment Setup | 1h | Important |
| Phase 4: Signal Handling | 2h | Important |
| Phase 5: Alternate Screen Buffer | 3h | Important |
| Phase 6: Robust PTY Handling | 2h | Polish |
| **Total** | **12h** | |
