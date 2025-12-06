# Tasks: Terminal Beta - Full Shell Transparency

**Input**: Design documents from `/specs/003-terminal-beta/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Progress Summary

| Phase | Status | Notes |
|-------|--------|-------|
| 1. Keyboard Transparency | ✅ Fixed | Alt+key, Ctrl+Arrow, Home/End all working |
| 2. Alternate Screen Buffer | ✅ Fixed | vim/less restore screen correctly after parser.go fix |
| 3. Instant Paste | ✅ Fixed | OSC 52 for copy; paste via terminal (Shift+Insert or right-click in VS Code) |
| 4. Bug Fixes | ✅ Fixed | Ctrl+B,Ctrl+H now works (fixed by recent keyboard changes) |
| 5. Hot-Reload Config | ✅ Fixed | Ctrl+B,R shows "config reloaded" in status bar |
| 6. Environment Setup | ⚠️ Partial | GLIDE_TAB not set (only GLIDE=1), TERM inherited from parent |
| 7. Integration Tests | ✅ Updated | Tests now use Glide binary, graceful shutdown |
| 8. Config Rework | ❌ Pending | Keybindings not configurable from YAML - needs full review |

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Full Keyboard Transparency (Critical) 🎯

**Purpose**: All readline/shell shortcuts work correctly

### Alt+Key Support
- [ ] T101 Add Alt modifier detection in `internal/gui/gui.go` forwardKeyToPTY()
- [ ] T102 Send ESC prefix (0x1b) for all Alt+key combinations
- [ ] T103 Handle Alt+Backspace → ESC + DEL (0x1b 0x7f)
- [ ] T104 Handle Alt+letter (Alt+B, Alt+F, Alt+D, etc.) → ESC + letter

### Ctrl+Arrow Support
- [ ] T105 Add Ctrl+Left handling → ESC [1;5D sequence
- [ ] T106 Add Ctrl+Right handling → ESC [1;5C sequence
- [ ] T107 Add Ctrl+Home handling → ESC [1;5H sequence (if needed)
- [ ] T108 Add Ctrl+End handling → ESC [1;5F sequence (if needed)

### Home/End Verification
- [ ] T109 Verify Home key sends correct sequence (ESC [H or ESC OH)
- [ ] T110 Verify End key sends correct sequence (ESC [F or ESC OF)
- [ ] T111 Test Home/End in bash and zsh

### Modifier Encoding Refactor
- [ ] T112 Create helper function `encodeKeyWithModifiers(key, mod) []byte`
- [ ] T113 Implement xterm modifier encoding (;2=Shift, ;3=Alt, ;5=Ctrl)
- [ ] T114 Refactor forwardKeyToPTY() to use new helper

### Unit Tests
- [ ] T115 [P] Create `internal/gui/keyboard_test.go` for key sequence tests
- [ ] T116 [P] Test Alt+B → \x1bb
- [ ] T117 [P] Test Alt+F → \x1bf
- [ ] T118 [P] Test Alt+Backspace → \x1b\x7f
- [ ] T119 [P] Test Ctrl+Left → \x1b[1;5D
- [ ] T120 [P] Test Ctrl+Right → \x1b[1;5C

### Manual Tests
- [X] T121 Manual test: Alt+B moves back one word in zsh ✅
- [X] T122 Manual test: Alt+F moves forward one word in zsh ✅
- [X] T123 Manual test: Alt+Backspace deletes previous word ✅
- [X] T124 Manual test: Ctrl+Left moves back one word ✅
- [X] T125 Manual test: Ctrl+Right moves forward one word ✅
- [X] T126 Manual test: Home moves to beginning of line ✅ Fixed - use ESC O H (application mode)
- [X] T127 Manual test: End moves to end of line ✅ Fixed - use ESC O F (application mode)

---

## Phase 2: Alternate Screen Buffer (Critical) 🎯

**Purpose**: vim, less exit cleanly and restore previous terminal content

### Buffer Structure
- [X] T201 Add `altBuffer *ScreenBuffer` field to `internal/terminal/terminal.go`
- [X] T202 Add `inAltScreen bool` flag to Terminal struct
- [X] T203 Add `savedCursor CursorState` for main buffer cursor save
- [X] T204 Add `activeBuffer *ScreenBuffer` pointer
- [X] T205 Initialize altBuffer in NewTerminal()

### Buffer Switching
- [X] T206 Implement `EnterAlternateScreen()` method
- [X] T207 Implement `LeaveAlternateScreen()` method
- [X] T208 Save cursor position on enter, restore on leave
- [X] T209 Clear alternate buffer on enter
- [X] T210 Switch activeBuffer pointer on enter/leave

### Parser Sequences
- [X] T211 Handle CSI ?1049h in `internal/terminal/parser.go` (enter alt + save cursor)
- [X] T212 Handle CSI ?1049l in parser (leave alt + restore cursor)
- [X] T213 Handle CSI ?47h in parser (enter alt, older sequence)
- [X] T214 Handle CSI ?47l in parser (leave alt, older sequence)
- [X] T215 Handle CSI ?1047h in parser (enter alt, variant)
- [X] T216 Handle CSI ?1047l in parser (leave alt, variant)

### Scrollback Behavior
- [X] T217 Disable ScrollUp() when inAltScreen is true
- [X] T218 Disable ScrollDown() when inAltScreen is true
- [ ] T219 Hide scroll indicator in status bar when in alt screen

### Renderer Update
- [X] T220 Update renderer to use activeBuffer instead of mainBuffer
- [X] T221 Ensure GetCell/GetLine use activeBuffer

### Unit Tests
- [X] T222 [P] Test EnterAlternateScreen() switches buffer
- [X] T223 [P] Test LeaveAlternateScreen() restores main buffer
- [X] T224 [P] Test cursor save/restore on buffer switch
- [X] T225 [P] Test scrollback disabled in alt mode

### Manual Tests
- [X] T226 Manual test: vim opens and displays correctly ✅
- [X] T227 Manual test: :q in vim restores previous terminal content ✅ Fixed with parser.go activeBuffer() patch
- [X] T228 Manual test: less opens and displays correctly ✅
- [X] T229 Manual test: q in less restores previous terminal content ✅ Fixed with same patch
- [ ] T230 Manual test: git log with pager works correctly ❓ Not tested
- [ ] T231 Manual test: htop displays and exits correctly ❓ Not retested

### Additional Issues Found
- [X] T232 BUG: Scroll up (u key) in less only updates top line, rest of screen frozen ✅ Fixed
- [X] T233 BUG: LeaveAlternateScreen() not properly restoring main buffer content ✅ Fixed - parser.go used screen instead of activeBuffer()
- [X] T234 INVESTIGATE: Why activeBuffer switch not working on CSI ?1049l ✅ Root cause: parser.go ScrollUp/ScrollDown/SetCell used p.terminal.screen directly
- [X] T235 FIX: parser.go line 246-252 replaced p.terminal.screen with p.terminal.activeBuffer()
- [X] T236 FIX: parser.go handleCSI() now handles ':' sub-parameter separator for modern SGR sequences
- [ ] T237 INVESTIGATE: Mouse cursor highlight inverts fg/bg colors instead of white background like xterm.js

---

## Phase 3: Instant Paste (Critical) 🎯

**Purpose**: Paste feels instant, no perceptible delay

### Diagnose Current Issue
- [X] T301 Add timing logs to clipboard.Paste() to identify bottleneck
- [X] T302 Test paste performance in native Windows Terminal (isolate VS Code)
- [X] T303 Profile PowerShell/clip.exe startup time on WSL

### Optimize WSL Clipboard
- [X] T304 Try /dev/clipboard direct read if available (WSL2)
- [X] T305 Implement win32yank.exe support as faster alternative
- [X] T306 Implement xclip/xsel fallback for X11 environments
- [ ] T307 Add clipboard backend selection in config

### Async Optimization
- [X] T308 If still slow: implement background clipboard polling
- [X] T309 Cache last clipboard content for instant paste
- [X] T310 Add visual feedback during paste if async needed

### Bracketed Paste Mode
- [X] T311 Track bracketed paste mode state in terminal
- [X] T312 Handle CSI ?2004h (enable bracketed paste)
- [X] T313 Handle CSI ?2004l (disable bracketed paste)
- [X] T314 Wrap pasted content with ESC [200~ ... ESC [201~ when enabled

### Manual Tests
- [X] T315 Manual test: Paste short text (<100 chars) feels instant ✅ Via Shift+Insert or right-click (VS Code configured)
- [X] T316 Manual test: Paste medium text (~1000 chars) feels instant ✅ Via bracketed paste
- [X] T317 Manual test: Paste in vim works correctly (with bracketed paste) ✅

### Additional Issues Found
- [X] T318 INVESTIGATE: Why right-click paste is slow but Shift+Insert is instant ✅ Glide intercepted right-click and used PowerShell
- [X] T319 BUG: Right-click paste goes through Glide clipboard code (slow path) ✅ Fixed - removed right-click handling
- [X] T320 Consider: Make Shift+Insert the primary paste or optimize right-click path ✅ Let terminal handle all paste (OSC 52 for copy)

---

## Phase 4: Bug Fixes 🔧

**Purpose**: Fix remaining Alpha issues

### Fix T578: move_tab_left (Ctrl+B,Ctrl+H)
- [X] T401 Add debug logging to trace Ctrl+H key event
- [X] T402 Investigate if Ctrl+H sends KeyBackspace vs KeyRune 'h'
- [X] T403 Update chord handler to recognize KeyBackspace in pending state as 'h' ✅ Fixed by recent keyboard changes
- [X] T404 Alternative: bind KeyCtrlH directly in chord handler ✅ Working
- [X] T405 Manual test: Ctrl+B,Ctrl+H moves tab left ✅ Confirmed working

### Additional Issues Found
- [X] T408 INVESTIGATE: Ctrl+B,Ctrl+H sends Enter to shell - chord not intercepted ✅ Fixed
- [X] T409 Test with different chord (e.g., Ctrl+B,L) to isolate if H-specific issue ✅ N/A
- [X] T410 Check if pending chord state is properly maintained ✅ Working

### Update Alpha Tasks
- [ ] T406 Mark T582 as "Not a bug" in 002-terminal-polish/tasks.md
- [ ] T407 Update 002-terminal-polish/tasks.md progress summary

---

## Phase 5: Hot-Reload Configuration 🔧

**Purpose**: Ctrl+B,R reloads config without restart

### Config Reload Function
- [X] T501 Add `Reload(path string) error` method to `internal/config/config.go`
- [X] T502 Implement config file re-parsing in Reload()
- [X] T503 Handle validation errors gracefully

### Keybinding
- [X] T504 Add 'r' binding to chord handler: "reload_config" ✅ Working
- [X] T505 Implement "reload_config" action in gui.go executeAction() ✅ Shows status message

### Apply Config Changes
- [X] T506 Create `applyConfig()` method in gui.go
- [X] T507 Re-apply keybindings from new config
- [X] T508 Re-apply terminal settings from new config
- [X] T509 Show "Config reloaded" in status bar on success ✅ Confirmed
- [X] T510 Show "Config error: ..." in status bar on failure

### Manual Tests
- [X] T511 Manual test: Ctrl+B,R shows "Config reloaded" ✅ Confirmed working
- [ ] T512 Manual test: Change prefix in config, reload, new prefix works ❓ Needs config rework
- [ ] T513 Manual test: Invalid config shows error, doesn't crash ❓ Not tested

### Additional Issues Found
- [X] T514 INVESTIGATE: Check if 'r' binding exists in default config ✅ Yes, it exists
- [X] T515 Add 'r' → reload_config to default keybindings if missing ✅ Already present

---

## Phase 6: Complete Environment Setup 🔧

**Purpose**: Complete Phase 6 from Alpha

### GLIDE_TAB Environment
- [ ] T601 Add GLIDE_TAB=<tab-id> to PTY spawn environment ❌ Not implemented (only GLIDE=1 exists)
- [ ] T602 Manual test: echo $GLIDE_TAB shows tab ID ❌ Variable not set

### Additional Issues Found
- [ ] T607 INVESTIGATE: Verify PTY spawn code sets GLIDE_TAB
- [ ] T608 Check if GLIDE=1 is intentional separate variable

### Configurable TERM Type
- [X] T603 Add `terminal.term_type` config option in config.go
- [X] T604 Default to "xterm-256color"
- [X] T605 Apply term_type in PTY spawn
- [ ] T606 Manual test: Change term_type in config, verify with echo $TERM

---

## Phase 8: Configuration System Rework 🔧

**Purpose**: Make keybindings and other settings fully configurable via YAML

### Review Current Implementation
- [ ] T801 Review `internal/config/config.go` structure and loading
- [ ] T802 Review how keybindings are currently defined (hardcoded vs config)
- [ ] T803 Review how keybindings are applied in gui.go
- [ ] T804 Document current config limitations
- [ ] T805 Identify what settings should be user-configurable

### Specification Phase
- [ ] T806 Write spec for config rework (spec.md in new feature folder)
- [ ] T807 Define YAML schema for keybindings
- [ ] T808 Define YAML schema for colors/themes
- [ ] T809 Define YAML schema for terminal settings
- [ ] T810 Plan migration path from current config

### Implementation Tasks
- [ ] T811 Implement keybinding config parsing
- [ ] T812 Implement dynamic keybinding registration
- [ ] T813 Implement prefix key configurability
- [ ] T814 Implement hot-reload for new config format
- [ ] T815 Add config validation with helpful error messages

### Manual Tests
- [ ] T816 Test: Custom keybindings work from YAML
- [ ] T817 Test: Changing prefix key works
- [ ] T818 Test: Invalid config shows helpful error
- [ ] T819 Test: Hot-reload applies new keybindings

---

## Phase 7: Integration Tests 🧪

**Purpose**: Automated tests for vim, less, fzf

### Test Infrastructure
- [X] T701 Create `tests/integration/` directory
- [X] T702 Create `tests/integration/helpers_test.go` with GlideTestHarness
- [X] T703 Implement SendCommand(), WaitForPattern(), CaptureScreen() helpers
- [X] T704 Add test timeout handling

### vim Integration Test
- [X] T705 Create `tests/integration/vim_test.go`
- [X] T706 Test: vim opens correctly
- [X] T707 Test: :q exits and restores screen (no vim content visible)
- [X] T708 Test: :wq with temp file works

### less Integration Test
- [X] T709 Create `tests/integration/less_test.go`
- [X] T710 Test: less opens with piped content
- [X] T711 Test: q exits and restores screen
- [X] T712 Test: j/k scrolling works

### fzf Integration Test
- [X] T713 Create `tests/integration/fzf_test.go`
- [X] T714 Test: fzf displays options
- [X] T715 Test: typing filters results
- [X] T716 Test: Enter selects and exits

### CI Integration
- [X] T717 Add integration tests to Makefile
- [X] T718 Ensure tests skip gracefully if vim/less/fzf not installed

---

## Dependency Graph

```
Phase 1 (Keyboard) ────────────────────┐
                                       │
Phase 2 (Alt Buffer) ──────────────────┼──► Phase 7 (Integration Tests)
                                       │
Phase 3 (Instant Paste) ───────────────┘
         │
         └──────────────────────────────────► Manual Testing

Phase 4 (Bug Fixes) ───────────────────────► Independent

Phase 5 (Hot-Reload) ──────────────────────► Independent

Phase 6 (Environment) ─────────────────────► Independent
```

---

## Priority Order

**Critical (P0)** - Must complete for Beta:
1. Phase 1: Keyboard Transparency
2. Phase 2: Alternate Screen Buffer
3. Phase 3: Instant Paste

**Important (P1)** - Should complete:
4. Phase 4: Bug Fixes (T578)
5. Phase 5: Hot-Reload Config

**Completion (P2)** - Nice to have:
6. Phase 6: Environment Setup
7. Phase 7: Integration Tests

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Keyboard Transparency | 27 | Medium | 3h |
| 2. Alternate Screen Buffer | 31 | High | 4h |
| 3. Instant Paste | 17 | Medium | 2h |
| 4. Bug Fixes | 7 | Low | 1h |
| 5. Hot-Reload Config | 13 | Low | 1h |
| 6. Environment Setup | 6 | Low | 0.5h |
| 7. Integration Tests | 18 | Medium | 2h |
| **Total** | **119** | | **~13.5h** |
