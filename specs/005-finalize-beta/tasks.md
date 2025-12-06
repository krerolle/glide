# Tasks: Finalize Beta

**Input**: Design documents from `/specs/005-finalize-beta/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Branch**: `005-finalize-beta` | **Date**: 2025-12-06

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup

**Purpose**: Initialize beta finalization workflow and validation baseline

- [X] T001 Run baseline test suite `go test -tags=tests ./...` and record results
- [X] T002 [P] Review existing alternate screen implementation in `internal/terminal/terminal.go`
- [X] T003 [P] Review existing config system in `internal/config/config.go`
- [X] T004 [P] Create `specs/005-finalize-beta/beta-checklist.md` from template

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Fix core terminal emulation and config infrastructure before user stories

**⚠️ CRITICAL**: These fixes are required for all user stories to work correctly

### Parser Enhancement

- [X] T005 Add ANSI SU (Scroll Up) sequence handler `CSI n S` in `internal/terminal/parser.go`
- [X] T006 Add ANSI SD (Scroll Down) sequence handler `CSI n T` in `internal/terminal/parser.go`
- [X] T007 Add SO (Shift Out 0x0E) control code handler in `internal/terminal/parser.go`
- [X] T008 Add SI (Shift In 0x0F) control code handler in `internal/terminal/parser.go`

### Scroll Region Validation

- [X] T009 Add bounds validation for DECSTBM in `internal/terminal/parser.go` (clamp to [0, height-1])
- [X] T010 Update `SetScrollRegion()` to reset to full screen if top > bottom in `internal/terminal/terminal.go`

### DEC Special Character Mapping

- [X] T011 Create DEC Special character mapping table in `internal/terminal/charset.go`
- [X] T012 Update cell output to apply DEC Special mapping when `useDECSpecial == true` in `internal/terminal/buffer.go`

**Checkpoint**: Foundation ready - parser handles all required sequences, user story implementation can begin

---

## Phase 3: User Story 1 - Terminal Transparency Parity (Priority: P1) 🎯 MVP

**Goal**: vim/less/htop behave exactly like native terminal with flawless scrolling, line drawing, and screen restore

**Independent Test**: Launch vim, less, and htop; verify bidirectional scroll, correct line-drawing, and clean exit/restore without artifacts

### Bidirectional Scrolling (less)

- [X] T013 [P] [US1] Verify `scrollRegionUp()` shifts lines within [scrollTop, scrollBottom] in `internal/terminal/terminal.go`
- [X] T014 [P] [US1] Verify `scrollRegionDown()` shifts lines within [scrollTop, scrollBottom] in `internal/terminal/terminal.go`
- [X] T015 [US1] Ensure scrolled-off lines from main buffer append to scrollback in `internal/terminal/terminal.go`
- [X] T016 [US1] Add unit test for scroll region up/down with small region (5,6) in `internal/terminal/terminal_test.go`
- [X] T017 [US1] Create integration test `tests/integration/less_bidirectional_test.go` for 5k-line file

### Alternate Screen Buffer Restoration (vim/less)

- [X] T018 [P] [US1] Verify `leaveAlternateScreenLocked()` restores cursor position (row, col, style) in `internal/terminal/terminal.go`
- [X] T019 [P] [US1] Verify main buffer lines untouched during alternate screen in `internal/terminal/terminal.go`
- [X] T020 [US1] Add unit test for rapid enter/leave alternate screen in `internal/terminal/terminal_test.go`
- [X] T021 [US1] Add edge case test: resize during alternate screen in `internal/terminal/terminal_test.go`
- [X] T022 [US1] Update integration test `tests/integration/vim_test.go` to verify full restore

### Line Drawing Characters (htop)

- [X] T023 [P] [US1] Verify SO/SI toggle `useDECSpecial` flag in `internal/terminal/parser.go`
- [X] T024 [P] [US1] Verify DEC Special mapping applied to cell characters in `internal/terminal/buffer.go`
- [X] T025 [US1] Add unit test for DEC Special character mapping (q → horizontal line) in `internal/terminal/charset_test.go`
- [X] T026 [US1] Create integration test `tests/integration/htop_test.go` for box-drawing characters

### Scrollback Disabled in Alternate Screen

- [X] T027 [US1] Verify `ScrollUp()` no-ops when `usingAltBuffer == true` in `internal/terminal/terminal.go`
- [X] T028 [US1] Verify `ScrollDown()` no-ops when `usingAltBuffer == true` in `internal/terminal/terminal.go`
- [X] T029 [US1] Add unit test for scrollback disabled in alternate mode in `internal/terminal/terminal_test.go`

### Manual Validation for User Story 1

- [ ] T030 [US1] Manual test: less on 5k-line file, scroll up/down 10 times (SC-001)
- [ ] T031 [US1] Manual test: vim open/edit/quit, verify restore <1s (SC-003)
- [ ] T032 [US1] Manual test: htop for 10 minutes, verify zero render artifacts (SC-002)
- [ ] T033 [US1] Manual test: less with large output (thousands of lines), verify smooth scroll

**Checkpoint**: User Story 1 complete - vim/less/htop work flawlessly, independently testable

---

## Phase 3.5: Critical Fix - Less Arrow Key Scrolling (BLOCKER for Beta)

**Problem**: User reports less cannot scroll up with PageUp/u or with arrow keys (up/down), only down with PageDown/d works.

**Goal**: Fix less scrolling so all navigation keys work bidirectionally as in native terminal

**Root Cause Investigation**:
- Arrow keys and PageUp/PageDn are sent correctly to PTY (verified in `internal/gui/gui.go`)
- Less may not be receiving keys properly or terminal state mismatch
- Possible issues: Application cursor key mode (DECCKM), keypad mode, or terminfo mismatch
- **UPDATE 2025-12-06**: DECCKM was missing implementation - FIXED
- **UPDATE 2025-12-06**: Less does NOT use CSI S/T for scrolling, uses ESC M (Reverse Index) for upscroll
- **UPDATE 2025-12-06**: ESC M only moved cursor, not scrolling region - PARTIALLY FIXED with reverseIndex()

### Diagnostic Tasks

- [X] T033a [US1-FIX] Create diagnostic test: launch less in glide, log all keypresses and PTY output in `tests/integration/less_diagnostic_test.go`
- [X] T033b [US1-FIX] Manual test: less /tmp/test100.txt, press up arrow, check if PTY receives `\x1b[A` sequence
- [X] T033c [US1-FIX] Manual test: less /tmp/test100.txt, press PageUp, check if PTY receives `\x1b[5~` sequence
- [X] T033d [US1-FIX] Compare glide vs native terminal: run `less` with `strace -e write` to see what sequences are sent

### Fix Implementation

- [X] T033e [US1-FIX] Verify application cursor key mode (DECCKM) handling in `internal/terminal/parser.go` - mode 1 should be tracked
- [X] T033f [US1-FIX] Check if less expects different key sequences - review terminfo for xterm-256color vs actual sequences sent
- [X] T033g [US1-FIX] Add test: verify arrow keys work in alternate screen mode in `internal/terminal/terminal_test.go`
- [X] T033h [US1-FIX] Test with TERM=xterm-256color explicitly set - verify glide sets correct TERM in PTY environment
- [X] T033i [US1-FIX] Fix identified issue: update key encoding, terminfo, or parser state machine as needed
- [X] T033i2 [US1-FIX] Implement Reverse Index (RI) scroll region support in `internal/terminal/terminal.go`
- [X] T033i3 [US1-FIX] **NEXT**: Remove all debug logging (printf) from parser.go, terminal.go, buffer.go, renderer.go
- [X] T033i4 [US1-FIX] **NEXT**: Fix rendering artifacts caused by debug output interfering with tcell
- [ ] T033i5 [US1-FIX] **NEXT**: Test reverseIndex() with multi-line upscrolls (u command in less)
- [ ] T033i6 [US1-FIX] **NEXT**: Verify RI behavior when cursor NOT at scrollTop (should only move cursor)

### Validation

- [X] T033j [US1-FIX] Integration test: less with 100+ lines, verify up/down arrows scroll both directions in `tests/integration/less_test.go`
- [X] T033k [US1-FIX] Integration test: less with 100+ lines, verify PageUp/PageDn scroll both directions
- [ ] T033l [US1-FIX] Manual test: less on large file, navigate with u/d/arrows/PageUp/PageDn - all must work smoothly (PARTIALLY WORKING - artifacts present)

**Status**: Reverse Index implemented, but debug code causing rendering artifacts. Need cleanup before final validation.

**Checkpoint**: Less scrolling fully functional - all navigation keys work bidirectionally ⚠️ BLOCKS Phase 4

---

## Phase 4: User Story 2 - Reliable Config & Hot-Reload (Priority: P1)

**Goal**: Keybindings/config load and hot-reload consistently with defaults and validation

**Independent Test**: Start with defaults, edit keybindings, trigger reload, confirm actions update without restart or errors

### Default Config Implementation

- [ ] T034 [P] [US2] Implement `DefaultConfig()` with embedded defaults in `internal/config/config.go`
- [ ] T035 [P] [US2] Document all default values in `config.example.yaml`
- [ ] T036 [US2] Update `Load()` to return defaults if file not found in `internal/config/config.go`
- [ ] T037 [US2] Add unit test for default config loads correctly in `internal/config/config_test.go`

### Config Validation

- [ ] T038 [P] [US2] Implement `Validate()` method with all validation rules in `internal/config/config.go`
- [ ] T039 [P] [US2] Add prefix validation (valid tcell key string) in `internal/config/config.go`
- [ ] T040 [P] [US2] Add keybinding conflict detection in `internal/config/config.go`
- [ ] T041 [P] [US2] Add scrollback_lines range validation [1000, 1M] in `internal/config/config.go`
- [ ] T042 [US2] Add unit test for invalid prefix validation in `internal/config/config_test.go`
- [ ] T043 [US2] Add unit test for conflicting bindings validation in `internal/config/config_test.go`
- [ ] T044 [US2] Add unit test for out-of-range scrollback validation in `internal/config/config_test.go`

### Hot-Reload Implementation

- [ ] T045 [US2] Implement `Reload()` with transactional apply (all-or-nothing) in `internal/config/config.go`
- [ ] T046 [US2] Implement `Apply()` to update keybindings registry in `internal/config/config.go`
- [ ] T047 [US2] Add rollback mechanism on apply failure in `internal/config/config.go`
- [ ] T048 [US2] Add status bar error reporting for reload failures in `internal/gui/gui.go`
- [ ] T049 [US2] Add status bar success message for successful reload in `internal/gui/gui.go`
- [ ] T050 [US2] Add unit test for reload with invalid config preserves previous in `internal/config/config_test.go`
- [ ] T051 [US2] Add unit test for reload with valid config applies changes in `internal/config/config_test.go`

### Manual Validation for User Story 2

- [ ] T052 [US2] Manual test: start glide without config.yaml, verify defaults active
- [ ] T053 [US2] Manual test: edit config.yaml (change prefix), reload, verify new prefix works (SC-004)
- [ ] T054 [US2] Manual test: edit config.yaml (invalid YAML), reload, verify error shown and old config retained
- [ ] T055 [US2] Manual test: config reload during alternate screen (vim open), verify no state disruption

**Checkpoint**: User Story 2 complete - config system reliable with hot-reload, independently testable

---

## Phase 5: User Story 4 - Instant History Search (Ctrl+R) (Priority: P1)

**Goal**: Ctrl+R enters reverse history search mode immediately without delay for instant command reuse

**Independent Test**: Press Ctrl+R, verify immediate search mode entry, type characters, verify instant filtering

### History Buffer Management

- [ ] T056 [P] [US4] Create history buffer structure in `internal/terminal/history.go` with ring buffer (last N commands)
- [ ] T057 [P] [US4] Implement history append on command execution in `internal/terminal/history.go`
- [ ] T058 [US4] Add history persistence to file (optional, load on startup) in `internal/terminal/history.go`
- [ ] T059 [US4] Add unit test for history buffer append/retrieve in `internal/terminal/history_test.go`

### Search Mode Implementation

- [ ] T060 [US4] Create search mode state machine in `internal/contexts/search.go`
- [ ] T061 [US4] Implement Ctrl+R detection in GUI key handler in `internal/gui/gui.go`
- [ ] T062 [US4] Add alternate screen check: if `usingAltBuffer` forward Ctrl+R to PTY in `internal/gui/gui.go`
- [ ] T063 [US4] Add search mode entry: activate search context, show prompt overlay in `internal/views/search.go`
- [ ] T064 [US4] Implement incremental history filtering (<100ms per keystroke) in `internal/terminal/history.go`
- [ ] T065 [US4] Add unit test for search mode entry <50ms in `internal/contexts/search_test.go`
- [ ] T066 [US4] Add unit test for filtering performance <100ms on 100-entry history in `internal/terminal/history_test.go`

### Search Mode Key Bindings

- [ ] T067 [P] [US4] Handle repeated Ctrl+R to cycle to next match in `internal/contexts/search.go`
- [ ] T068 [P] [US4] Handle Enter to execute selected command in `internal/contexts/search.go`
- [ ] T069 [P] [US4] Handle Esc/Ctrl+C to exit search without executing in `internal/contexts/search.go`
- [ ] T070 [US4] Add unit test for search mode key bindings in `internal/contexts/search_test.go`

### Search Prompt UI

- [ ] T071 [US4] Implement search prompt overlay at bottom of terminal in `internal/views/search.go`
- [ ] T072 [US4] Display current search query and matched command in `internal/views/search.go`
- [ ] T073 [US4] Add "no results" message for empty history or no matches in `internal/views/search.go`
- [ ] T074 [US4] Add unit test for search prompt rendering in `internal/views/search_test.go`

### Integration with PTY

- [ ] T075 [US4] Insert selected command into PTY input buffer on Enter in `internal/pty/pty.go`
- [ ] T076 [US4] Ensure command executes as if user typed it manually in `internal/pty/pty.go`
- [ ] T077 [US4] Add integration test `tests/integration/history_search_test.go` for full Ctrl+R workflow

### Manual Validation for User Story 4

- [ ] T078 [US4] Manual test: press Ctrl+R, verify search prompt appears <50ms (SC-006)
- [ ] T079 [US4] Manual test: type search query, verify instant filtering <100ms per keystroke (SC-006)
- [ ] T080 [US4] Manual test: press Ctrl+R multiple times, verify cycles through matches
- [ ] T081 [US4] Manual test: press Ctrl+R in vim, verify forwarded to vim (not intercepted)
- [ ] T082 [US4] Manual test: empty history, verify "no results" message shown

**Checkpoint**: User Story 4 complete - Ctrl+R history search instant and responsive, independently testable

---

## Phase 6: User Story 3 - Beta Readiness Gate (Priority: P2)

**Goal**: Clear beta acceptance gate with repeatable manual and automated tests

**Independent Test**: Run beta checklist (manual vim/less/htop + go test ./...) and confirm all items pass

### Beta Checklist Creation

- [ ] T083 [P] [US3] Populate automated tests section in `specs/005-finalize-beta/beta-checklist.md`
- [ ] T084 [P] [US3] Populate manual terminal app tests in `specs/005-finalize-beta/beta-checklist.md`
- [ ] T085 [P] [US3] Populate manual config tests in `specs/005-finalize-beta/beta-checklist.md`
- [ ] T086 [P] [US3] Populate performance checks (SC-001 through SC-006) in `specs/005-finalize-beta/beta-checklist.md`

### Automated Test Execution

- [ ] T087 [US3] Run full test suite `go test -tags=tests ./...` and record results in beta-checklist.md
- [ ] T088 [US3] Run integration tests `go test -tags=tests ./tests/integration/...` and record results
- [ ] T089 [US3] Verify zero regressions from specs 001-004

### Manual Test Execution

- [ ] T090 [US3] Execute vim workflow test and record result in beta-checklist.md
- [ ] T091 [US3] Execute less scrolling test and record result in beta-checklist.md
- [ ] T092 [US3] Execute htop rendering test and record result in beta-checklist.md
- [ ] T093 [US3] Execute config default test and record result in beta-checklist.md
- [ ] T094 [US3] Execute config reload test and record result in beta-checklist.md
- [ ] T095 [US3] Execute config invalid test and record result in beta-checklist.md
- [ ] T096 [US3] Execute Ctrl+R history search test and record result in beta-checklist.md

### Performance Validation

- [ ] T097 [US3] Measure less scroll performance (10 attempts, expect <100ms each) and record SC-001
- [ ] T098 [US3] Measure htop stability (10 minutes, expect zero artifacts) and record SC-002
- [ ] T099 [US3] Measure vim restore time (expect <1s) and record SC-003
- [ ] T100 [US3] Measure config reload time (expect <1s) and record SC-004
- [ ] T101 [US3] Measure Ctrl+R response time (expect <50ms) and filtering (expect <100ms) and record SC-006

### Sign-Off

- [ ] T102 [US3] Review beta-checklist.md for any FAIL results
- [ ] T103 [US3] If all PASS: sign off checklist and proceed to merge
- [ ] T104 [US3] If any FAIL: log issues and block beta release until resolved

**Checkpoint**: User Story 3 complete - beta gate validated, ready for release

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final improvements affecting multiple user stories

### Documentation

- [ ] T105 [P] Update README.md with beta release notes
- [ ] T106 [P] Update docs/usage.md with vim/less/htop workflows and Ctrl+R usage
- [ ] T107 [P] Update CHANGELOG.md with beta features and fixes

### Code Quality

- [ ] T108 [P] Run `go fmt ./...` across all modified files
- [ ] T109 [P] Run `go vet ./...` and fix any warnings
- [ ] T110 Code review: terminal.go changes for alternate screen/scrolling
- [ ] T111 Code review: config.go changes for validation/reload
- [ ] T112 Code review: history.go and search.go for Ctrl+R implementation

### Edge Case Verification

- [ ] T113 Test edge case: scroll region with small window (bottom-top < 5)
- [ ] T114 Test edge case: alternate screen with bracketed paste enabled/disabled
- [ ] T115 Test edge case: rapid resize during vim/less/htop sessions
- [ ] T116 Test edge case: config reload while in alternate screen
- [ ] T117 Test edge case: Ctrl+R with empty history
- [ ] T118 Test edge case: rapid Ctrl+R presses cycle without lag

### Final Validation

- [ ] T119 Run quickstart.md validation workflow from start to finish
- [ ] T120 Verify all constitution principles still PASS
- [ ] T121 Final test suite run: `go test -tags=tests ./...` (expect 100% pass)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup (T001-T004) - BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational (T005-T012) completion
- **User Story 2 (Phase 4)**: Depends on Foundational (T005-T012) completion - Can run parallel with US1
- **User Story 4 (Phase 5)**: Depends on Foundational (T005-T012) completion - Can run parallel with US1 and US2
- **User Story 3 (Phase 6)**: Depends on US1, US2, and US4 completion (needs features to test)
- **Polish (Phase 7)**: Depends on all user stories complete

### User Story Dependencies

- **User Story 1 (P1)**: BLOCKED by Foundational - No dependencies on other stories
- **User Story 2 (P1)**: BLOCKED by Foundational - Can run parallel with US1 (different files)
- **User Story 4 (P1)**: BLOCKED by Foundational - Can run parallel with US1 and US2 (different files)
- **User Story 3 (P2)**: Depends on US1 + US2 + US4 (tests them) - Must run after all complete

### Within Each User Story

**User Story 1**:
1. Tests T013-T029 can run in parallel (marked [P])
2. Manual tests T030-T033 run after implementation complete

**User Story 2**:
1. Defaults (T034-T037) → Validation (T038-T044) → Hot-reload (T045-T051)
2. Most implementation tasks can run in parallel (marked [P])
3. Manual tests T052-T055 run after implementation complete

**User Story 3**:
1. Checklist population (T083-T086) runs in parallel
2. Test execution (T087-T101) runs sequentially (measures results)
3. Sign-off (T102-T104) runs last

**User Story 4**:
1. History buffer (T056-T059) in parallel with Search mode (T060-T066)
2. Key bindings (T067-T070) can run in parallel
3. Manual tests (T078-T082) run after implementation complete

### Parallel Opportunities

**Phase 1 (Setup)**: T002, T003, T004 can run in parallel

**Phase 2 (Foundational)**:
- T005-T008 (parser enhancements) can run in parallel
- T011-T012 (charset mapping) can run in parallel after T011

**Phase 3 (User Story 1)**:
- T013-T014 (scrolling verification) in parallel
- T018-T019 (alternate screen verification) in parallel
- T023-T024 (line drawing verification) in parallel

**Phase 4 (User Story 2)**:
- T034-T036 (default config) in parallel
- T038-T041 (validation rules) in parallel
- All unit tests (T037, T042-T044, T050-T051) in parallel after implementation

**Phase 5 (User Story 4)**:
- T056-T057 (history buffer) in parallel
- T067-T069 (key bindings) in parallel

**Phase 6 (User Story 3)**:
- T083-T086 (checklist population) in parallel

**Phase 7 (Polish)**:
- T105-T107 (documentation) in parallel
- T108-T109 (code quality) in parallel
- T113-T118 (edge cases) in parallel

---

## Parallel Example: User Story 4 Implementation

```bash
# Launch history buffer and search mode tasks together:
Developer A: "Create history buffer structure in internal/terminal/history.go" (T056)
Developer B: "Create search mode state machine in internal/contexts/search.go" (T060)

# Launch key binding tasks together:
Developer A: "Handle repeated Ctrl+R to cycle" (T067)
Developer B: "Handle Enter to execute command" (T068)
Developer C: "Handle Esc/Ctrl+C to exit" (T069)
```

---

## Implementation Strategy

```bash
# Launch scrolling verification tasks together:
Developer A: "Verify scrollRegionUp() in internal/terminal/terminal.go" (T013)
Developer B: "Verify scrollRegionDown() in internal/terminal/terminal.go" (T014)

# Launch alternate screen verification tasks together:
Developer A: "Verify leaveAlternateScreenLocked() restores cursor" (T018)
Developer B: "Verify main buffer untouched during alternate screen" (T019)

# Launch line drawing verification tasks together:
Developer A: "Verify SO/SI toggle useDECSpecial" (T023)
Developer B: "Verify DEC Special mapping applied to cells" (T024)
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001-T004)
2. Complete Phase 2: Foundational (T005-T012) ⚠️ CRITICAL BLOCKER
3. Complete Phase 3: User Story 1 (T013-T033)
4. **STOP and VALIDATE**: Test vim/less/htop independently
5. If US1 passes → proceed to US2 or declare MVP ready

### Incremental Delivery

1. Setup + Foundational (T001-T012) → Foundation ready
2. Add User Story 1 (T013-T033) → Test independently → MVP ready! ✅
3. Add User Story 2 (T034-T055) → Test independently → Config reliability added
4. Add User Story 4 (T056-T082) → Test independently → History search added
5. Add User Story 3 (T083-T104) → Test independently → Beta gate validated
6. Polish (T105-T121) → Final cleanup → Merge to main

### Parallel Team Strategy

With 2-3 developers after Foundational phase completes:

1. **Team completes Setup + Foundational together** (T001-T012)
2. **Once Foundational done**:
   - Developer A: User Story 1 (T013-T033) - Terminal fixes
   - Developer B: User Story 2 (T034-T055) - Config system
   - Developer C: User Story 4 (T056-T082) - History search
3. **After US1 + US2 + US4 complete**:
   - Developer A or B or C: User Story 3 (T083-T104) - Beta gate
4. **Final phase**:
   - All: Polish (T105-T121) - Code review and docs

---

## Success Criteria Mapping

| Task | Success Criteria | Target |
|------|------------------|--------|
| T030 | SC-001 | Less scrolls 10/10 times <100ms |
| T032 | SC-002 | htop zero artifacts in 10 min |
| T031 | SC-003 | Vim restore <1s, no residual |
| T053 | SC-004 | Config reload <1s, clear feedback |
| T078-T079 | SC-006 | Ctrl+R <50ms, filter <100ms |
| T087-T101 | SC-005 | Beta checklist passes one run |

---

## Notes

- **[P]** tasks = different files, no dependencies, can run in parallel
- **[Story]** label maps task to specific user story (US1, US2, US3, US4)
- Each user story should be independently completable and testable
- Commit after each task or logical group (per constitution)
- Stop at each checkpoint to validate story independently
- If any manual test fails (T030-T033, T052-T055, T078-T082, T090-T096), log issue and fix before proceeding
- Beta release blocked until T102-T104 sign-off completes with all PASS

---

## Task Count Summary

- **Phase 1 (Setup)**: 4 tasks
- **Phase 2 (Foundational)**: 8 tasks
- **Phase 3 (User Story 1)**: 21 tasks
- **Phase 3.5 (Critical Fix - Less Scrolling)**: 12 tasks ⚠️ BLOCKER
- **Phase 4 (User Story 2)**: 22 tasks
- **Phase 5 (User Story 4)**: 27 tasks
- **Phase 6 (User Story 3)**: 22 tasks
- **Phase 7 (Polish)**: 17 tasks

**Total**: 133 tasks

**Estimated Completion**:
- MVP (Setup + Foundational + US1 + Less Fix): 45 tasks
- Full Beta (All phases): 133 tasks
