# Tasks: Terminal Beta - Full Shell Transparency

**Input**: Design documents from `/specs/003-terminal-beta/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Progress Summary

| Phase | Status | Notes |
|-------|--------|-------|
| 1. Keyboard Transparency | ✅ Done | Alt+key, Ctrl+Arrow, Home/End (from Alpha) |
| 2. Alternate Screen Buffer | ✅ Done | vim/less restoration |
| 3. Instant Paste | ✅ Done | win32yank support, bracketed paste |
| 4. Bug Fixes | ✅ Done | T578 move_tab_left (Ctrl+H→Backspace) |
| 5. Hot-Reload Config | ✅ Done | Ctrl+B,R |
| 6. Environment Setup | ⏸️ Pending | GLIDE_TAB, term_type config |
| 7. Integration Tests | ⏸️ Pending | vim, less, fzf tests |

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
- [ ] T121 Manual test: Alt+B moves back one word in zsh
- [ ] T122 Manual test: Alt+F moves forward one word in zsh
- [ ] T123 Manual test: Alt+Backspace deletes previous word
- [ ] T124 Manual test: Ctrl+Left moves back one word
- [ ] T125 Manual test: Ctrl+Right moves forward one word
- [ ] T126 Manual test: Home moves to beginning of line
- [ ] T127 Manual test: End moves to end of line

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
- [ ] T226 Manual test: vim opens and displays correctly
- [ ] T227 Manual test: :q in vim restores previous terminal content
- [ ] T228 Manual test: less opens and displays correctly
- [ ] T229 Manual test: q in less restores previous terminal content
- [ ] T230 Manual test: git log with pager works correctly
- [ ] T231 Manual test: htop displays and exits correctly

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
- [ ] T315 Manual test: Paste short text (<100 chars) feels instant
- [ ] T316 Manual test: Paste medium text (~1000 chars) feels instant
- [ ] T317 Manual test: Paste in vim works correctly (with bracketed paste)

---

## Phase 4: Bug Fixes 🔧

**Purpose**: Fix remaining Alpha issues

### Fix T578: move_tab_left (Ctrl+B,Ctrl+H)
- [X] T401 Add debug logging to trace Ctrl+H key event
- [X] T402 Investigate if Ctrl+H sends KeyBackspace vs KeyRune 'h'
- [X] T403 Update chord handler to recognize KeyBackspace in pending state as 'h'
- [X] T404 Alternative: bind KeyCtrlH directly in chord handler
- [ ] T405 Manual test: Ctrl+B,Ctrl+H moves tab left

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
- [X] T504 Add 'r' binding to chord handler: "reload_config"
- [X] T505 Implement "reload_config" action in gui.go executeAction()

### Apply Config Changes
- [X] T506 Create `applyConfig()` method in gui.go
- [X] T507 Re-apply keybindings from new config
- [X] T508 Re-apply terminal settings from new config
- [X] T509 Show "Config reloaded" in status bar on success
- [X] T510 Show "Config error: ..." in status bar on failure

### Manual Tests
- [ ] T511 Manual test: Ctrl+B,R shows "Config reloaded"
- [ ] T512 Manual test: Change prefix in config, reload, new prefix works
- [ ] T513 Manual test: Invalid config shows error, doesn't crash

---

## Phase 6: Complete Environment Setup 🔧

**Purpose**: Complete Phase 6 from Alpha

### GLIDE_TAB Environment
- [ ] T601 Add GLIDE_TAB=<tab-id> to PTY spawn environment
- [ ] T602 Manual test: echo $GLIDE_TAB shows tab ID

### Configurable TERM Type
- [ ] T603 Add `terminal.term_type` config option in config.go
- [ ] T604 Default to "xterm-256color"
- [ ] T605 Apply term_type in PTY spawn
- [ ] T606 Manual test: Change term_type in config, verify with echo $TERM

---

## Phase 7: Integration Tests 🧪

**Purpose**: Automated tests for vim, less, fzf

### Test Infrastructure
- [ ] T701 Create `tests/integration/` directory
- [ ] T702 Create `tests/integration/helpers_test.go` with GlideTestHarness
- [ ] T703 Implement SendCommand(), WaitForPattern(), CaptureScreen() helpers
- [ ] T704 Add test timeout handling

### vim Integration Test
- [ ] T705 Create `tests/integration/vim_test.go`
- [ ] T706 Test: vim opens correctly
- [ ] T707 Test: :q exits and restores screen (no vim content visible)
- [ ] T708 Test: :wq with temp file works

### less Integration Test
- [ ] T709 Create `tests/integration/less_test.go`
- [ ] T710 Test: less opens with piped content
- [ ] T711 Test: q exits and restores screen
- [ ] T712 Test: j/k scrolling works

### fzf Integration Test
- [ ] T713 Create `tests/integration/fzf_test.go`
- [ ] T714 Test: fzf displays options
- [ ] T715 Test: typing filters results
- [ ] T716 Test: Enter selects and exits

### CI Integration
- [ ] T717 Add integration tests to Makefile
- [ ] T718 Ensure tests skip gracefully if vim/less/fzf not installed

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
