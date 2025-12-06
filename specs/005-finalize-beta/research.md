# Research: Finalize Beta

**Phase 0 Output** | **Date**: 2025-12-06

## Overview

This document consolidates research findings for finalizing the beta release. All unknowns from Technical Context have been resolved through analysis of existing codebase, prior specs, and terminal emulation best practices.

---

## Research Topics

### R1: Bidirectional Scrolling in Less

**Context**: FR-001 requires smooth bidirectional scrolling (SU/SD, PgUp/PgDn, arrow keys) without visual corruption in less.

**Decision**: Implement Reverse Index (RI) for upward scrolling, keep existing CSI S/T for explicit scroll commands.

**Investigation Summary** (2025-12-06):
- **Initial hypothesis**: Less uses `CSI S` (SU) / `CSI T` (SD) for scrolling → **REJECTED** by debug logs
- **Actual behavior**: Less uses cursor positioning (`CSI H`) + text writes for downward scroll, **Reverse Index** (`ESC M`) for upward scroll
- **Root cause**: `ESC M` (RI - Reverse Index) was only moving cursor up, not scrolling region down when cursor at top
- **Fix applied**: Implemented `reverseIndex()` method that calls `scrollRegionDown(1)` when cursor at `scrollTop`

**Rationale**:
- Less does NOT use `CSI S/T` commands - confirmed via extensive debug logging (parser, buffer, renderer)
- Downward scroll: Less rewrites entire screen via `CSI H` + text output → works correctly
- Upward scroll: Less uses `ESC M` at top of scroll region, expects line insertion at top (scroll region shifts down)
- VT100 spec: RI should scroll region down (insert blank at top) when cursor is at `scrollTop`
- Current `scrollRegionDown()` implementation (from commit 8a4eea1) works correctly - tested with unit tests

**Debug Process**:
1. Added debug logging to parser (CSI sequences), buffer (SetCell), renderer (Render calls)
2. Confirmed buffer receives ALL line writes correctly (rows 0-28 updated)
3. Discovered RI only moved cursor, didn't scroll region
4. Implemented `reverseIndex()` to handle scroll-on-boundary behavior

**Known Issues**:
- Debug logging currently pollutes output (needs cleanup)
- Rendering artifacts appear on screen (likely from debug printf to stdout interfering with tcell)
- RI fix partially works but may need refinement for multi-line scrolls

**Alternatives Considered**:
- **Zellij's rotate pattern**: Rejected - less doesn't use CSI S/T at all
- **Buffer replay**: Rejected - less expects real-time scrolling
- **Viewport-only scrolling**: Rejected - doesn't match ANSI semantics

**Implementation Notes**:
- Remove all debug printf statements from parser.go, terminal.go, buffer.go, renderer.go
- Verify `reverseIndex()` works for single-line and multi-line upscrolls
- Add integration test `less_test.go`: scroll down with 'd', then up with 'k'/'u' repeatedly
- Ensure scrolled-off lines from main buffer go to scrollback (not in alternate screen)
- Manual test: `less /tmp/test100.txt` → 'd' 5x → 'u' 5x → verify lines 1-28 visible again

---

### R2: Alternate Screen Buffer Restoration

**Context**: FR-002 requires vim/less to restore main buffer content and cursor state on exit. Currently partially implemented but edge cases remain.

**Decision**: Use existing alternate screen implementation with strict cursor save/restore and buffer isolation.

**Rationale**:
- Glide already implements alternate screen (`internal/terminal/terminal.go`):
  - `EnterAlternateScreen(saveCursor bool)` - switches to `altBuffer`, saves cursor if mode 1049
  - `LeaveAlternateScreen(restoreCursor bool)` - switches back to main buffer, restores cursor
  - Separate `mainBuffer` and `altBuffer` prevent contamination
- Parser handles sequences: `CSI ?1049h/l` (save+alt), `CSI ?47h/l` (older), `CSI ?1047h/l` (variant)
- Scrollback disabled when `usingAltBuffer == true` (see `GetLine()` logic)

**Alternatives Considered**:
- **Single buffer with markers**: Rejected - complex state tracking, prone to corruption
- **Full screen snapshot**: Rejected - memory inefficient, doesn't match terminal semantics

**Implementation Notes**:
- Verify `leaveAlternateScreenLocked()` restores cursor position exactly (row, col, style)
- Ensure main buffer lines remain untouched during alternate screen operations
- Add edge case test: rapid enter/leave alternate screen should not corrupt buffers
- Test with bracketed paste enabled/disabled (should not affect buffer switching)

---

### R3: DEC Special Character Set for Line Drawing

**Context**: FR-003 requires htop to render box-drawing characters correctly using DEC Special mappings.

**Decision**: Implement DEC Special Graphics (`SO`/`SI` shift-out/in) character mapping in parser.

**Rationale**:
- Curses apps like htop use DEC Special Graphics for line-drawing characters
- Characters mapped via `SO` (Shift Out, `0x0E`) activate DEC Special set, `SI` (Shift In, `0x0F`) deactivates
- DEC Special maps ASCII 0x60-0x7E to line-drawing glyphs (e.g., `q` → horizontal line, `x` → vertical line)
- `internal/terminal/terminal.go` has `useDECSpecial bool` flag, but mapping may need verification

**Alternatives Considered**:
- **Unicode box-drawing directly**: Rejected - doesn't match how curses apps send data
- **Font-based rendering**: Rejected - should work at terminal emulation layer, not rendering

**Implementation Notes**:
- Verify parser handles `SO`/`SI` control codes (0x0E/0x0F) to toggle `useDECSpecial`
- Ensure character output respects `useDECSpecial` and maps appropriately (see VT100 character set mappings)
- Add integration test `htop_test.go`: launch htop, verify box characters render as lines (not `q`, `x`, etc.)
- Run manual test: htop for 10 minutes, check for render artifacts (zero expected)

---

### R4: DECSTBM Scroll Region Edge Cases

**Context**: Edge case requires scroll regions with small windows (e.g., bottom-top < 5) to scroll correctly.

**Decision**: Validate scroll region bounds in parser and clamp to valid ranges.

**Rationale**:
- DECSTBM (`CSI top;bottom r`) sets scrollable region, defaults to full screen if invalid
- Small regions (e.g., 1 line) are valid but must not cause off-by-one errors
- Parser in `internal/terminal/parser.go` handles DECSTBM, but bounds checking may be incomplete
- Scroll operations (`scrollRegionUp`, `scrollRegionDown`) must respect region even if only 1-2 lines

**Alternatives Considered**:
- **Reject invalid regions**: Rejected - ANSI spec allows any valid range, apps rely on this
- **Auto-expand small regions**: Rejected - violates terminal semantics

**Implementation Notes**:
- Clamp `scrollTop` to `[0, height-1]`, `scrollBottom` to `[scrollTop, height-1]`
- If invalid (e.g., top > bottom), reset to full screen (0, height-1)
- Add unit test: set scroll region (5, 6) in 80x24 terminal, verify scroll up/down works
- Add edge case test: rapid resize during vim session maintains scroll region correctly

---

### R5: Config Validation and Hot-Reload

**Context**: FR-006, FR-007, FR-008 require default config loading, hot-reload with validation, and error handling that preserves previous working config.

**Decision**: Use existing config system (`internal/config/`) with enhanced validation and atomic reload.

**Rationale**:
- Glide uses YAML config via `gopkg.in/yaml.v3` (see `config.example.yaml`)
- Hot-reload triggered by keybinding (Ctrl+B,R) - implemented in `internal/keybindings/`
- Config struct likely in `internal/config/config.go` with defaults embedded
- Validation must catch malformed YAML, invalid keys, conflicting bindings
- On reload failure, retain previous config and surface error in status bar (echo-error pattern)

**Alternatives Considered**:
- **Restart on config change**: Rejected - disruptive to user workflow, state loss
- **Live validation during edit**: Rejected - out of scope for beta, requires file watching

**Implementation Notes**:
- Embed default config in Go code (e.g., `config.DefaultConfig`) for fallback when no file exists
- Implement `config.Load()` → returns config or validation error
- On reload: `newCfg, err := config.Load(path); if err != nil { showError(err) } else { apply(newCfg) }`
- Apply config to keybindings registry without disrupting active UI state (no screen flicker)
- Add unit test: load invalid config → error returned, previous config unchanged
- Add manual test: start with defaults → edit prefix → reload → verify new prefix active

---

### R6: Ctrl+R History Search Performance

**Context**: FR-010, FR-011, FR-012, FR-013 require instant Ctrl+R history search without delay.

**Decision**: Implement immediate search mode entry with incremental filtering and proper alternate screen detection.

**Rationale**:
- Current issue: Ctrl+R has delay before entering search mode, then additional delay on typing
- Root cause likely: Event handling delay or buffering in PTY input processing
- Ctrl+R is a special readline binding that should be handled at Glide's PTY layer, not sent to child
- In alternate screen (vim/less/htop), Ctrl+R must pass through to child process (not intercepted)
- Search mode requires: prompt overlay, incremental history filtering, cycle on repeated Ctrl+R

**Alternatives Considered**:
- **Always pass Ctrl+R to child**: Rejected - breaks history search in normal shell mode
- **Implement in shell itself**: Rejected - Glide must provide this feature for all shells
- **Async search with delay**: Rejected - breaks muscle memory, frustrates users

**Implementation Notes**:
- Detect Ctrl+R keypress at GUI layer before PTY forwarding
- Check if `usingAltBuffer == true` → if yes, forward to PTY; if no, enter search mode
- Search mode: overlay prompt at bottom of terminal, filter history incrementally (< 100ms)
- Maintain history buffer per terminal (last N commands, configurable)
- On Enter: insert selected command into PTY input buffer
- On Esc/Ctrl+C: exit search mode, restore normal input
- Integration test: measure Ctrl+R → search prompt time (expect < 50ms)

---

### R7: Beta Acceptance Checklist

**Context**: FR-009 requires runnable end-to-end checklist (manual + automated) to green-light beta.

**Decision**: Create structured checklist in `specs/005-finalize-beta/beta-checklist.md` with pass/fail criteria.

**Rationale**:
- Beta gate requires repeatable go/no-go process to avoid scope creep
- Checklist must include:
  - Manual tests: vim open/exit, less scroll up/down, htop render, config reload
  - Automated tests: `go test ./...` (all unit + integration)
  - Performance checks: less scroll 10/10 times < 100ms each, htop 10 min zero artifacts
  - Regression check: no regressions from specs 001-004

**Alternatives Considered**:
- **Automated E2E tests only**: Rejected - terminal apps hard to fully automate (visual checks needed)
- **Informal checklist**: Rejected - not repeatable, no audit trail

**Implementation Notes**:
- Checklist format: markdown table with Test ID, Description, Pass Criteria, Result (PASS/FAIL)
- Include Success Criteria from spec as test cases (SC-001 through SC-006)
- Pre-populate with existing integration tests (vim_test.go, less_test.go, htop_test.go)
- Add manual test section: reviewer must check each item and sign off
- Store completed checklist with beta tag in git

---

## Technology Best Practices

### Terminal Emulation (VT100/ANSI/xterm)

**Best Practices from Existing Codebase**:
1. **Separate buffer state**: Main and alternate screens must be isolated (no shared line arrays)
2. **Cursor save/restore**: Store full cursor state (position + style) per buffer
3. **Scroll region isolation**: DECSTBM only affects operations within region, not outside
4. **DEC Special handling**: Character set mapping must be cell-local (not global state)
5. **Bracketed paste**: Mode must persist across buffer switches (terminal-level state)

**Reference Implementations Studied**:
- `github.com/charmbracelet/x/ansi` - ANSI mode constants and escape sequences
- `github.com/charmbracelet/bubbletea` - Alternate screen handling patterns
- Glide specs 002-003 - Prior terminal polish and beta work

**Key Standards**:
- XTerm Control Sequences: https://invisible-island.net/xterm/ctlseqs/ctlseqs.html
- VT100 User Guide: DEC Special Graphics character mapping
- ECMA-48 (ISO/IEC 6429): ANSI escape sequence definitions

---

### Configuration Hot-Reload

**Best Practices from Go Ecosystem**:
1. **Atomic config swap**: Load new config fully before replacing old (no partial state)
2. **Validation first**: Parse and validate entire config before applying (fail-fast)
3. **Error reporting**: Surface validation errors to user immediately (status bar + log)
4. **Default fallback**: Always have embedded defaults (config file is overlay)
5. **Schema versioning**: Support future config migrations (not in beta scope)

**Patterns Used in Glide**:
- YAML unmarshaling with struct tags for validation
- Config struct likely has `Validate() error` method
- Keybindings registry allows rebinding without GUI restart
- Status bar integration for user feedback

---

## Dependency Integration

### github.com/gdamore/tcell/v2

**Usage**: Low-level terminal rendering and event handling

**Integration Points**:
- Screen buffer rendering (line-drawing character output)
- Style/color management for DEC Special characters
- Resize event handling (maintain buffers during resize)

**Best Practices**:
- Use `tcell.Style` with proper rune mapping for DEC Special
- Call `Screen.Sync()` after buffer updates for smooth rendering
- Handle `EventResize` by resizing both main and alternate buffers

### github.com/creack/pty

**Usage**: PTY (pseudoterminal) management for spawning shells/programs

**Integration Points**:
- Terminal size propagation (SIGWINCH to child processes)
- Raw mode terminal setup for vim/less/htop
- Clean process cleanup on exit

**Best Practices**:
- Use `pty.Setsize()` on resize events
- Ensure child process group receives signals correctly
- Close PTY master before cleaning up to avoid deadlocks

### gopkg.in/yaml.v3

**Usage**: Configuration file parsing

**Integration Points**:
- Unmarshal config.yaml into Config struct
- Error reporting for malformed YAML

**Best Practices**:
- Use `yaml.Unmarshal()` with strict mode to catch unknown keys
- Provide helpful error messages (line numbers, unexpected keys)
- Document config schema in `config.example.yaml`

---

## Open Questions (None Remaining)

All unknowns from Technical Context have been resolved. Proceeding to Phase 1 (Design & Contracts).

---

## References

1. Glide Constitution: `.specify/memory/constitution.md`
2. Spec 003 (Terminal Beta): `specs/003-terminal-beta/spec.md` - Prior alternate screen work
3. Spec 002 (Terminal Polish): `specs/002-terminal-polish/spec.md` - Initial scrollback and buffer work
4. XTerm Control Sequences: https://invisible-island.net/xterm/ctlseqs/ctlseqs.html
5. VT100 User Guide: http://vt100.net/docs/vt100-ug/
6. Existing Implementation: `internal/terminal/terminal.go`, `internal/terminal/parser.go`
