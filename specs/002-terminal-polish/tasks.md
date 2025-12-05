# Tasks: Terminal Polish - From POC to Alpha

**Input**: Design documents from `/specs/002-terminal-polish/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Shell Exit Detection (Critical) 🎯

**Purpose**: Tabs close automatically when shell exits

### Tab Exit Callback
- [ ] T101 Add `onExit chan struct{}` field to `internal/pty/pty.go` PTY struct
- [ ] T102 Add `Wait()` method to PTY that blocks until process exits
- [ ] T103 Add `ExitCode() int` method to PTY to get process exit status
- [ ] T104 [P] Add `OnClosed func()` callback to `internal/tabs/tab.go`

### GUI Integration
- [ ] T105 Modify read goroutine in `internal/gui/gui.go` to detect EOF
- [ ] T106 On EOF, call tab close handler instead of just returning
- [ ] T107 Implement `handleTabExit(tabID string)` in gui.go
- [ ] T108 If closing last tab, call `Quit()` cleanly

### Testing
- [ ] T109 Manual test: `exit` command closes tab
- [ ] T110 Manual test: `Ctrl+D` closes tab
- [ ] T111 Manual test: Last tab exit quits Glide

---

## Phase 2: Clean Application Exit (Critical) 🎯

**Purpose**: No screen artifacts when quitting

### Graceful Process Shutdown
- [ ] T201 Implement `GracefulClose()` in `internal/pty/pty.go`
- [ ] T202 Shutdown sequence: SIGHUP → 200ms wait → SIGTERM → 300ms wait → SIGKILL
- [ ] T203 Use `cmd.Process.Signal()` instead of `Kill()`
- [ ] T204 Ensure `Wait()` is called to reap zombie processes

### Screen Cleanup
- [ ] T205 Add `cleanup()` method to `internal/gui/gui.go`
- [ ] T206 Call `screen.Fini()` in cleanup
- [ ] T207 Print reset sequence after Fini: `\033c\033[H\033[2J`
- [ ] T208 Wrap main Run() with defer for panic recovery cleanup

### Exit Path Verification
- [ ] T209 Ensure cleanup called from `Close()` method
- [ ] T210 Ensure cleanup called from signal handlers
- [ ] T211 [P] Add `sync.Once` to prevent double cleanup

### Testing
- [ ] T212 Manual test: `Ctrl+W` on last tab leaves clean screen
- [ ] T213 Manual test: Kill glide process leaves clean screen
- [ ] T214 Manual test: No zombie processes after exit

---

## Phase 3: Environment Setup (Important)

**Purpose**: Programs detect terminal capabilities

### PTY Environment
- [ ] T301 Set `TERM=xterm-256color` in PTY spawn
- [ ] T302 Set `COLORTERM=truecolor` for true color support
- [ ] T303 Set `GLIDE=1` to indicate running inside Glide
- [ ] T304 Set `GLIDE_TAB=<tab-id>` for tab identification
- [ ] T305 Ensure `SHELL` env var is preserved

### Configuration Option
- [ ] T306 Add `terminal.term_type` config option
- [ ] T307 Default to `xterm-256color`, allow override

### Testing
- [ ] T308 Manual test: `echo $TERM` shows correct value
- [ ] T309 Manual test: `echo $COLORTERM` shows truecolor
- [ ] T310 Manual test: colored output works (e.g., `ls --color`)

---

## Phase 4: Signal Handling (Important)

**Purpose**: Ctrl+C works, resize propagates

### Window Resize
- [ ] T401 Add SIGWINCH handler in `internal/gui/gui.go`
- [ ] T402 On SIGWINCH, call `screen.Sync()` and resize all tabs
- [ ] T403 Send SIGWINCH to all PTY process groups
- [ ] T404 Verify tcell already handles resize events

### Process Group Setup
- [ ] T405 Set process group on PTY spawn with `Setpgid`
- [ ] T406 Store PGID in PTY struct for signal delivery
- [ ] T407 Use `-pgid` for signals to reach all children

### Application Signals
- [ ] T408 Add SIGTERM handler for clean shutdown
- [ ] T409 Add SIGINT handler (may want to forward, not quit)
- [ ] T410 Add SIGHUP handler for clean shutdown

### Testing
- [ ] T411 Manual test: Window resize updates terminal
- [ ] T412 Manual test: `Ctrl+C` interrupts running command
- [ ] T413 Manual test: `kill <glide-pid>` exits cleanly

---

## Phase 5: Alternate Screen Buffer (Important)

**Purpose**: vim, htop, less work correctly

### Buffer Structure
- [ ] T501 Add `altBuffer *ScreenBuffer` to `internal/terminal/terminal.go`
- [ ] T502 Add `inAltScreen bool` flag
- [ ] T503 Add `savedCursorMain/Alt CursorState` for cursor save/restore
- [ ] T504 Initialize altBuffer in `NewTerminal()`

### Parser Sequences
- [ ] T505 Handle `CSI ?1049h` in parser - enter alternate screen
- [ ] T506 Handle `CSI ?1049l` in parser - leave alternate screen
- [ ] T507 Handle `CSI ?47h/l` - older alternate buffer sequence
- [ ] T508 Handle `CSI ?1047h/l` - variant alternate buffer

### Buffer Switching
- [ ] T509 Implement `enterAlternateScreen()` in terminal.go
- [ ] T510 Implement `leaveAlternateScreen()` in terminal.go
- [ ] T511 Save/restore cursor position on switch
- [ ] T512 Clear alternate buffer on enter

### Rendering
- [ ] T513 Update renderer to use `activeBuffer` (main or alt)
- [ ] T514 Ensure scrollback is disabled in alternate mode

### Testing
- [ ] T515 Manual test: `vim` opens correctly
- [ ] T516 Manual test: Exit vim restores previous content
- [ ] T517 Manual test: `htop` displays correctly
- [ ] T518 Manual test: `less` scrolling works

---

## Phase 6: Robust PTY Handling (Polish)

**Purpose**: Handle edge cases gracefully

### Error Classification
- [ ] T601 Distinguish EOF from error in PTY read
- [ ] T602 Log PTY errors without crashing
- [ ] T603 Handle EAGAIN gracefully (retry)

### Output Rate Limiting
- [ ] T604 Add output buffer with size limit
- [ ] T605 Drop old output if buffer overflows (keep recent)
- [ ] T606 Ensure UI remains responsive during flood

### Timeout Handling
- [ ] T607 Add timeout to graceful shutdown (total 2s max)
- [ ] T608 Force kill after timeout expires
- [ ] T609 Log warning if force kill was needed

### Testing
- [ ] T610 Manual test: `yes` command doesn't freeze UI
- [ ] T611 Manual test: Closing tab during `yes` works
- [ ] T612 Manual test: Multiple rapid tab open/close

---

## Dependency Graph

```
Phase 1 (Exit Detection) ─────┐
         │                    │
         ▼                    │
Phase 2 (Clean Exit) ◄────────┘
         │
         ├──────────────────────┐
         ▼                      ▼
Phase 3 (Environment)    Phase 4 (Signals)
         │                      │
         └──────────┬───────────┘
                    ▼
           Phase 5 (Alt Buffer)
                    │
                    ▼
           Phase 6 (Robustness)
```

---

## Priority Order (for time-constrained implementation)

**Must Have (P0)**:
- Phase 1: T101-T108 (shell exit detection)
- Phase 2: T201-T211 (clean exit)

**Should Have (P1)**:
- Phase 3: T301-T305 (environment)
- Phase 4: T401-T410 (signals)

**Nice to Have (P2)**:
- Phase 5: T501-T514 (alternate buffer)
- Phase 6: T601-T609 (robustness)

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Exit Detection | 11 | Medium | 2h |
| 2. Clean Exit | 14 | Medium | 2h |
| 3. Environment | 10 | Low | 1h |
| 4. Signals | 13 | Medium | 2h |
| 5. Alt Buffer | 18 | High | 3h |
| 6. Robustness | 12 | Medium | 2h |
| **Total** | **78** | | **~12h** |
