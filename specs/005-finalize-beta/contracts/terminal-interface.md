# Terminal Interface Contract

**Phase 1 Output** | **Date**: 2025-12-06

## Overview

This document defines the public interface contract for the Terminal component. These methods are called by the GUI layer and must maintain backward compatibility.

---

## Terminal Public Interface

### Package

`internal/terminal`

### Type: Terminal

Main terminal emulator instance managing buffer state, cursor, and ANSI parsing.

---

## Core Operations

### EnterAlternateScreen

**Signature**:
```go
func (t *Terminal) EnterAlternateScreen(saveCursor bool)
```

**Purpose**: Switch to alternate screen buffer (used by vim, less, htop).

**Parameters**:
- `saveCursor` (bool): If true, save current cursor position and style (mode 1049)

**Preconditions**:
- Terminal initialized with main and alternate buffers
- Lock must NOT be held by caller (method acquires lock internally)

**Postconditions**:
- `usingAltBuffer == true`
- `altBuffer` is cleared (all cells blank)
- `cursor` reset to (0, 0)
- `scrollOffset` reset to 0
- If `saveCursor == true`: `savedCursor` and `savedStyle` preserve prior state

**Side Effects**:
- Scrollback disabled (scroll operations become no-ops)
- Rendering switches to alternate buffer content

**Error Handling**:
- No error returned (idempotent - repeated calls ignored)

---

### LeaveAlternateScreen

**Signature**:
```go
func (t *Terminal) LeaveAlternateScreen(restoreCursor bool)
```

**Purpose**: Switch back to main screen buffer.

**Parameters**:
- `restoreCursor` (bool): If true, restore saved cursor position and style (mode 1049)

**Preconditions**:
- Terminal initialized
- Lock must NOT be held by caller

**Postconditions**:
- `usingAltBuffer == false`
- Rendering switches to main buffer content
- If `restoreCursor == true`: `cursor` and `cursorStyle` restored from saved state
- Scrollback re-enabled

**Side Effects**:
- Main buffer content (from before alternate screen) becomes visible
- Scrollback history accessible again

**Error Handling**:
- No error returned (idempotent - repeated calls ignored)

---

### ScrollUp

**Signature**:
```go
func (t *Terminal) ScrollUp(lines int)
```

**Purpose**: Scroll viewport up into scrollback history (user-initiated, not ANSI).

**Parameters**:
- `lines` (int): Number of lines to scroll up (positive integer)

**Preconditions**:
- `lines > 0`
- Lock must NOT be held by caller

**Postconditions**:
- `scrollOffset` increased by `lines` (capped at scrollback count)
- Viewport shows older content from scrollback

**Side Effects**:
- Rendering updates to show scrollback lines
- Status bar may update scroll indicator

**Error Handling**:
- No error returned
- Silently no-op if `usingAltBuffer == true` (scrollback disabled)
- Clamps `scrollOffset` to available scrollback lines

---

### ScrollDown

**Signature**:
```go
func (t *Terminal) ScrollDown(lines int)
```

**Purpose**: Scroll viewport down toward current screen (user-initiated).

**Parameters**:
- `lines` (int): Number of lines to scroll down (positive integer)

**Preconditions**:
- `lines > 0`
- Lock must NOT be held by caller

**Postconditions**:
- `scrollOffset` decreased by `lines` (minimum 0)
- Viewport shows newer content

**Side Effects**:
- Rendering updates to show current screen
- Status bar scroll indicator updates

**Error Handling**:
- No error returned
- Silently no-op if `usingAltBuffer == true`
- Clamps `scrollOffset` to 0 (cannot scroll past current screen)

---

### GetLine

**Signature**:
```go
func (t *Terminal) GetLine(row int) *Line
```

**Purpose**: Retrieve line at given viewport row, accounting for scrollback.

**Parameters**:
- `row` (int): Row index (0-based, 0 = top of viewport)

**Preconditions**:
- `row ∈ [0, height-1]`
- Caller must NOT hold write lock (method acquires read lock)

**Postconditions**:
- Returns line from active buffer (main or alternate)
- If `scrollOffset > 0` and main buffer: returns line from scrollback + screen mix

**Return Value**:
- `*Line`: Pointer to Line at row (may be nil if invalid row)

**Side Effects**: None (read-only)

**Error Handling**:
- Returns nil if row out of bounds (no panic)

---

### InAlternateScreen

**Signature**:
```go
func (t *Terminal) InAlternateScreen() bool
```

**Purpose**: Query whether alternate screen buffer is active.

**Parameters**: None

**Preconditions**: None

**Postconditions**: None (read-only)

**Return Value**:
- `bool`: True if alternate screen active, false otherwise

**Side Effects**: None

**Error Handling**: None

---

### SetScrollRegion

**Signature**:
```go
func (t *Terminal) SetScrollRegion(top, bottom int)
```

**Purpose**: Set scroll region via DECSTBM (called by parser).

**Parameters**:
- `top` (int): Top row of region (0-based)
- `bottom` (int): Bottom row of region (0-based, inclusive)

**Preconditions**:
- Called from parser (internal use)
- Lock must be held by caller (internal method)

**Postconditions**:
- `scrollTop` set to `max(0, min(top, height-1))`
- `scrollBottom` set to `max(scrollTop, min(bottom, height-1))`
- If invalid (top > bottom), reset to full screen (0, height-1)

**Side Effects**:
- Subsequent scroll operations (SU/SD, insert/delete lines) only affect region

**Error Handling**:
- Invalid ranges clamped or reset to full screen (no error returned)

---

### Resize

**Signature**:
```go
func (t *Terminal) Resize(newWidth, newHeight int)
```

**Purpose**: Resize terminal and all buffers.

**Parameters**:
- `newWidth` (int): New width in columns (> 0)
- `newHeight` (int): New height in rows (> 0)

**Preconditions**:
- `newWidth > 0`
- `newHeight > 0`
- Lock must NOT be held by caller

**Postconditions**:
- `width = newWidth`, `height = newHeight`
- Main and alternate buffers resized (content reflowed or truncated)
- Scroll region reset to full screen (0, newHeight-1)
- Cursor clamped to new bounds

**Side Effects**:
- Rendering updates with new dimensions
- PTY size updated (if connected)

**Error Handling**:
- No error returned (assumes valid dimensions from GUI layer)

---

## Internal Methods (Not Public)

The following methods are internal and should NOT be called directly by GUI layer:

- `scrollRegionUp(n int) []*Line` - Called by parser for ANSI scroll up
- `scrollRegionDown(n int)` - Called by parser for ANSI scroll down
- `insertLines(n int)` - Called by parser for insert line (IL)
- `deleteLines(n int)` - Called by parser for delete line (DL)
- `appendScrollback(lines []*Line)` - Internal scrollback management

---

## Thread Safety

All public methods acquire locks internally. Callers must NOT hold locks when calling public methods.

**Lock Hierarchy**:
1. GUI lock (if any)
2. Terminal lock (`t.mu`)
3. Buffer locks (none - protected by Terminal lock)

**Concurrency Guarantees**:
- Public methods are thread-safe (single-writer, multiple-readers via RWMutex)
- Rendering can read buffer while parser writes (read lock only for rendering)

---

## Contract Invariants

1. **Buffer Isolation**: Main and alternate buffers never share line arrays
2. **Scrollback Purity**: Scrollback only fed by main buffer scroll operations (never alternate)
3. **Cursor Bounds**: Cursor always within `[0, height-1]` for active buffer
4. **Scroll Region**: `scrollTop ≤ scrollBottom ≤ height-1`
5. **Alternate Screen Scrollback**: `scrollOffset == 0` when `usingAltBuffer == true`

---

## Versioning

**Current Version**: v1.0 (Beta)

**Breaking Changes**:
- Method signature changes require major version bump
- New required parameters require major version bump
- Behavior changes to postconditions require major version bump

**Non-Breaking Changes**:
- New methods (additive)
- Optional parameters (with defaults)
- Performance improvements (same behavior)

---

## Example Usage

### Entering Alternate Screen (e.g., vim startup)

```go
// Parser receives CSI ?1049h
terminal.EnterAlternateScreen(true) // Save cursor + enter alt

// vim renders to alternate buffer (via Write())
// ... user edits file ...

// Parser receives CSI ?1049l
terminal.LeaveAlternateScreen(true) // Restore cursor + leave alt
// Main buffer content now visible again
```

### User Scrollback

```go
// User presses Shift+PageUp
terminal.ScrollUp(terminal.Height - 1) // Scroll up one page

// Renderer calls GetLine() for each row
for row := 0; row < terminal.Height; row++ {
    line := terminal.GetLine(row) // Returns line from scrollback
    renderLine(line)
}

// User presses Shift+PageDown
terminal.ScrollDown(terminal.Height - 1) // Scroll down one page
```

### Resize Handling

```go
// GUI receives SIGWINCH or window resize event
newWidth, newHeight := getNewSize()
terminal.Resize(newWidth, newHeight)
pty.SetSize(newWidth, newHeight) // Propagate to child process
```

---

## Testing Requirements

All public methods must have:
1. Unit tests with mocked dependencies
2. Thread-safety tests (concurrent calls)
3. Edge case tests (boundary conditions)
4. Integration tests (vim/less/htop workflows)

See `internal/terminal/terminal_test.go` for examples.

---

## References

1. Implementation: `internal/terminal/terminal.go`
2. Parser Integration: `internal/terminal/parser.go`
3. GUI Integration: `internal/gui/gui.go`
4. Feature Spec: `specs/005-finalize-beta/spec.md`
