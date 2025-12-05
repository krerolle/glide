# Tasks: Terminal Polish - From POC to Alpha

**Input**: Design documents from `/specs/002-terminal-polish/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Chord-based Keybindings (Critical) 🎯

**Purpose**: All Glide commands use Ctrl+G prefix, shell shortcuts pass through unchanged

### Chord State Machine
- [ ] T101 Create `internal/keybindings/chord.go` with ChordState enum (Normal, Pending)
- [ ] T102 Implement ChordHandler struct with state, timer, bindings map
- [ ] T103 Implement `HandleKey()` method with state machine logic
- [ ] T104 Add prefix timeout (500ms) with timer management
- [ ] T105 Add configurable prefix key (default Ctrl+G)

### GUI Integration
- [ ] T106 Integrate ChordHandler into `internal/gui/gui.go` event loop
- [ ] T107 Forward non-Glide keys to PTY immediately
- [ ] T108 Show prefix indicator in status bar when in Pending state
- [ ] T109 Bind Ctrl+G,T to new tab, Ctrl+G,K to close tab, Ctrl+G,Q to quit
- [ ] T110 Handle Shift+Left/Right directly (no prefix) for tab navigation

### Configuration
- [ ] T111 Add `keybindings.prefix` config option in `internal/config/config.go`
- [ ] T112 Load prefix key from config, default to Ctrl+G

### Testing
- [ ] T113 Manual test: Ctrl+C passes through to shell
- [ ] T114 Manual test: Ctrl+G,T creates new tab
- [ ] T115 Manual test: Ctrl+G timeout forwards Ctrl+G to shell

---

## Phase 2: Shell Exit Detection (Critical) 🎯

**Purpose**: Tabs close automatically when shell exits

### PTY Enhancements
- [ ] T201 Add `exited chan struct{}` field to `internal/pty/pty.go` PTY struct
- [ ] T202 Add `Wait()` method to PTY that blocks until process exits
- [ ] T203 Add `ExitCode() int` method to PTY to get process exit status
- [ ] T204 Close `exited` channel when process exits

### Tab Exit Callback
- [ ] T205 [P] Add `OnClosed func()` callback to `internal/tabs/tab.go`

### GUI Integration
- [ ] T206 Modify read goroutine in `internal/gui/gui.go` to detect EOF
- [ ] T207 On EOF, call tab close handler instead of just returning
- [ ] T208 Implement `handleTabExit(tabID string)` in gui.go
- [ ] T209 If closing last tab, call `Quit()` cleanly

### Testing
- [ ] T210 Manual test: `exit` command closes tab
- [ ] T211 Manual test: `Ctrl+D` closes tab
- [ ] T212 Manual test: Last tab exit quits Glide

---

## Phase 3: Clean Application Exit (Critical) 🎯

**Purpose**: No screen artifacts when quitting

### Graceful Process Shutdown
- [ ] T301 Implement `GracefulClose()` in `internal/pty/pty.go`
- [ ] T302 Shutdown sequence: SIGHUP → 200ms wait → SIGTERM → 300ms wait → SIGKILL
- [ ] T303 Use `cmd.Process.Signal()` instead of `Kill()`
- [ ] T304 Ensure `Wait()` is called to reap zombie processes

### Screen Cleanup
- [ ] T305 Add `cleanup()` method to `internal/gui/gui.go`
- [ ] T306 Call `screen.Fini()` in cleanup
- [ ] T307 Print reset sequence after Fini: `\033c\033[H\033[2J`
- [ ] T308 Wrap main Run() with defer for panic recovery cleanup

### Exit Path Verification
- [ ] T309 Ensure cleanup called from `Close()` method
- [ ] T310 Ensure cleanup called from signal handlers
- [ ] T311 [P] Add `sync.Once` to prevent double cleanup

### Testing
- [ ] T312 Manual test: `Ctrl+G,K` on last tab leaves clean screen
- [ ] T313 Manual test: Kill glide process leaves clean screen
- [ ] T314 Manual test: No zombie processes after exit

---

## Phase 4: Fix Mouse Selection (Critical) 🎯

**Purpose**: Mouse selection works correctly, no visual artifacts

### Debug and Fix Selection Logic
- [ ] T401 Investigate selection coordinate calculation in `internal/selection/selection.go`
- [ ] T402 Fix start/end bounds calculation
- [ ] T403 Ensure selection coordinates are within buffer bounds
- [ ] T404 Fix visual highlighting of selected region

### Mouse Event Handling
- [ ] T405 Fix mouse button down/up/drag events in `internal/gui/gui.go`
- [ ] T406 Remove white cursor block artifact on click
- [ ] T407 Ensure selection clears on new click

### Clipboard Integration
- [ ] T408 Fix PRIMARY clipboard copy on selection
- [ ] T409 Verify middle-click paste works

### Testing
- [ ] T410 Manual test: Drag to select text
- [ ] T411 Manual test: Selected text is highlighted
- [ ] T412 Manual test: Middle-click pastes selection
- [ ] T413 Manual test: No white block on click

---

## Phase 5: Fix Scrollback (Critical) 🎯

**Purpose**: Scrollback navigation works with keyboard and mouse

### Keyboard Scroll
- [ ] T501 Fix Shift+PageUp handling in `internal/gui/gui.go`
- [ ] T502 Fix Shift+PageDown handling
- [ ] T503 Implement scroll position tracking in `internal/terminal/terminal.go`
- [ ] T504 Reset scroll position on new output

### Mouse Scroll
- [ ] T505 Fix mouse wheel up event
- [ ] T506 Fix mouse wheel down event
- [ ] T507 Ensure scroll bounds are respected

### Visual Feedback
- [ ] T508 Add scroll position indicator to status bar or scrollback area
- [ ] T509 Show "[N lines above]" or similar when scrolled

### Testing
- [ ] T510 Manual test: Shift+PageUp scrolls up
- [ ] T511 Manual test: Shift+PageDown scrolls down
- [ ] T512 Manual test: Mouse wheel scrolls
- [ ] T513 Manual test: New output resets scroll

---

## Phase 6: Environment Setup (Important)

**Purpose**: Programs detect terminal capabilities

### PTY Environment
- [ ] T601 Set `TERM=xterm-256color` in PTY spawn
- [ ] T602 Set `COLORTERM=truecolor` for true color support
- [ ] T603 Set `GLIDE=1` to indicate running inside Glide
- [ ] T604 Set `GLIDE_TAB=<tab-id>` for tab identification
- [ ] T605 Ensure `SHELL` env var is preserved

### Configuration Option
- [ ] T606 Add `terminal.term_type` config option
- [ ] T607 Default to `xterm-256color`, allow override

### Testing
- [ ] T608 Manual test: `echo $TERM` shows correct value
- [ ] T609 Manual test: `echo $COLORTERM` shows truecolor
- [ ] T610 Manual test: colored output works (e.g., `ls --color`)

---

## Phase 7: Signal Handling (Important)

**Purpose**: Resize propagates, clean shutdown on signals

### Window Resize
- [ ] T701 Add SIGWINCH handler in `internal/gui/gui.go`
- [ ] T702 On SIGWINCH, call `screen.Sync()` and resize all tabs
- [ ] T703 Send SIGWINCH to all PTY process groups
- [ ] T704 Verify tcell already handles resize events

### Process Group Setup
- [ ] T705 Set process group on PTY spawn with `Setpgid`
- [ ] T706 Store PGID in PTY struct for signal delivery
- [ ] T707 Use `-pgid` for signals to reach all children

### Application Signals
- [ ] T708 Add SIGTERM handler for clean shutdown
- [ ] T709 Add SIGHUP handler for clean shutdown

### Testing
- [ ] T710 Manual test: Window resize updates terminal
- [ ] T711 Manual test: `kill <glide-pid>` exits cleanly

---

## Phase 8: Alternate Screen Buffer (Important)

**Purpose**: vim, less, git log work correctly

### Buffer Structure
- [ ] T801 Add `altBuffer *ScreenBuffer` to `internal/terminal/terminal.go`
- [ ] T802 Add `inAltScreen bool` flag
- [ ] T803 Add `savedCursorMain/Alt CursorState` for cursor save/restore
- [ ] T804 Initialize altBuffer in `NewTerminal()`

### Parser Sequences
- [ ] T805 Handle `CSI ?1049h` in parser - enter alternate screen
- [ ] T806 Handle `CSI ?1049l` in parser - leave alternate screen
- [ ] T807 Handle `CSI ?47h/l` - older alternate buffer sequence
- [ ] T808 Handle `CSI ?1047h/l` - variant alternate buffer

### Buffer Switching
- [ ] T809 Implement `enterAlternateScreen()` in terminal.go
- [ ] T810 Implement `leaveAlternateScreen()` in terminal.go
- [ ] T811 Save/restore cursor position on switch
- [ ] T812 Clear alternate buffer on enter

### Rendering
- [ ] T813 Update renderer to use `activeBuffer` (main or alt)
- [ ] T814 Ensure scrollback is disabled in alternate mode

### Testing
- [ ] T815 Manual test: `vim` opens correctly
- [ ] T816 Manual test: Exit vim restores previous content
- [ ] T817 Manual test: `less` scrolling works
- [ ] T818 Manual test: `git log` displays correctly

---

## Phase 9: Clickable Links (Important)

**Purpose**: URLs in terminal output are clickable

### URL Detection
- [ ] T901 Create `internal/terminal/links.go`
- [ ] T902 Implement URL regex pattern (http://, https://, file://)
- [ ] T903 Detect URLs in visible buffer content
- [ ] T904 Store URL bounds for click detection

### Visual Rendering
- [ ] T905 Underline detected URLs
- [ ] T906 Use distinct color for URLs (optional)

### Click Handling
- [ ] T907 Detect Ctrl+Click in `internal/gui/gui.go`
- [ ] T908 Find URL at click position
- [ ] T909 Open URL with `xdg-open` (Linux) or appropriate command

### Testing
- [ ] T910 Manual test: URLs are visually underlined
- [ ] T911 Manual test: Ctrl+Click opens URL in browser

---

## Phase 10: Hot-Reload Configuration (Important)

**Purpose**: Config changes apply without restarting Glide

### File Watcher
- [ ] T1001 Add `github.com/fsnotify/fsnotify` to go.mod
- [ ] T1002 Create `internal/config/watcher.go`
- [ ] T1003 Implement ConfigWatcher struct with fsnotify.Watcher
- [ ] T1004 Watch config file path for changes

### Reload Logic
- [ ] T1005 On file change, re-parse config with existing loader
- [ ] T1006 Validate new config before applying
- [ ] T1007 Handle parse errors gracefully (show message, keep old config)

### Apply Changes
- [ ] T1008 Update keybindings from new config
- [ ] T1009 Update prefix key in ChordHandler
- [ ] T1010 Update terminal settings if changed

### User Feedback
- [ ] T1011 Show "Config reloaded" message in status bar
- [ ] T1012 Show "Config error: ..." message on failure

### Integration
- [ ] T1013 Start config watcher in `internal/gui/gui.go` initialization
- [ ] T1014 Stop watcher on application exit

### Testing
- [ ] T1015 Manual test: Edit config, changes apply
- [ ] T1016 Manual test: Invalid config shows error, doesn't crash
- [ ] T1017 Manual test: Prefix key change takes effect

---

## Phase 11: Robust PTY Handling (Polish)

**Purpose**: Handle edge cases gracefully

### Error Classification
- [ ] T1101 Distinguish EOF from error in PTY read
- [ ] T1102 Log PTY errors without crashing
- [ ] T1103 Handle EAGAIN gracefully (retry)

### Output Rate Limiting
- [ ] T1104 Add output buffer with size limit
- [ ] T1105 Drop old output if buffer overflows (keep recent)
- [ ] T1106 Ensure UI remains responsive during flood

### Timeout Handling
- [ ] T1107 Add timeout to graceful shutdown (total 2s max)
- [ ] T1108 Force kill after timeout expires
- [ ] T1109 Log warning if force kill was needed

### Testing
- [ ] T1110 Manual test: `yes` command doesn't freeze UI
- [ ] T1111 Manual test: Closing tab during `yes` works
- [ ] T1112 Manual test: Multiple rapid tab open/close

---

## Dependency Graph

```
Phase 1 (Chord Keybindings) ──────────┐
                                      │
Phase 2 (Exit Detection) ─────────────┤
         │                            │
         ▼                            │
Phase 3 (Clean Exit) ◄────────────────┘
         │
         ├────────────────────────────────┐
         ▼                                ▼
Phase 4 (Mouse Selection)          Phase 5 (Scrollback)
         │                                │
         └────────────┬───────────────────┘
                      │
         ┌────────────┼────────────┐
         ▼            ▼            ▼
    Phase 6      Phase 7      Phase 8
   (Environ)    (Signals)   (Alt Buffer)
         │            │            │
         └────────────┼────────────┘
                      ▼
         ┌────────────┴────────────┐
         ▼                         ▼
    Phase 9                   Phase 10
    (Links)                 (Hot-Reload)
         │                         │
         └────────────┬────────────┘
                      ▼
                Phase 11
              (Robustness)
```

---

## Priority Order (for time-constrained implementation)

**Must Have (P0)** - Core functionality and bug fixes:
- Phase 1: Chord-based keybindings (transparency)
- Phase 2: Shell exit detection
- Phase 3: Clean application exit
- Phase 4: Fix mouse selection
- Phase 5: Fix scrollback

**Should Have (P1)** - Important features:
- Phase 6: Environment setup
- Phase 7: Signal handling
- Phase 8: Alternate screen buffer
- Phase 10: Hot-reload configuration

**Nice to Have (P2)** - Polish:
- Phase 9: Clickable links
- Phase 11: Robust PTY handling

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Chord Keybindings | 15 | Medium | 2h |
| 2. Shell Exit Detection | 12 | Medium | 2h |
| 3. Clean Exit | 14 | Medium | 2h |
| 4. Mouse Selection | 13 | Medium | 2h |
| 5. Scrollback | 13 | Medium | 2h |
| 6. Environment | 10 | Low | 1h |
| 7. Signal Handling | 11 | Medium | 2h |
| 8. Alternate Buffer | 18 | High | 3h |
| 9. Clickable Links | 11 | Medium | 2h |
| 10. Hot-Reload Config | 17 | Medium | 2h |
| 11. Robustness | 12 | Medium | 2h |
| **Total** | **146** | | **~22h** |
