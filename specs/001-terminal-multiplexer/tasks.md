# Tasks: Modern Terminal Multiplexer (Tab-Based MVP)

**Input**: Design documents from `/specs/001-terminal-multiplexer/`
**Prerequisites**: spec.md ✅, plan.md ✅, data-model.md ✅

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

## Path Conventions

Based on plan.md structure:
- Entry point: `cmd/glide/`
- Internal packages: `internal/`
- Tests: `*_test.go` with `//go:build tests` tag

---

## Phase 1: Refactor & Cleanup

**Purpose**: Remove obsolete code, prepare for new architecture

- [X] T001 Remove `internal/contexts/` package (no more modes)
- [X] T002 Remove `internal/layout/` package (no more splits)
- [X] T003 [P] Remove `internal/views/pane.go` (will be replaced by tabs/terminal)
- [X] T004 [P] Simplify `internal/gui/gui.go` - remove mode/layout references
- [X] T005 Update `internal/keybindings/presets.go` - remove split/mode bindings

---

## Phase 2: Core Tab Management (US1) 🎯 MVP

**Purpose**: Implement tab creation, navigation, and lifecycle

### Tab Infrastructure

- [X] T010 [P] Create `internal/tabs/tab.go` - Tab struct with ID, Name, CWD, Process fields
- [X] T011 [P] Create `internal/tabs/manager.go` - TabManager with ordered slice of tabs
- [X] T012 Implement `TabManager.CreateTab()` - spawn new shell in tab
- [X] T013 Implement `TabManager.CloseTab(idx)` - close tab, cleanup PTY
- [X] T014 Implement `TabManager.NextTab()` / `PrevTab()` - navigate with wrap
- [X] T015 Implement `TabManager.MoveLeft()` / `MoveRight()` - reorder tabs
- [X] T016 Implement `TabManager.RenameTab(idx, name)` - set custom name
- [ ] T017 Write unit tests for TabManager in `internal/tabs/manager_test.go`

### Tab-GUI Integration

- [X] T018 Update `internal/gui/gui.go` - integrate TabManager instead of Layout
- [X] T019 Implement tab keybindings: `Ctrl+T`, `Ctrl+W`, `Shift+Left/Right`
- [X] T020 Wire up tab switching to display correct terminal content
- [ ] T021 Write integration test for tab lifecycle in `tests/integration/tabs_test.go`

---

## Phase 3: Terminal Emulator (US3) 🎯 MVP

**Purpose**: Proper VT100/ANSI terminal emulation with transparent feel

### Terminal Core

- [X] T030 [P] Create `internal/terminal/buffer.go` - ScreenBuffer and ScrollbackBuffer
- [X] T031 [P] Create `internal/terminal/cell.go` - Cell struct with rune and style
- [X] T032 Create `internal/terminal/terminal.go` - Terminal struct managing buffers
- [X] T033 Implement basic ANSI escape sequence parsing (cursor, colors, clear)
- [X] T034 Implement scrollback append when lines scroll off screen
- [X] T035 Implement `Terminal.Write([]byte)` - process PTY output
- [ ] T036 Write unit tests for terminal buffer in `internal/terminal/buffer_test.go`

### Terminal Rendering

- [X] T037 Create `internal/terminal/renderer.go` - render buffer to tcell screen
- [X] T038 Implement viewport scrolling (mouse wheel, keyboard)
- [X] T039 Implement scroll position indicator (optional visual)
- [X] T040 Wire terminal rendering into GUI draw loop

### PTY Integration Fix

- [X] T041 Fix PTY output refresh - ensure GUI redraws when PTY has new data
- [X] T042 Implement proper PTY resize on terminal/window resize

---

## Phase 4: Text Selection & Clipboard (US3) 🎯 MVP

**Purpose**: Native X11-style selection with automatic clipboard copy

### Selection Logic

- [X] T050 [P] Create `internal/terminal/selection.go` - Selection struct and Position
- [X] T051 Implement `OnMouseDown` - start character selection
- [X] T052 Implement `OnMouseDrag` - extend selection
- [X] T053 Implement `OnMouseUp` - finalize and copy to clipboard
- [X] T054 Implement `OnDoubleClick` - select word
- [X] T055 Implement `OnTripleClick` - select line
- [X] T056 Implement selection highlighting in renderer
- [ ] T057 Write unit tests for selection in `internal/terminal/selection_test.go`

### Clipboard Integration

- [X] T058 Update `internal/clipboard/clipboard_linux.go` - use PRIMARY selection (xclip -selection primary)
- [X] T059 Ensure clipboard works with selected text automatically
- [ ] T060 Write integration test for selection/clipboard in `tests/integration/selection_test.go`

---

## Phase 5: Status Bar (US2) 🎯 MVP

**Purpose**: Stylish status bar with tabs and session info

### Status Bar Core

- [X] T070 [P] Create `internal/statusbar/icons.go` - Nerd Font icon mappings with fallbacks
- [X] T071 [P] Create `internal/statusbar/colors.go` - StatusBarColors struct
- [X] T072 Create `internal/statusbar/statusbar.go` - StatusBar struct and rendering
- [X] T073 Implement tab rendering with icons, names, active highlighting
- [X] T074 Implement session section with icon and name
- [X] T075 Implement position configuration (top/bottom)
- [ ] T076 Write unit tests for status bar in `internal/statusbar/statusbar_test.go`

### Tab Display Logic

- [X] T077 Implement auto-generated tab name: icon + CWD (shortened)
- [X] T078 Implement process detection: show process name if different from shell
- [X] T079 Implement custom name display when user renamed tab

### GUI Integration

- [X] T080 Integrate StatusBar into GUI draw loop
- [X] T081 Handle terminal resize - recalculate status bar and terminal bounds
- [X] T082 Update tab display on tab change events

---

## Phase 6: Session Persistence (US4)

**Purpose**: Auto-save and restore tabs across restarts

### Session Core

- [ ] T090 [P] Create `internal/session/state.go` - Session and TabState structs
- [ ] T091 [P] Create `internal/session/serializer.go` - JSON marshal/unmarshal
- [ ] T092 Create `internal/session/session.go` - SessionManager
- [ ] T093 Implement `SaveSession()` - serialize current tabs to JSON file
- [ ] T094 Implement `LoadSession()` - deserialize and restore tabs
- [ ] T095 Implement auto-save on application exit
- [ ] T096 Implement auto-restore on application start
- [ ] T097 Write unit tests for session in `internal/session/session_test.go`

### Session Integration

- [ ] T098 Wire session save into GUI quit handler
- [ ] T099 Wire session restore into GUI initialization
- [ ] T100 Handle session file location (XDG config dir)
- [ ] T101 Write integration test for session persistence in `tests/integration/session_test.go`

---

## Phase 7: Configuration Updates

**Purpose**: Update config for new features

### Config Schema

- [ ] T110 [P] Update `internal/config/config.go` - add StatusBar, Session sections
- [ ] T111 [P] Update `internal/config/defaults.go` - new default values
- [ ] T112 Update `internal/config/validate.go` - validate new fields
- [ ] T113 Update keybindings config for tab shortcuts
- [ ] T114 Write tests for new config options in `internal/config/config_test.go`

### Keybindings Update

- [ ] T115 Update `internal/keybindings/presets.go` - new default preset for tabs
- [ ] T116 Remove obsolete mode-based bindings
- [ ] T117 Add tab management bindings (new tab, close, navigate, reorder, rename)

---

## Phase 8: Polish & Integration

**Purpose**: Final integration and cleanup

- [ ] T120 Update `cmd/glide/main.go` - wire all components together
- [ ] T121 Implement `--session` flag for named sessions
- [ ] T122 Implement inline tab rename UI (simple input mode)
- [ ] T123 Add graceful exit confirmation when closing last tab (if configured)
- [ ] T124 Performance testing - ensure smooth scrolling with 100k lines
- [ ] T125 Update README.md with new features and keybindings
- [ ] T126 Final integration test - full user workflow

---

## Dependency Graph

```
Phase 1 (Cleanup)
     │
     ▼
Phase 2 (Tabs) ◄────────────┐
     │                      │
     ▼                      │
Phase 3 (Terminal) ─────────┤
     │                      │
     ▼                      │
Phase 4 (Selection) ────────┤
     │                      │
     ▼                      │
Phase 5 (Status Bar) ◄──────┘
     │
     ▼
Phase 6 (Session)
     │
     ▼
Phase 7 (Config)
     │
     ▼
Phase 8 (Polish)
```

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Cleanup | 5 | Low | 2h |
| 2. Tabs | 12 | Medium | 6h |
| 3. Terminal | 13 | High | 10h |
| 4. Selection | 11 | Medium | 6h |
| 5. Status Bar | 13 | Medium | 6h |
| 6. Session | 12 | Medium | 5h |
| 7. Config | 8 | Low | 3h |
| 8. Polish | 7 | Medium | 4h |
| **Total** | **81** | | **~42h** |
