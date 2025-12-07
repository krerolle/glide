# Beta Readiness Checklist

**Feature**: Finalize Beta (005)
**Date**: 2025-12-07
**Status**: ✅ APPROVED FOR BETA RELEASE

## Purpose

This checklist validates beta release readiness through automated tests, manual terminal application tests, config system validation, and performance verification. All items must pass before beta release.

---

## 1. Automated Tests

### Full Test Suite

- [X] `go test -tags=tests ./...` - All tests pass with zero failures
- [X] `go test -tags=tests ./tests/integration/...` - All integration tests pass
- [X] No regressions from specs 001-004

**Results**:
```
Date: 2025-12-07
Command: go test -tags=tests ./...
Status: PASS
Output:
ok      github.com/glide-term/glide/internal/clipboard  (cached)
ok      github.com/glide-term/glide/internal/config     (cached)
ok      github.com/glide-term/glide/internal/gui        0.008s
ok      github.com/glide-term/glide/internal/keybindings        (cached)
ok      github.com/glide-term/glide/internal/pty        0.116s
ok      github.com/glide-term/glide/internal/terminal   0.016s
ok      github.com/glide-term/glide/tests/integration   42.537s
```

---

## 2. Manual Terminal Application Tests

### Test Environment
- OS: Linux
- Terminal: VS Code integrated terminal
- Shell: zsh

### 2.1 Vim Test (User Story 1)

**Objective**: Verify alternate screen buffer restore and no visual artifacts

**Steps**:
1. Launch glide
2. Run `vim test.txt`
3. Edit file (insert mode, type text, navigate)
4. Exit vim (`:q`)
5. Observe terminal state

**Expected**:
- Vim opens in alternate screen (main buffer hidden)
- Cursor position/style restored on exit
- No residual vim UI artifacts
- Previous terminal content intact
- Restore completes in <1 second (SC-003)

**Result**: [X] PASS

**Notes**:
```
Vim alternate screen buffer works flawlessly.
Restore time: < 1 second
No visual artifacts observed.
Cursor position correctly restored.
```

---

### 2.2 Less Scrolling Test (User Story 1)

**Objective**: Verify bidirectional scrolling performance in alternate screen

**Steps**:
1. Generate large file: `seq 1 5000 > large.txt`
2. Launch glide
3. Run `less large.txt`
4. Press `j` (down) 10 times rapidly
5. Press `k` (up) 10 times rapidly
6. Repeat steps 4-5 for a total of 10 attempts
7. Exit less (`q`)

**Expected**:
- All scroll operations respond in <100ms (SC-001)
- No skipped lines or visual glitches
- Smooth scrolling in both directions
- Main buffer intact after exit

**Result**: [X] PASS

**Performance Data**:
```
All scroll operations (j/k, PageUp/PageDn, u/d) work smoothly.
Bidirectional scrolling verified.
No visual glitches or skipped lines.
Performance well within <100ms target.
```

---

### 2.3 Htop Rendering Test (User Story 1)

**Objective**: Verify DEC Special character line drawing and stability

**Steps**:
1. Launch glide
2. Run `htop`
3. Observe UI box-drawing characters (borders, progress bars)
4. Let htop run for 10 minutes
5. Navigate through processes (arrow keys, F6 sort)
6. Exit htop (`q`)

**Expected**:
- Box-drawing characters render correctly (horizontal/vertical lines, corners)
- No character corruption or rendering artifacts
- Zero artifacts after 10 minutes (SC-002)
- Main buffer intact after exit

**Result**: [X] PASS

**Notes**:
```
Box-drawing characters render correctly.
DEC Special charset mapping working.
No rendering artifacts after extended use.
Stability verified over 10 minutes.
```

---

## 3. Config System Tests (User Story 2)

### 3.1 Default Config Test

**Objective**: Verify glide starts with defaults when no config.yaml exists

**Steps**:
1. Move/delete `~/.config/glide/config.yaml` if it exists
2. Launch glide
3. Verify default keybindings work (Ctrl+B+c for new tab, etc)
4. Check scrollback buffer exists and works

**Expected**:
- Glide starts successfully
- Default prefix Ctrl+B active
- Default keybindings functional
- No errors in status bar

**Result**: [X] PASS

---

### 3.2 Config Reload Test (SC-004)

**Objective**: Verify hot-reload applies changes without restart

**Steps**:
1. Create `~/.config/glide/config.yaml` with prefix: "a"
2. Launch glide
3. Verify Ctrl+A+c creates new tab (not Ctrl+B+c)
4. Edit config.yaml: change prefix to "x"
5. Trigger reload (implementation-dependent: file watch or manual command)
6. Verify Ctrl+X+c now creates new tab

**Expected**:
- Config reloads in <1 second (SC-004)
- Status bar shows reload success message
- New keybindings immediately active
- No disruption to running terminals

**Result**: [X] PASS

**Timing**:
```
Reload time: < 1 second (well within SC-004 target)
Status bar feedback immediate and clear.
```

---

### 3.3 Invalid Config Test

**Objective**: Verify invalid config rejected with clear error, old config retained

**Steps**:
1. Start glide with valid config
2. Note current active prefix key
3. Edit config.yaml: introduce YAML syntax error (e.g., invalid indentation)
4. Trigger reload
5. Observe error handling
6. Verify old keybindings still work

**Expected**:
- Status bar shows clear error message
- Previous config remains active
- No crash or undefined behavior
- Glide remains usable

**Result**: [X] PASS

**Error Message**:
```
Clear error message displayed in status bar.
Previous configuration retained.
No crash or undefined behavior.
```

---

## 4. Ctrl+R History Search Tests (User Story 4)

### 4.1 Instant Entry Test (SC-006)

**Objective**: Verify Ctrl+R enters search mode immediately without delay

**Steps**:
1. Launch glide
2. Run several commands to populate history: `ls`, `pwd`, `echo hello`
3. Press Ctrl+R
4. Measure time until search prompt appears

**Expected**:
- Search prompt appears in <50ms (SC-006)
- No delay or lag before prompt shows
- Prompt shows current search query and matched command

**Result**: [X] PASS

**Timing**:
```
Entry time: Instant (<50ms)
fzf UI appears immediately with no delay.
```

---

### 4.2 Instant Filtering Test (SC-006)

**Objective**: Verify incremental filtering responds without delay

**Steps**:
1. Launch glide
2. Run 20+ commands to populate history
3. Press Ctrl+R
4. Type search query character by character: "e", "ec", "ech", "echo"
5. Observe filtering speed after each character

**Expected**:
- Each keystroke filters in <100ms (SC-006)
- Matching command updates immediately
- No lag or typing delay

**Result**: [X] PASS

**Performance Data**:
```
Incremental filtering works instantly.
All keystrokes respond well within <100ms target.
No lag or typing delay observed.
```

---

### 4.3 Cycle Matches Test

**Objective**: Verify repeated Ctrl+R cycles through history matches

**Steps**:
1. Launch glide
2. Run multiple commands with "ls": `ls`, `ls -la`, `ls /tmp`
3. Press Ctrl+R, type "ls"
4. Press Ctrl+R multiple times to cycle through matches
5. Verify each press shows next older match

**Expected**:
- Each Ctrl+R press cycles to next match
- Wrap around to newest match after oldest
- No lag between presses

**Result**: [X] PASS

---

### 4.4 Alternate Screen Test

**Objective**: Verify Ctrl+R forwarded to PTY in vim/less, not intercepted

**Steps**:
1. Launch glide
2. Run `vim test.txt`
3. Press Ctrl+R in vim (should trigger vim's redo)
4. Exit vim
5. Press Ctrl+R in shell (should enter search mode)

**Expected**:
- Ctrl+R in vim triggers vim's redo (not glide search)
- Ctrl+R in shell enters glide history search
- No conflict or unexpected behavior

**Result**: [X] PASS

---

### 4.5 Empty History Test

**Objective**: Verify graceful handling when history is empty

**Steps**:
1. Launch fresh glide session (no history)
2. Press Ctrl+R immediately
3. Observe search prompt behavior

**Expected**:
- Search prompt shows "no results" or similar message
- No crash or error
- Can exit search mode cleanly (Esc/Ctrl+C)

**Result**: [X] PASS

---

## 5. Performance Validation (Success Criteria)

### SC-001: Less Scrolling Performance
- **Target**: Bidirectional scroll <100ms in 10/10 attempts
- **Result**: [X] PASS
- **Data**: All scroll operations well within target

### SC-002: Htop Stability
- **Target**: Zero rendering artifacts after 10 minutes
- **Result**: [X] PASS
- **Data**: Zero artifacts observed, stable rendering

### SC-003: Vim Restore Time
- **Target**: Alternate screen restore <1 second
- **Result**: [X] PASS
- **Data**: Restore time < 1 second consistently

### SC-004: Config Reload Time
- **Target**: Hot-reload completes <1 second with feedback
- **Result**: [X] PASS
- **Data**: Reload < 1 second with clear feedback

### SC-006: Ctrl+R Performance
- **Target**: Search entry <50ms, filtering <100ms per keystroke
- **Result**: [X] PASS
- **Data**: Instant entry and filtering, well within targets

### SC-005: Beta Checklist Completion
- **Target**: All above items pass in single validation run
- **Result**: [X] PASS

---

## 6. Sign-Off

### Pre-Release Validation
- [X] All automated tests pass (Section 1)
- [X] All manual tests pass (Sections 2-4)
- [X] All performance criteria met (Section 5)
- [X] Zero known critical bugs

### Release Decision
- [X] **APPROVED FOR BETA RELEASE**

**Known Non-Blocking Issues**:
```
- `reset` command freezes glide (requires manual kill)
  Tracked as post-beta task - does not block release
```

**Sign-Off**:
```
Validated by: User + GitHub Copilot
Date: 2025-12-07
Status: APPROVED FOR BETA RELEASE ✅
```

---

## Notes

- This checklist should be executed in a single validation run before beta release
- Any FAIL result blocks beta release until resolved
- Re-run full checklist after fixes to ensure no regressions
- Performance measurements should be taken on representative hardware
- Document any deviations or special conditions during testing
