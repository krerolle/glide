# Quickstart: Finalize Beta

**Phase 1 Output** | **Date**: 2025-12-06

## Overview

This quickstart guide provides a step-by-step workflow for implementing the beta finalization features. Follow phases sequentially to ensure proper testing and validation.

---

## Prerequisites

- Go 1.21+ installed
- Glide repository cloned
- Branch `005-finalize-beta` checked out
- Dependencies installed (`go mod download`)
- Existing specs 001-004 completed (terminal, layout, config basics)

**Verify Prerequisites**:
```bash
cd /home/rrerolle/dev/glide
git checkout 005-finalize-beta
go version  # Should show 1.21 or higher
go test -tags=tests ./...  # Baseline test run (should pass)
```

---

## Phase 0: Setup & Research ✅

**Goal**: Complete research documentation and validate technical context.

**Status**: ✅ Complete (research.md generated)

### Steps

1. **Review research findings**:
   ```bash
   cat specs/005-finalize-beta/research.md
   ```

2. **Validate technical decisions**:
   - Bidirectional scrolling approach (ANSI SU/SD + DECSTBM)
   - Alternate screen buffer isolation
   - DEC Special character mapping (SO/SI)
   - Config hot-reload strategy (atomic swap)

3. **Confirm no open questions**: All NEEDS CLARIFICATION items resolved.

---

## Phase 1: Design & Contracts ✅

**Goal**: Generate data models, interface contracts, and quickstart guide.

**Status**: ✅ Complete

### Deliverables

- [x] `data-model.md` - Terminal state, config, checklist entities
- [x] `contracts/terminal-interface.md` - Terminal public API
- [x] `contracts/config-interface.md` - Config public API
- [x] `quickstart.md` - This file

### Verification

```bash
ls specs/005-finalize-beta/
# Expected: plan.md, research.md, data-model.md, contracts/, quickstart.md
```

---

## Phase 2: Implementation Tasks (Next Step)

**Goal**: Break down implementation into atomic tasks with dependencies.

**Status**: ⏳ Pending (run `/speckit.tasks` command)

### What Happens Next

The `/speckit.tasks` command will:
1. Read spec.md, data-model.md, contracts/
2. Generate `tasks.md` with granular tasks
3. Organize tasks by phase (testing, scrolling, config, integration)
4. Assign task IDs (T001, T002, ...) with dependencies
5. Mark testable vs. manual QA tasks

**Run This Command**:
```bash
# In Copilot Chat
/speckit.tasks
```

---

## Implementation Workflow (Post-tasks.md)

### Phase 2.1: Scrolling Fixes

**Focus**: FR-001 (bidirectional scrolling in less)

**Key Files**:
- `internal/terminal/terminal.go` - scrollRegionUp(), scrollRegionDown()
- `internal/terminal/parser.go` - Handle CSI S/T (SU/SD commands)
- `tests/integration/less_test.go` - Integration test

**Workflow**:
1. Review existing scroll region implementation
2. Add explicit SU/SD sequence handling in parser
3. Verify DECSTBM bounds clamping (edge case: small regions)
4. Run integration test: `go test -tags=tests ./tests/integration -run TestLessScroll`
5. Manual test: `less` on 5k-line file, scroll up/down 20 times

**Success Criteria**: SC-001 passes (10/10 scroll attempts clean)

---

### Phase 2.2: Alternate Screen Polish

**Focus**: FR-002 (vim/less restore main buffer)

**Key Files**:
- `internal/terminal/terminal.go` - EnterAlternateScreen(), LeaveAlternateScreen()
- `internal/terminal/parser.go` - Verify CSI ?1049h/l handling
- `tests/integration/vim_test.go` - Integration test

**Workflow**:
1. Trace alternate screen enter/leave code paths
2. Verify cursor save/restore (position + style) works correctly
3. Test edge case: rapid enter/leave (should not corrupt)
4. Test edge case: resize during alternate screen (buffers stay aligned)
5. Run integration test: `go test -tags=tests ./tests/integration -run TestVim`
6. Manual test: Open vim, edit, quit - verify previous content restored

**Success Criteria**: SC-003 passes (restore < 1s, no residual alt content)

---

### Phase 2.3: Line Drawing Characters

**Focus**: FR-003 (htop box-drawing via DEC Special)

**Key Files**:
- `internal/terminal/terminal.go` - useDECSpecial flag
- `internal/terminal/parser.go` - Handle SO (0x0E) / SI (0x0F)
- `internal/terminal/buffer.go` - Cell character mapping

**Workflow**:
1. Implement SO/SI control code parsing (toggle useDECSpecial)
2. Add DEC Special character mapping table (0x60-0x7E → line glyphs)
3. Ensure cells store mapped character (not original + flag)
4. Run integration test: `go test -tags=tests ./tests/integration -run TestHtop`
5. Manual test: Run htop for 10 minutes, verify box characters stable

**Success Criteria**: SC-002 passes (box-drawing correct, zero artifacts)

---

### Phase 2.4: Config Hot-Reload

**Focus**: FR-006, FR-007, FR-008 (defaults, hot-reload, validation)

**Key Files**:
- `internal/config/config.go` - Load(), Validate(), Reload()
- `internal/keybindings/registry.go` - Apply new bindings
- `config.example.yaml` - Document defaults

**Workflow**:
1. Implement DefaultConfig() with embedded defaults
2. Implement Validate() with all validation rules from data-model.md
3. Implement Reload() with transactional apply (all-or-nothing)
4. Add unit tests: `go test -tags=tests ./internal/config -run TestReload`
5. Manual test:
   - Start glide (no config.yaml) → verify defaults active
   - Edit config.yaml (change prefix) → Ctrl+B,R → verify new prefix works
   - Edit config.yaml (invalid YAML) → Ctrl+B,R → verify error shown, old config retained

**Success Criteria**: SC-004 passes (reload < 1s, clear error/success)

---

### Phase 2.5: Beta Acceptance Checklist

**Focus**: FR-009 (beta gate with manual + automated tests)

**Key Files**:
- `specs/005-finalize-beta/beta-checklist.md` (create this)
- `tests/integration/*_test.go` - Automated tests

**Workflow**:
1. Create beta-checklist.md with template:
   - Section 1: Automated tests (go test results)
   - Section 2: Manual terminal app tests (vim, less, htop)
   - Section 3: Manual config tests (defaults, reload, invalid)
   - Section 4: Performance checks (SC-001 through SC-005)
2. Run full test suite: `go test -tags=tests ./...`
3. Execute each manual test, record result (PASS/FAIL/NOTES)
4. If any FAIL: Log issue, block beta release
5. If all PASS: Sign off checklist, tag beta

**Success Criteria**: SC-005 passes (checklist completes in one run)

---

## Testing Strategy

### Unit Tests

**Location**: `internal/*/\*_test.go`

**Coverage**: Component logic in isolation (terminal state, config validation, parser)

**Run**:
```bash
go test -tags=tests ./internal/...
```

**Example Tests**:
- `TestEnterAlternateScreen_SavesCursor`
- `TestScrollRegionUp_SmallRegion`
- `TestConfigValidate_InvalidPrefix`
- `TestDECSpecialMapping_LineDrawing`

---

### Integration Tests

**Location**: `tests/integration/*_test.go`

**Coverage**: End-to-end terminal app workflows (vim, less, htop)

**Run**:
```bash
go test -tags=tests ./tests/integration/...
```

**Example Tests**:
- `TestVimQuitRestoresScreen` - Launch vim, quit, verify restore
- `TestLessScrollBidirectional` - Scroll up/down in less, verify clean
- `TestHtopLineDrawing` - Check box characters render correctly

---

### Manual QA Tests

**Location**: `specs/005-finalize-beta/beta-checklist.md`

**Coverage**: Visual inspection, performance validation, real-world usage

**Example Tests**:
- Launch less on 5k-line file, scroll up/down 10 times (< 100ms each)
- Run htop for 10 minutes, verify no render artifacts
- Start glide without config, verify Ctrl+B prefix works
- Edit config.yaml (invalid), reload, verify error message clear

---

## Debugging Tips

### Alternate Screen Issues

**Symptom**: Vim/less leaves residual content on exit

**Debug**:
```go
// Add logging to terminal.go LeaveAlternateScreen()
log.Printf("LeaveAltScreen: restoreCursor=%v, savedCursor=%+v", restoreCursor, t.savedCursor)
```

**Check**:
- Is `leaveAlternateScreenLocked()` called?
- Is `usingAltBuffer` correctly toggled to false?
- Is `savedCursor` populated when entering (mode 1049)?

---

### Scrolling Corruption

**Symptom**: Less shows garbled lines when scrolling up

**Debug**:
```go
// Add logging to scrollRegionUp()
log.Printf("ScrollRegionUp: n=%d, region=[%d,%d]", n, t.scrollTop, t.scrollBottom)
```

**Check**:
- Is scroll region correctly set (DECSTBM parsed)?
- Are lines shifted within region bounds only?
- Are blank lines inserted at bottom (not top)?

---

### Config Reload Fails

**Symptom**: Error "conflicting keybindings" but none visible

**Debug**:
```bash
# Run config validator standalone
go run cmd/glide/main.go --validate-config config.yaml
```

**Check**:
- Are default bindings merged with user bindings correctly?
- Is prefix used in comparisons (e.g., "Ctrl+B,C" vs "C")?
- Are mode-specific bindings isolated (normal vs. copy)?

---

## Performance Profiling

### Scrolling Performance

**Goal**: Verify SC-001 (scroll operations < 100ms)

**Profile**:
```bash
go test -tags=tests -bench=BenchmarkScrollRegionUp ./internal/terminal -cpuprofile=cpu.prof
go tool pprof cpu.prof
```

**Check**:
- Is line shifting O(region height)?
- Are dirty flags correctly set (no full-screen redraw)?

---

### Config Reload Performance

**Goal**: Verify SC-004 (reload < 1s)

**Profile**:
```bash
time glide --reload-config config.yaml
```

**Check**:
- YAML parsing time < 100ms
- Keybinding registration time < 100ms
- Total reload time < 1s

---

## Rollout Checklist

Before merging to main:

- [ ] All unit tests pass: `go test -tags=tests ./...`
- [ ] All integration tests pass: `go test -tags=tests ./tests/integration/...`
- [ ] Beta checklist completed: `specs/005-finalize-beta/beta-checklist.md` signed off
- [ ] Manual QA passed: vim, less, htop workflows clean
- [ ] Performance criteria met: SC-001 through SC-005 all PASS
- [ ] Documentation updated: README.md, docs/usage.md
- [ ] Config example updated: `config.example.yaml` has all defaults
- [ ] Changelog entry: CHANGELOG.md includes beta features

---

## Post-Merge Tasks

After beta release:

1. **Tag release**: `git tag v0.9.0-beta && git push --tags`
2. **Build binaries**: `make build` for Linux/macOS
3. **Update documentation**: Sync docs/ with latest features
4. **Announce beta**: Post to discussions, update README badge
5. **Monitor issues**: Triage bug reports in GitHub issues

---

## Common Pitfalls

1. **Forgetting to clamp scroll region bounds**:
   - Symptom: Panic on small terminal (< 5 rows)
   - Fix: Always clamp `scrollTop` and `scrollBottom` to [0, height-1]

2. **Alternate screen leaking scrollback**:
   - Symptom: Scrollback shows alternate screen lines
   - Fix: Ensure `appendScrollback()` checks `usingAltBuffer` flag

3. **Config reload partial apply**:
   - Symptom: New prefix works but old bindings remain
   - Fix: Apply must be atomic (all-or-nothing), rollback on error

4. **DEC Special not reverting**:
   - Symptom: Characters after htop show as box-drawing
   - Fix: Ensure SI (0x0F) resets `useDECSpecial` to false

5. **Race in concurrent config access**:
   - Symptom: Panic during reload under load
   - Fix: Ensure Apply() and Reload() have external lock (single-writer)

---

## Success Metrics

### Beta Acceptance Gate

| Metric | Target | Validation |
|--------|--------|------------|
| Less scrolling | 10/10 clean, < 100ms each | SC-001, manual test |
| htop rendering | Zero artifacts in 10 min | SC-002, manual test |
| Vim restore | < 1s, full restore | SC-003, integration test |
| Config reload | < 1s, clear feedback | SC-004, manual test |
| Beta checklist | One-pass completion | SC-005, manual QA |

**Gate Decision**: If all 5 metrics PASS → green-light beta release

---

## Next Steps

1. **Run `/speckit.tasks`** to generate tasks.md
2. **Review tasks.md** for task breakdown and dependencies
3. **Start Phase 2.1** (scrolling fixes) from tasks
4. **Commit iteratively** after each task completion (per constitution)
5. **Update beta-checklist.md** as tests pass
6. **Sign off checklist** when all PASS → merge to main

---

## References

1. Feature Spec: `specs/005-finalize-beta/spec.md`
2. Research: `specs/005-finalize-beta/research.md`
3. Data Model: `specs/005-finalize-beta/data-model.md`
4. Terminal Contract: `specs/005-finalize-beta/contracts/terminal-interface.md`
5. Config Contract: `specs/005-finalize-beta/contracts/config-interface.md`
6. Glide Constitution: `.specify/memory/constitution.md`
7. Example Config: `config.example.yaml`
