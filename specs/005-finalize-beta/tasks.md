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

- [ ] T001 Run baseline test suite `go test -tags=tests ./...` and record results
- [ ] T002 [P] Review existing alternate screen implementation in `internal/terminal/terminal.go`
- [ ] T003 [P] Review existing config system in `internal/config/config.go`
- [ ] T004 [P] Create `specs/005-finalize-beta/beta-checklist.md` from template

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Fix core terminal emulation and config infrastructure before user stories

**⚠️ CRITICAL**: These fixes are required for all user stories to work correctly

### Parser Enhancement

- [ ] T005 Add ANSI SU (Scroll Up) sequence handler `CSI n S` in `internal/terminal/parser.go`
- [ ] T006 Add ANSI SD (Scroll Down) sequence handler `CSI n T` in `internal/terminal/parser.go`
- [ ] T007 Add SO (Shift Out 0x0E) control code handler in `internal/terminal/parser.go`
- [ ] T008 Add SI (Shift In 0x0F) control code handler in `internal/terminal/parser.go`

### Scroll Region Validation

- [ ] T009 Add bounds validation for DECSTBM in `internal/terminal/parser.go` (clamp to [0, height-1])
- [ ] T010 Update `SetScrollRegion()` to reset to full screen if top > bottom in `internal/terminal/terminal.go`

### DEC Special Character Mapping

- [ ] T011 Create DEC Special character mapping table in `internal/terminal/charset.go`
- [ ] T012 Update cell output to apply DEC Special mapping when `useDECSpecial == true` in `internal/terminal/buffer.go`

**Checkpoint**: Foundation ready - parser handles all required sequences, user story implementation can begin

---

## Phase 3: User Story 1 - Terminal Transparency Parity (Priority: P1) 🎯 MVP

**Goal**: vim/less/htop behave exactly like native terminal with flawless scrolling, line drawing, and screen restore

**Independent Test**: Launch vim, less, and htop; verify bidirectional scroll, correct line-drawing, and clean exit/restore without artifacts

### Bidirectional Scrolling (less)

- [ ] T013 [P] [US1] Verify `scrollRegionUp()` shifts lines within [scrollTop, scrollBottom] in `internal/terminal/terminal.go`
- [ ] T014 [P] [US1] Verify `scrollRegionDown()` shifts lines within [scrollTop, scrollBottom] in `internal/terminal/terminal.go`
- [ ] T015 [US1] Ensure scrolled-off lines from main buffer append to scrollback in `internal/terminal/terminal.go`
- [ ] T016 [US1] Add unit test for scroll region up/down with small region (5,6) in `internal/terminal/terminal_test.go`
- [ ] T017 [US1] Create integration test `tests/integration/less_bidirectional_test.go` for 5k-line file

### Alternate Screen Buffer Restoration (vim/less)

- [ ] T018 [P] [US1] Verify `leaveAlternateScreenLocked()` restores cursor position (row, col, style) in `internal/terminal/terminal.go`
- [ ] T019 [P] [US1] Verify main buffer lines untouched during alternate screen in `internal/terminal/terminal.go`
- [ ] T020 [US1] Add unit test for rapid enter/leave alternate screen in `internal/terminal/terminal_test.go`
- [ ] T021 [US1] Add edge case test: resize during alternate screen in `internal/terminal/terminal_test.go`
- [ ] T022 [US1] Update integration test `tests/integration/vim_test.go` to verify full restore

### Line Drawing Characters (htop)

- [ ] T023 [P] [US1] Verify SO/SI toggle `useDECSpecial` flag in `internal/terminal/parser.go`
- [ ] T024 [P] [US1] Verify DEC Special mapping applied to cell characters in `internal/terminal/buffer.go`
- [ ] T025 [US1] Add unit test for DEC Special character mapping (q → horizontal line) in `internal/terminal/charset_test.go`
- [ ] T026 [US1] Create integration test `tests/integration/htop_test.go` for box-drawing characters

### Scrollback Disabled in Alternate Screen

- [ ] T027 [US1] Verify `ScrollUp()` no-ops when `usingAltBuffer == true` in `internal/terminal/terminal.go`
- [ ] T028 [US1] Verify `ScrollDown()` no-ops when `usingAltBuffer == true` in `internal/terminal/terminal.go`
- [ ] T029 [US1] Add unit test for scrollback disabled in alternate mode in `internal/terminal/terminal_test.go`

### Manual Validation for User Story 1

- [ ] T030 [US1] Manual test: less on 5k-line file, scroll up/down 10 times (SC-001)
- [ ] T031 [US1] Manual test: vim open/edit/quit, verify restore <1s (SC-003)
- [ ] T032 [US1] Manual test: htop for 10 minutes, verify zero render artifacts (SC-002)
- [ ] T033 [US1] Manual test: less with large output (thousands of lines), verify smooth scroll

**Checkpoint**: User Story 1 complete - vim/less/htop work flawlessly, independently testable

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

## Phase 5: User Story 3 - Beta Readiness Gate (Priority: P2)

**Goal**: Clear beta acceptance gate with repeatable manual and automated tests

**Independent Test**: Run beta checklist (manual vim/less/htop + go test ./...) and confirm all items pass

### Beta Checklist Creation

- [ ] T056 [P] [US3] Populate automated tests section in `specs/005-finalize-beta/beta-checklist.md`
- [ ] T057 [P] [US3] Populate manual terminal app tests in `specs/005-finalize-beta/beta-checklist.md`
- [ ] T058 [P] [US3] Populate manual config tests in `specs/005-finalize-beta/beta-checklist.md`
- [ ] T059 [P] [US3] Populate performance checks (SC-001 through SC-005) in `specs/005-finalize-beta/beta-checklist.md`

### Automated Test Execution

- [ ] T060 [US3] Run full test suite `go test -tags=tests ./...` and record results in beta-checklist.md
- [ ] T061 [US3] Run integration tests `go test -tags=tests ./tests/integration/...` and record results
- [ ] T062 [US3] Verify zero regressions from specs 001-004

### Manual Test Execution

- [ ] T063 [US3] Execute vim workflow test and record result in beta-checklist.md
- [ ] T064 [US3] Execute less scrolling test and record result in beta-checklist.md
- [ ] T065 [US3] Execute htop rendering test and record result in beta-checklist.md
- [ ] T066 [US3] Execute config default test and record result in beta-checklist.md
- [ ] T067 [US3] Execute config reload test and record result in beta-checklist.md
- [ ] T068 [US3] Execute config invalid test and record result in beta-checklist.md

### Performance Validation

- [ ] T069 [US3] Measure less scroll performance (10 attempts, expect <100ms each) and record SC-001
- [ ] T070 [US3] Measure htop stability (10 minutes, expect zero artifacts) and record SC-002
- [ ] T071 [US3] Measure vim restore time (expect <1s) and record SC-003
- [ ] T072 [US3] Measure config reload time (expect <1s) and record SC-004

### Sign-Off

- [ ] T073 [US3] Review beta-checklist.md for any FAIL results
- [ ] T074 [US3] If all PASS: sign off checklist and proceed to merge
- [ ] T075 [US3] If any FAIL: log issues and block beta release until resolved

**Checkpoint**: User Story 3 complete - beta gate validated, ready for release

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final improvements affecting multiple user stories

### Documentation

- [ ] T076 [P] Update README.md with beta release notes
- [ ] T077 [P] Update docs/usage.md with vim/less/htop workflows
- [ ] T078 [P] Update CHANGELOG.md with beta features and fixes

### Code Quality

- [ ] T079 [P] Run `go fmt ./...` across all modified files
- [ ] T080 [P] Run `go vet ./...` and fix any warnings
- [ ] T081 Code review: terminal.go changes for alternate screen/scrolling
- [ ] T082 Code review: config.go changes for validation/reload

### Edge Case Verification

- [ ] T083 Test edge case: scroll region with small window (bottom-top < 5)
- [ ] T084 Test edge case: alternate screen with bracketed paste enabled/disabled
- [ ] T085 Test edge case: rapid resize during vim/less/htop sessions
- [ ] T086 Test edge case: config reload while in alternate screen

### Final Validation

- [ ] T087 Run quickstart.md validation workflow from start to finish
- [ ] T088 Verify all constitution principles still PASS
- [ ] T089 Final test suite run: `go test -tags=tests ./...` (expect 100% pass)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup (T001-T004) - BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational (T005-T012) completion
- **User Story 2 (Phase 4)**: Depends on Foundational (T005-T012) completion - Can run parallel with US1
- **User Story 3 (Phase 5)**: Depends on US1 and US2 completion (needs features to test)
- **Polish (Phase 6)**: Depends on all user stories complete

### User Story Dependencies

- **User Story 1 (P1)**: BLOCKED by Foundational - No dependencies on other stories
- **User Story 2 (P1)**: BLOCKED by Foundational - Can run parallel with US1 (different files)
- **User Story 3 (P2)**: Depends on US1 + US2 (tests them) - Must run after both complete

### Within Each User Story

**User Story 1**:
1. Tests T013-T029 can run in parallel (marked [P])
2. Manual tests T030-T033 run after implementation complete

**User Story 2**:
1. Defaults (T034-T037) → Validation (T038-T044) → Hot-reload (T045-T051)
2. Most implementation tasks can run in parallel (marked [P])
3. Manual tests T052-T055 run after implementation complete

**User Story 3**:
1. Checklist population (T056-T059) runs in parallel
2. Test execution (T060-T072) runs sequentially (measures results)
3. Sign-off (T073-T075) runs last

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

**Phase 5 (User Story 3)**:
- T056-T059 (checklist population) in parallel

**Phase 6 (Polish)**:
- T076-T078 (documentation) in parallel
- T079-T080 (code quality) in parallel
- T083-T086 (edge cases) in parallel

---

## Parallel Example: User Story 1 Implementation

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
4. Add User Story 3 (T056-T075) → Test independently → Beta gate validated
5. Polish (T076-T089) → Final cleanup → Merge to main

### Parallel Team Strategy

With 2-3 developers after Foundational phase completes:

1. **Team completes Setup + Foundational together** (T001-T012)
2. **Once Foundational done**:
   - Developer A: User Story 1 (T013-T033) - Terminal fixes
   - Developer B: User Story 2 (T034-T055) - Config system
3. **After US1 + US2 complete**:
   - Developer A or B: User Story 3 (T056-T075) - Beta gate
4. **Final phase**:
   - All: Polish (T076-T089) - Code review and docs

---

## Success Criteria Mapping

| Task | Success Criteria | Target |
|------|------------------|--------|
| T030 | SC-001 | Less scrolls 10/10 times <100ms |
| T032 | SC-002 | htop zero artifacts in 10 min |
| T031 | SC-003 | Vim restore <1s, no residual |
| T053 | SC-004 | Config reload <1s, clear feedback |
| T060-T072 | SC-005 | Beta checklist passes one run |

---

## Notes

- **[P]** tasks = different files, no dependencies, can run in parallel
- **[Story]** label maps task to specific user story (US1, US2, US3)
- Each user story should be independently completable and testable
- Commit after each task or logical group (per constitution)
- Stop at each checkpoint to validate story independently
- If any manual test fails (T030-T033, T052-T055, T063-T068), log issue and fix before proceeding
- Beta release blocked until T073-T075 sign-off completes with all PASS

---

## Task Count Summary

- **Phase 1 (Setup)**: 4 tasks
- **Phase 2 (Foundational)**: 8 tasks
- **Phase 3 (User Story 1)**: 21 tasks
- **Phase 4 (User Story 2)**: 22 tasks
- **Phase 5 (User Story 3)**: 20 tasks
- **Phase 6 (Polish)**: 14 tasks

**Total**: 89 tasks

**Estimated Completion**:
- MVP (Setup + Foundational + US1): 33 tasks
- Full Beta (All phases): 89 tasks
