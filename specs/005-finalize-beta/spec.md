# Feature Specification: Finalize Beta

**Feature Branch**: `001-finalize-beta`
**Created**: 2025-12-06
**Status**: Draft
**Input**: User description: "Finalize beta scope and planning"

## User Scenarios & Testing *(mandatory)*

<!--
  IMPORTANT: User stories should be PRIORITIZED as user journeys ordered by importance.
  Each user story/journey must be INDEPENDENTLY TESTABLE - meaning if you implement just ONE of them,
  you should still have a viable MVP (Minimum Viable Product) that delivers value.

  Assign priorities (P1, P2, P3, etc.) to each story, where P1 is the most critical.
  Think of each story as a standalone slice of functionality that can be:
  - Developed independently
  - Tested independently
  - Deployed independently
  - Demonstrated to users independently
-->

### User Story 1 - Terminal Transparency Parity (Priority: P1)

As a user, I want vim/less/htop to behave exactly like a native terminal so that scrolling, line drawing, and screen restore are flawless.

**Why this priority**: These workflows define beta usability; any visual or scrolling glitch blocks adoption.

**Independent Test**: Launch vim, less, and htop; verify bidirectional scroll, correct line-drawing, and clean exit/restore without artifacts.

**Acceptance Scenarios**:

1. **Given** less is open on paged content, **When** scrolling up and down, **Then** the viewport updates in both directions without smearing or missing lines.
2. **Given** htop is running, **When** viewing the UI, **Then** box-drawing characters render correctly (no broken glyphs) and refreshes stay stable.
3. **Given** vim or less runs in alternate screen, **When** exiting, **Then** the main buffer restores fully with prior content visible and cursor state intact.
4. **Given** alternate screen is active, **When** scrollback keys are used, **Then** scrollback remains disabled (no mixing with main buffer history).

---

### User Story 2 - Reliable Config & Hot-Reload (Priority: P1)

As a user, I want keybindings/config to load and hot-reload consistently so that defaults and overrides match what the UI executes.

**Why this priority**: Beta requires trust that config drives behavior; drift between file and runtime blocks confident use.

**Independent Test**: Start with defaults, edit keybindings (e.g., prefix, direct bindings), trigger reload, and confirm actions update without restart or errors.

**Acceptance Scenarios**:

1. **Given** default config, **When** glide starts without config.yaml, **Then** defaults are active (prefix, chord, direct bindings) and match documented values.
2. **Given** a custom config with changed prefix/bindings, **When** pressing reload (Ctrl+B,R), **Then** new bindings apply immediately and status bar reports success or clear error.
3. **Given** an invalid config, **When** reloading, **Then** Glide surfaces a validation error message and retains the prior working configuration.

---

### User Story 3 - Beta Readiness Gate (Priority: P2)

As a maintainer, I want a clear beta acceptance gate so that we can declare beta when specific manual and integration checks pass.

**Why this priority**: Avoid scope creep and ensure a repeatable go/no-go checklist.

**Independent Test**: Run the beta acceptance checklist (manual app runs + go test ./...) and confirm all items pass.

**Acceptance Scenarios**:

1. **Given** the beta checklist, **When** running vim/less/htop flows and `go test ./...`, **Then** all items pass without regressions.
2. **Given** a regression is found, **When** logging it, **Then** it is tracked against this beta spec before sign-off.

---

### User Story 4 - Instant History Search (Ctrl+R) (Priority: P1)

As a user, I want Ctrl+R to immediately trigger the shell's native reverse history search without any delay so that I can find and reuse previous commands instantly with my existing muscle memory.

**Why this priority**: Ctrl+R is a fundamental shell workflow; any delay (even 100-500ms from chord timeout) breaks muscle memory and frustrates daily use. The shell already implements history search perfectly - we just need to get out of its way.

**Independent Test**: Press Ctrl+R in glide terminal, verify instant entry into shell's `(reverse-i-search)` prompt with zero perceptible delay.

**Acceptance Scenarios**:

1. **Given** terminal with command history (bash/zsh), **When** pressing Ctrl+R, **Then** shell's native `(reverse-i-search):` prompt appears immediately (<10ms, no chord timeout delay).
2. **Given** search mode active, **When** typing characters, **Then** shell's native filtering works instantly (handled by shell, not glide).
3. **Given** search results shown, **When** pressing Ctrl+R again, **Then** shell cycles to next matching command (native behavior).
4. **Given** search mode active, **When** pressing Enter, **Then** shell executes selected command (native behavior).
5. **Given** search mode active, **When** pressing Esc or Ctrl+C, **Then** shell exits search mode without executing (native behavior).
6. **Given** Ctrl+R pressed in alternate screen (vim), **When** vim is active, **Then** Ctrl+R is forwarded to vim, not intercepted by glide.

**Implementation Note**: Ctrl+R must bypass the chord handler entirely to avoid the 500ms timeout delay. It should be forwarded directly to the PTY before any chord processing.

---

### Edge Cases

- Scroll region set via DECSTBM with small windows (e.g., bottom-top < 5) still scrolls correctly and restores.
- Alternate screen with bracketed paste enabled/disabled does not leak scrollback or corrupt display.
- Rapid resize during vim/less/htop sessions keeps buffers aligned (no stale rows/columns).
- Large output in less (thousands of lines) maintains smooth bidirectional scroll.
- Config reload while an app is in alternate screen does not change cursor/scroll state unexpectedly.
- Ctrl+R with empty history shows appropriate message (no results).
- Ctrl+R in alternate screen (vim/less) should be handled by child process, not intercepted by Glide.
- Rapid Ctrl+R presses cycle through matches without lag or skipped results.

## Requirements *(mandatory)*

<!--
  ACTION REQUIRED: The content in this section represents placeholders.
  Fill them out with the right functional requirements.
-->

### Functional Requirements

- **FR-001**: Less MUST support smooth bidirectional scrolling (SU/SD, PgUp/PgDn, arrow keys) without visual corruption.
- **FR-002**: Alternate screen programs (vim, less) MUST restore the main buffer content and cursor state on exit.
- **FR-003**: Curses apps (htop) MUST render line-drawing characters correctly using DEC Special mappings.
- **FR-004**: Scrollback MUST remain disabled in alternate screen; scrolling there must not mix with main scrollback history.
- **FR-005**: DECSTBM scroll regions MUST be honored for insert/delete lines and scroll up/down within the region.
- **FR-006**: Default keybindings MUST load when no config is present and match documented defaults.
- **FR-007**: Hot-reload MUST apply updated keybindings/prefix and surface clear success/error status without restarting.
- **FR-008**: Invalid config reload MUST leave the previous working config active and display a validation error message.
- **FR-009**: Beta acceptance checklist MUST be runnable end-to-end (manual app checks + `go test ./...`) to green-light release.
- **FR-010**: Ctrl+R MUST enter reverse history search mode immediately (<50ms) with visible search prompt.
- **FR-011**: History search MUST filter results instantly (<100ms per keystroke) as user types search query.
- **FR-012**: Ctrl+R in search mode MUST cycle to next matching history entry without delay.
- **FR-013**: Glide MUST NOT intercept Ctrl+R when child process is in alternate screen (vim/less/htop).

### Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Less scrolls up/down 10/10 attempts without visual glitches on a 5k-line file in a 80x24 window.
- **SC-002**: htop renders box-drawing characters correctly for 10 minutes of runtime with zero render artifacts.
- **SC-003**: Exiting vim/less restores the previous main buffer within 1s with no residual alt-screen content.
- **SC-004**: Config reload (Ctrl+B,R) applies new prefix/bindings and surfaces success/error in the status bar in under 1s.
- **SC-005**: Beta checklist (manual vim/less/htop + `go test ./...`) passes in a single run without retries.
- **SC-006**: Ctrl+R enters search mode in <50ms and filters 100-entry history in <100ms per keystroke.
