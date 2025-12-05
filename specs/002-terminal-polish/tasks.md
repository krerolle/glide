# Tasks: Terminal Polish - From POC to Alpha

**Input**: Design documents from `/specs/002-terminal-polish/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Progress Summary (Updated: 2025-12-06)

| Phase | Status | Notes |
|-------|--------|-------|
| 1. Chord Keybindings | ✅ Complete | Ctrl+B prefix, VS Code compatible |
| 2. Shell Exit Detection | ✅ Complete | Tabs auto-close on shell exit |
| 3. Clean Exit | ✅ Complete | No screen artifacts |
| 4. Mouse Selection | ✅ Complete | Works correctly |
| 5. Scrollback | ✅ Complete | Shift+PageUp captured by VS Code, use Ctrl+B,U/D |
| 5.5. Bug Fixes | ✅ Superseded | Replaced by Phase 5.6 |
| 5.6. Iterative Fixes | ✅ Complete | All critical bugs fixed |
| 6. Environment | 🔶 Partial | Basic env vars set, config options pending |
| 7-11 | ⏸️ Deferred | Moved to 003-terminal-beta |

### Known Issues (Deferred to Beta - 003)
- **T578**: Ctrl+B,Ctrl+H (move_tab_left) doesn't work → Beta Phase 4
- **T588-589**: Paste has 1s+ delay in VS Code terminal → Beta Phase 3

### Resolved/Closed Issues
- **T582**: ~~Single-click on empty space shows block artifact~~ → **Not a bug** (user confirmed)

### Current Keybindings
| Chord | Action |
|-------|--------|
| `Ctrl+B, Ctrl+T` | New tab |
| `Ctrl+B, Ctrl+X` | Close tab |
| `Ctrl+B, Ctrl+Q` | Quit |
| `Ctrl+B, Ctrl+H` | Move tab left (buggy) |
| `Ctrl+B, Ctrl+L` | Move tab right |
| `Ctrl+B, Ctrl+U` | Page up (scroll) |
| `Ctrl+B, Ctrl+D` | Page down (scroll) |
| `Shift+Left/Right` | Switch tabs |

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Chord-based Keybindings (Critical) 🎯

**Purpose**: All Glide commands use Ctrl+G prefix, shell shortcuts pass through unchanged

### Chord State Machine
- [x] T101 Create `internal/keybindings/chord.go` with ChordState enum (Normal, Pending)
- [x] T102 Implement ChordHandler struct with state, timer, bindings map
- [x] T103 Implement `HandleKey()` method with state machine logic
- [x] T104 Add prefix timeout (500ms) with timer management
- [x] T105 Add configurable prefix key (default Ctrl+G)

### GUI Integration
- [x] T106 Integrate ChordHandler into `internal/gui/gui.go` event loop
- [x] T107 Forward non-Glide keys to PTY immediately
- [x] T108 Show prefix indicator in status bar when in Pending state
- [x] T109 Bind Ctrl+G,T to new tab, Ctrl+G,K to close tab, Ctrl+G,Q to quit
- [x] T110 Handle Shift+Left/Right directly (no prefix) for tab navigation

### Configuration
- [x] T111 Add `keybindings.prefix` config option in `internal/config/config.go`
- [x] T112 Load prefix key from config, default to Ctrl+G

### Testing
- [x] T113 Manual test: Ctrl+C passes through to shell → ✅
- [x] T114 Manual test: Ctrl+B,Ctrl+T creates new tab → ✅ (changed from Ctrl+G)
- [x] T115 Manual test: Ctrl+B timeout forwards Ctrl+B to shell → ✅

---

## Phase 2: Shell Exit Detection (Critical) 🎯

**Purpose**: Tabs close automatically when shell exits

### PTY Enhancements
- [x] T201 Add `exited chan struct{}` field to `internal/pty/pty.go` PTY struct
- [x] T202 Add `Wait()` method to PTY that blocks until process exits (WaitForExit channel)
- [x] T203 Add `ExitCode() int` method to PTY to get process exit status
- [x] T204 Close `exited` channel when process exits

### Tab Exit Callback
- [x] T205 [P] Add `OnExit func()` callback to `internal/tabs/tab.go`

### GUI Integration
- [x] T206 Modify read goroutine in `internal/gui/gui.go` to detect EOF
- [x] T207 On EOF, call tab close handler instead of just returning
- [x] T208 Implement tab exit via CloseByID in tabs/manager.go
- [x] T209 If closing last tab, call `Quit()` cleanly

### Testing
- [x] T210 Manual test: `exit` command closes tab → ✅
- [x] T211 Manual test: `Ctrl+D` closes tab → ✅
- [x] T212 Manual test: Last tab exit quits Glide → ✅

---

## Phase 3: Clean Application Exit (Critical) 🎯

**Purpose**: No screen artifacts when quitting

### Graceful Process Shutdown
- [x] T301 Implement `GracefulClose()` in `internal/pty/pty.go`
- [x] T302 Shutdown sequence: SIGHUP → 200ms wait → SIGTERM → 300ms wait → SIGKILL
- [x] T303 Use `cmd.Process.Signal()` instead of `Kill()`
- [x] T304 Ensure `Wait()` is called to reap zombie processes (waitForExit goroutine)

### Screen Cleanup
- [x] T305 Add `cleanup()` method to `internal/gui/gui.go` (in Close())
- [x] T306 Call `screen.Fini()` in cleanup
- [x] T307 Print reset sequence after Fini: `\033c\033[H\033[2J`
- [x] T308 Wrap main Run() with defer for panic recovery cleanup

### Exit Path Verification
- [x] T309 Ensure cleanup called from `Close()` method
- [x] T310 Ensure cleanup called from signal handlers → Handled via defer in Run()
- [x] T311 [P] Add `sync.Once` to prevent double cleanup (closeOnce field)

### Testing
- [x] T312 Manual test: `Ctrl+B,Ctrl+X` on last tab leaves clean screen → ✅ (changed from Ctrl+G,K)
- [x] T313 Manual test: Kill glide process leaves clean screen → ✅
- [x] T314 Manual test: No zombie processes after exit → ✅

---

## Phase 4: Fix Mouse Selection (Critical) 🎯

**Purpose**: Mouse selection works correctly, no visual artifacts

### Debug and Fix Selection Logic
- [x] T401 Investigate selection coordinate calculation in `internal/selection/selection.go`
- [x] T402 Fix start/end bounds calculation
- [x] T403 Ensure selection coordinates are within buffer bounds
- [x] T404 Fix visual highlighting of selected region (renderer.go fix)

### Mouse Event Handling
- [x] T405 Fix mouse button down/up/drag events in `internal/gui/gui.go`
- [ ] T406 Remove white cursor block artifact on click
- [x] T407 Ensure selection clears on new click

### Clipboard Integration
- [x] T408 Fix PRIMARY clipboard copy on selection
- [x] T409 Verify middle-click paste works

### Testing
- [x] T410 Manual test: Drag to select text → ✅
- [x] T411 Manual test: Selected text is highlighted → ✅
- [x] T412 Manual test: Middle-click pastes selection → ✅
- [ ] T413 Manual test: No white block on click → Deferred (see T582)

---

## Phase 5: Fix Scrollback (Critical) 🎯

**Purpose**: Scrollback navigation works with keyboard and mouse

### Keyboard Scroll
- [x] T501 Fix Shift+PageUp handling in `internal/gui/gui.go`
- [x] T502 Fix Shift+PageDown handling
- [x] T503 Implement scroll position tracking in `internal/terminal/terminal.go` (GetLine/GetCell rewrite)
- [x] T504 Reset scroll position on new output → Done in T585

### Mouse Scroll
- [x] T505 Fix mouse wheel up event
- [x] T506 Fix mouse wheel down event
- [x] T507 Ensure scroll bounds are respected

### Visual Feedback
- [x] T508 Add scroll position indicator to status bar or scrollback area → Done in T586
- [x] T509 Show "[N lines above]" or similar when scrolled → Shows [X/Y] format

### Testing
- [x] T510 Manual test: Shift+PageUp scrolls up → ⚠️ Captured by VS Code, use Ctrl+B,Ctrl+U instead
- [x] T511 Manual test: Shift+PageDown scrolls down → ⚠️ Captured by VS Code, use Ctrl+B,Ctrl+D instead
- [x] T512 Manual test: Mouse wheel scrolls → ✅
- [x] T513 Manual test: New output resets scroll → ✅

---

## Phase 5.5: Bug Fixes from Testing 🔧 (SUPERSEDED by Phase 5.6)

**Purpose**: Fix critical issues found during testing phases 1-5
**Status**: Most items addressed in Phase 5.6 with refined approach

### Chord Keybinding Fixes
- [x] T551 Change default prefix from Ctrl+G to Ctrl+B → Done in T572
- [x] T552 Fix `isPrefix()` to correctly detect Ctrl+Letter keys → Done in T572-574
- [x] T553 Document: Ctrl stays pressed for entire chord (VS Code style, not tmux) → Implemented
- [x] T554 Add debug logging option for chord state transitions → Done in T575 (GLIDE_DEBUG=1)

### Mouse Selection Rewrite
- [x] T555 Fix OnMouseDown to properly clear previous selection → Works
- [x] T556 Fix drag detection - use ButtonMask instead of time-based heuristic → Works
- [x] T557 Fix double-click word selection → Works
- [x] T558 Fix triple-click line selection → Fixed in T579
- [ ] T559 Remove spurious block/selection artifacts → Deferred (T582)

### Clipboard Fixes (WSL/Windows)
- [x] T560 Detect WSL environment and use clip.exe/powershell for clipboard → Implemented
- [x] T561 Implement right-click paste → Works (VS Code handles via bracketed paste)
- [x] T562 Test and fix clipboard copy on selection release → Works
- [x] T563 Add fallback clipboard methods if xclip not available → WSL uses clip.exe

### Scroll Improvements
- [x] T564 Add alternative scroll keys → Done in T587 (Ctrl+B,Ctrl+U/D)
- [x] T565 Add line count indicator in status bar → Implemented with padding (T586)
- [x] T566 Remove scrollbar, show only line indicator → Done

### Testing
- [x] T567 Manual test: Ctrl+B prefix works in VS Code terminal → ✅
- [x] T568 Manual test: Drag selection works correctly → ✅
- [x] T569 Manual test: Right-click pastes clipboard content → ✅ (via VS Code)
- [x] T570 Manual test: Double-click selects word → ✅
- [x] T571 Manual test: Triple-click selects line → ✅

---

## Phase 5.6: Iterative Bug Fixes (Round 2) 🔧

**Purpose**: Address remaining issues found during Phase 5.5 testing

### Chord Keybinding Fixes (Round 2)

**Root Cause**: `DefaultChordConfig()` returns hardcoded `'g'`, but gui.go never parses `cfg.Keybindings.Chord.Prefix` to use `'b'`

- [x] T572 Fix `DefaultChordConfig()` to return `'b'` instead of `'g'`
- [x] T573 Parse `cfg.Keybindings.Chord.Prefix` string in gui.go and update ChordConfig accordingly
- [x] T574 Add helper function `ParsePrefixString(s string) (tcell.Key, rune, tcell.ModMask)` to convert "ctrl+b" format
- [x] T575 Add debug mode: log all key events to /tmp/glide-debug.log when `GLIDE_DEBUG=1` env var is set
- [x] T576 Change close_tab from Ctrl+K to Ctrl+X (VS Code conflict)
- [x] T577 Manual test: Verify chord keybindings work (Ctrl+B,Ctrl+T for new tab, etc.)
- [ ] T578 **DEFERRED**: Fix Ctrl+B,Ctrl+H (move_tab_left) not working - Ctrl+B,Ctrl+L works fine

### Mouse Selection Fixes (Round 2)

**Issues found during testing:**
- Single click: ✅ works (clears selection, no visual artifact)
- Drag selection: ✅ works (may need optimization later)
- Double-click word: ✅ works
- Triple-click: ⚠️ slow (shows word selection first, then line after delay)
- Empty space click: ⚠️ shows single block artifact

- [x] T579 Fix triple-click delay: line selection should be instant, not show word selection first → delayed refresh on double-click
- [x] T580 Double-click on empty space: select contiguous whitespace until non-space char on left/right
- [x] T581 Triple-click on empty space: select full line (same as triple-click on text) → already works
- [ ] T582 Single-click on empty space: should not show any block/artifact → needs investigation (cursor vs selection?)

### Clipboard Fixes (Round 2)

**Issues found during testing:**
- Auto-copy on selection: ✅ works (Windows clipboard via clip.exe)
- Paste in other apps: ✅ works
- Right-click paste: ⚠️ freezes 1+ second, pastes 4x the text

- [x] T583 Fix right-click paste freeze (1+ second delay) → run in goroutine
- [x] T584 Fix right-click paste duplicating text 4x instead of 1x → track rightPressed state

### Scroll Fixes (Round 2)

**Issues found during testing:**
- Mouse wheel: ✅ works
- Shift+PageUp/Down: ❌ captured by VS Code
- Scroll indicator [X/Y]: ✅ works
- Auto-scroll on input: ⚠️ only scrolls down 1 line, doesn't return to bottom

- [x] T585 Fix auto-scroll on input: should scroll to bottom when typing, not just 1 line down → reset scrollOffset in Write()
- [x] T586 Pad scroll indicator with spaces for fixed width: `[  5/100]` instead of `[5/100]`
- [x] T587 Add alternative scroll keybindings (Ctrl+B,Ctrl+U / Ctrl+B,Ctrl+D for page up/down)

### Paste Delay Investigation (Round 3)

**Issue**: Paste works correctly (1x) but has 1+ second delay in VS Code terminal
**Root Cause**: VS Code/xterm.js bracketed paste handling has inherent latency

- [ ] T588 Investigate paste delay in VS Code terminal - may be xterm.js/bracketed paste overhead
- [ ] T589 Test paste performance in native terminal (Windows Terminal, Alacritty) to isolate VS Code vs glide issue

### Test Fixes (Round 3)

**Issue**: Unit tests had compilation errors due to outdated assertions

- [x] T590 Fix config_test.go: remove assertions for non-existent fields (ScrollOffMargin, ScrollHeight, ConfirmOnExit, FocusedBorder)
- [x] T591 Fix registry_test.go: use only ModeGlobal (ModeNormal, ModeCopy, ModeResize removed from implementation)
- [x] T592 Remove obsolete pane_test.go (layout package no longer exists in tab-based architecture)

---

## Phase 6: Environment Setup (Important)

**Purpose**: Programs detect terminal capabilities

### PTY Environment
- [x] T601 Set `TERM=xterm-256color` in PTY spawn
- [x] T602 Set `COLORTERM=truecolor` for true color support
- [x] T603 Set `GLIDE=1` to indicate running inside Glide
- [ ] T604 Set `GLIDE_TAB=<tab-id>` for tab identification
- [x] T605 Ensure `SHELL` env var is preserved (via os.Environ())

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
