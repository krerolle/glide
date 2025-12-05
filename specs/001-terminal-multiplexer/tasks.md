# Tasks: Modern Terminal Multiplexer

**Input**: Design documents from `/specs/001-terminal-multiplexer/`
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅, quickstart.md ✅

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

Based on plan.md structure:
- Entry point: `cmd/glide/`
- Internal packages: `internal/`
- Integration tests: `tests/integration/`
- Benchmarks: `tests/benchmark/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and Go module setup

- [X] T001 Initialize Go module with `go mod init github.com/glide-term/glide`
- [X] T002 [P] Create directory structure per plan.md (cmd/, internal/, tests/, docs/)
- [X] T003 [P] Add .gitignore for Go projects (binaries, vendor/, .idea/, etc.)
- [X] T004 [P] Create Makefile with build, test, lint, and run targets
- [X] T005 Add go.mod dependencies: gocui, tcell/v2, creack/pty, yaml.v3, cobra, testify

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T006 [P] Implement configuration struct and defaults in internal/config/config.go
- [X] T007 [P] Implement configuration loading from YAML in internal/config/config.go
- [X] T008 [P] Implement configuration validation in internal/config/validate.go
- [X] T009 Implement default configuration values in internal/config/defaults.go
- [X] T010 [P] Write unit tests for config package in internal/config/config_test.go
- [X] T011 [P] Implement PTY spawner interface in internal/pty/pty.go
- [X] T012 [P] Implement shell process management in internal/pty/shell.go
- [X] T013 Write unit tests for PTY package in internal/pty/pty_test.go
- [X] T014 [P] Implement scrollback ring buffer in internal/scrollback/buffer.go
- [X] T015 [P] Implement viewport management in internal/scrollback/renderer.go
- [X] T016 Write unit tests for scrollback buffer in internal/scrollback/buffer_test.go
- [X] T017 [P] Implement keybinding registry in internal/keybindings/registry.go
- [X] T018 [P] Implement key parser (string to Key) in internal/keybindings/registry.go
- [X] T019 [P] Implement default keybinding preset in internal/keybindings/presets.go
- [X] T020 Write unit tests for keybindings in internal/keybindings/registry_test.go
- [X] T021 Create main entry point with Cobra CLI commands in cmd/glide/main.go

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Basic Terminal Pane Management (Priority: P1) 🎯 MVP

**Goal**: Split terminal into multiple panes, navigate between them, run commands in each

**Independent Test**: Launch app, create splits, run commands in each pane, verify outputs visible

### Implementation for User Story 1

- [ ] T022 [P] [US1] Implement binary tree layout node in internal/layout/tree.go
- [ ] T023 [P] [US1] Implement layout bounds calculation in internal/layout/tree.go
- [ ] T024 [US1] Implement horizontal split operation in internal/layout/split.go
- [ ] T025 [US1] Implement vertical split operation in internal/layout/split.go
- [ ] T026 [US1] Implement pane close with layout reorganization in internal/layout/split.go
- [ ] T026b [US1] Implement pane resize via keyboard shortcuts in internal/layout/split.go (FR-003)
- [ ] T027 [US1] Write unit tests for layout tree in internal/layout/tree_test.go
- [ ] T028 [P] [US1] Implement pane view with PTY integration in internal/views/pane.go
- [ ] T029 [US1] Implement pane input handling (keyboard to PTY) in internal/views/pane.go
- [ ] T030 [US1] Implement pane output rendering (PTY to screen) in internal/views/pane.go
- [ ] T031 [US1] Write unit tests for pane view in internal/views/pane_test.go
- [ ] T032 [P] [US1] Implement context manager for mode handling in internal/contexts/manager.go
- [ ] T033 [US1] Implement normal mode context in internal/contexts/normal.go
- [ ] T034 [US1] Write unit tests for context manager in internal/contexts/manager_test.go
- [ ] T035 [P] [US1] Implement main GUI struct with gocui in internal/gui/gui.go
- [ ] T036 [US1] Implement GUI event loop in internal/gui/gui.go
- [ ] T037 [US1] Implement layout calculation on resize in internal/gui/layout.go
- [ ] T038 [US1] Implement pane navigation actions (left/right/up/down) in internal/keybindings/actions.go
- [ ] T039 [US1] Implement split actions in internal/keybindings/actions.go
- [ ] T040 [US1] Implement close pane action in internal/keybindings/actions.go
- [ ] T040b [US1] Implement resize pane actions (grow/shrink H/V) in internal/keybindings/actions.go (FR-003)
- [ ] T041 [US1] Wire up GUI initialization in cmd/glide/main.go
- [ ] T042 [US1] Write integration test for multi-pane in tests/integration/pane_test.go

**Checkpoint**: User Story 1 complete - basic multiplexer functional

---

## Phase 4: User Story 2 - Scrollback and History Navigation (Priority: P2)

**Goal**: Scroll through terminal output history using mouse and keyboard

**Independent Test**: Run commands with long output, scroll up/down, verify smooth navigation

### Implementation for User Story 2

- [ ] T043 [P] [US2] Add scrollback buffer to pane in internal/views/pane.go
- [ ] T044 [US2] Implement mouse wheel scroll handling in internal/views/pane.go
- [ ] T045 [US2] Implement keyboard scroll (Page Up/Down) in internal/views/pane.go
- [ ] T046 [US2] Implement half-page scroll (Ctrl+U/D) in internal/views/pane.go
- [ ] T047 [US2] Implement jump-to-bottom action in internal/keybindings/actions.go
- [ ] T048 [US2] Implement scroll-off margin behavior in internal/scrollback/renderer.go
- [ ] T049 [US2] Implement "new content" indicator when scrolled up in internal/views/pane.go
- [ ] T050 [US2] Add scroll keybindings to default preset in internal/keybindings/presets.go
- [ ] T051 [US2] Write integration test for scrollback in tests/integration/scroll_test.go
- [ ] T052 [US2] Write benchmark for scroll performance in tests/benchmark/scroll_bench_test.go

**Checkpoint**: User Story 2 complete - scrollback navigation working

---

## Phase 5: User Story 3 - Copy and Paste Operations (Priority: P3)

**Goal**: Select text, copy to clipboard, paste from clipboard

**Independent Test**: Select text with mouse, copy, paste into another app

### Implementation for User Story 3

- [ ] T053 [P] [US3] Implement clipboard interface in internal/clipboard/clipboard.go
- [ ] T054 [P] [US3] Implement Linux clipboard (xclip/xsel) in internal/clipboard/clipboard_linux.go
- [ ] T055 [P] [US3] Implement macOS clipboard (pbcopy) in internal/clipboard/clipboard_darwin.go
- [ ] T056 [US3] Implement OSC 52 fallback in internal/clipboard/clipboard.go
- [ ] T057 [US3] Write unit tests for clipboard in internal/clipboard/clipboard_test.go
- [ ] T058 [P] [US3] Implement selection state in internal/scrollback/buffer.go
- [ ] T059 [US3] Implement line-based selection in internal/scrollback/buffer.go
- [ ] T060 [US3] Implement rectangular selection in internal/scrollback/buffer.go
- [ ] T061 [US3] Implement selection rendering (highlight) in internal/scrollback/renderer.go
- [ ] T062 [US3] Implement copy mode context in internal/contexts/copy.go
- [ ] T063 [US3] Implement mouse drag selection in internal/views/pane.go
- [ ] T064 [US3] Implement keyboard selection (visual mode) in internal/contexts/copy.go
- [ ] T065 [US3] Implement copy action in internal/keybindings/actions.go
- [ ] T066 [US3] Implement paste action in internal/keybindings/actions.go
- [ ] T067 [US3] Add copy/paste keybindings to preset in internal/keybindings/presets.go
- [ ] T068 [US3] Write integration test for clipboard in tests/integration/clipboard_test.go

**Checkpoint**: User Story 3 complete - copy/paste working

---

## Phase 6: User Story 4 - Session Persistence and Restoration (Priority: P4)

**Goal**: Save and restore terminal layouts across application restarts

**Independent Test**: Create layout, save, exit, restore, verify layout matches

### Implementation for User Story 4

- [ ] T069 [P] [US4] Implement session struct in internal/session/session.go
- [ ] T070 [P] [US4] Implement layout snapshot serialization in internal/session/serializer.go
- [ ] T071 [US4] Implement session save to JSON file in internal/session/session.go
- [ ] T072 [US4] Implement session load from JSON file in internal/session/session.go
- [ ] T073 [US4] Implement layout restoration from snapshot in internal/layout/tree.go
- [ ] T074 [US4] Implement session list command in internal/session/session.go
- [ ] T075 [US4] Write unit tests for session in internal/session/session_test.go
- [ ] T076 [US4] Implement save session action in internal/keybindings/actions.go
- [ ] T077 [US4] Implement auto-save on exit in internal/gui/gui.go
- [ ] T078 [US4] Add --restore and --session CLI flags in cmd/glide/main.go
- [ ] T079 [US4] Add session keybindings to preset in internal/keybindings/presets.go

**Checkpoint**: User Story 4 complete - sessions persist

---

## Phase 7: User Story 5 - Customizable Keybindings and Configuration (Priority: P5)

**Goal**: Customize keybindings and visual appearance via YAML config

**Independent Test**: Edit config file, reload, verify changes take effect

### Implementation for User Story 5

- [ ] T080 [P] [US5] Implement tmux keybinding preset in internal/keybindings/presets.go
- [ ] T081 [US5] Implement preset switching logic in internal/keybindings/registry.go
- [ ] T082 [US5] Implement config file watcher in internal/config/config.go
- [ ] T083 [US5] Implement runtime config reload action in internal/keybindings/actions.go
- [ ] T084 [US5] Implement config error reporting with actionable messages in internal/config/validate.go
- [ ] T085 [P] [US5] Implement help overlay view in internal/views/help.go
- [ ] T086 [US5] Implement help overlay toggle action in internal/keybindings/actions.go
- [ ] T087 [US5] Populate help overlay with current keybindings in internal/views/help.go
- [ ] T088 [US5] Add color scheme support to config in internal/config/config.go
- [ ] T089 [US5] Apply color scheme to views in internal/views/pane.go

**Checkpoint**: User Story 5 complete - fully customizable

---

## Phase 8: User Story 6 - Visual Feedback and Status Information (Priority: P6)

**Goal**: Clear visual indicators for focus, mode, and activity

**Independent Test**: Navigate between panes/modes, verify indicators update

### Implementation for User Story 6

- [ ] T090 [P] [US6] Implement status bar view in internal/views/statusbar.go
- [ ] T091 [US6] Display current mode in status bar in internal/views/statusbar.go
- [ ] T092 [US6] Implement focused pane border highlight in internal/views/pane.go
- [ ] T093 [US6] Implement activity indicator for background panes in internal/views/pane.go
- [ ] T094 [US6] Implement resize mode context in internal/contexts/resize.go
- [ ] T095 [US6] Implement resize mode visual indicators in internal/views/pane.go
- [ ] T096 [US6] Add resize keybindings to preset in internal/keybindings/presets.go

**Checkpoint**: User Story 6 complete - polished UI

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, performance, and final quality

- [ ] T097 [P] Write user guide in docs/user-guide.md
- [ ] T098 [P] Write configuration reference in docs/configuration.md
- [ ] T099 [P] Write keybindings reference in docs/keybindings.md
- [ ] T100 [P] Write benchmark for render performance in tests/benchmark/render_bench_test.go
- [ ] T101 Optimize scrollback buffer for 100k lines in internal/scrollback/buffer.go
- [ ] T102 Add graceful degradation for terminals without mouse in internal/gui/gui.go
- [ ] T103 Add graceful degradation for limited color support in internal/views/pane.go
- [ ] T104 Implement exit confirmation for last pane in internal/gui/gui.go
- [ ] T105 Run quickstart.md validation scenarios

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-8)**: All depend on Foundational phase completion
  - US1 (P1): Can start immediately after Foundational
  - US2 (P2): Can start after Foundational, integrates with US1 pane view
  - US3 (P3): Can start after Foundational, uses scrollback from US2
  - US4 (P4): Can start after Foundational, requires layout from US1
  - US5 (P5): Can start after Foundational
  - US6 (P6): Can start after Foundational, enhances US1 views
- **Polish (Phase 9)**: Depends on all user stories being complete

### User Story Dependencies

```
         ┌──────────────────────────────────────────┐
         │          Phase 2: Foundational           │
         │  (config, PTY, scrollback, keybindings)  │
         └──────────────────┬───────────────────────┘
                            │
         ┌──────────────────┼──────────────────┐
         │                  │                  │
         ▼                  ▼                  ▼
    ┌─────────┐       ┌─────────┐       ┌─────────┐
    │   US1   │       │   US5   │       │   US6   │
    │ (Panes) │       │(Config) │       │(Visual) │
    └────┬────┘       └─────────┘       └─────────┘
         │
    ┌────┴────┐
    ▼         ▼
┌─────────┐  ┌─────────┐
│   US2   │  │   US4   │
│(Scroll) │  │(Session)│
└────┬────┘  └─────────┘
     │
     ▼
┌─────────┐
│   US3   │
│ (Copy)  │
└─────────┘
```

### Parallel Opportunities

**Within Phase 2 (Foundational)**:
```
T006, T007, T008 (config)     ──┐
T011, T012 (PTY)              ──┼── Can run in parallel
T014, T015 (scrollback)       ──┤
T017, T018, T019 (keybindings)──┘
```

**Within Phase 3 (US1)**:
```
T022, T023 (layout tree)      ──┐
T028 (pane view)              ──┼── Can run in parallel
T032 (context manager)        ──┤
T035 (GUI struct)             ──┘
```

**Across User Stories** (after US1 complete):
```
US2, US4, US5, US6 can proceed in parallel if team has capacity
US3 waits for US2 scrollback integration
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup ✓
2. Complete Phase 2: Foundational (config, PTY, scrollback buffer, keybindings)
3. Complete Phase 3: User Story 1 (panes, splits, navigation)
4. **STOP and VALIDATE**: Test basic multiplexer independently
5. Deploy/demo if ready - this is a usable product!

### Incremental Delivery

| Milestone | Stories | Value Delivered |
|-----------|---------|-----------------|
| MVP | US1 | Basic terminal multiplexer |
| Alpha | US1 + US2 | Multiplexer with easy scrollback |
| Beta | US1-4 | Full featured multiplexer |
| Release | US1-6 | Polished, customizable multiplexer |

### Estimated Effort

| Phase | Tasks | Estimated Hours |
|-------|-------|-----------------|
| Setup | 5 | 2h |
| Foundational | 16 | 24h |
| US1 (Panes) | 23 | 34h |
| US2 (Scroll) | 10 | 16h |
| US3 (Copy) | 16 | 24h |
| US4 (Session) | 11 | 16h |
| US5 (Config) | 10 | 16h |
| US6 (Visual) | 7 | 8h |
| Polish | 9 | 12h |
| **Total** | **107** | **~152h** |

---

## Notes

- [P] tasks = different files, no dependencies within phase
- [USn] label maps task to specific user story for traceability
- All tests use Go's standard testing with testify assertions
- Commit after each task or logical group
- Benchmarks required before performance optimization
- Stop at any checkpoint to validate story independently
