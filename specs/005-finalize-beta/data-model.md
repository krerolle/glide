# Data Model: Finalize Beta

**Phase 1 Output** | **Date**: 2025-12-06

## Overview

This document defines the data structures and state models required for beta finalization. Focus is on terminal buffer state, config structure, and test checklist format.

---

## Core Entities

### Terminal State

**Description**: Represents the complete state of a terminal emulator instance, including main/alternate buffers, cursor, and scroll regions.

**Fields**:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `screen` | `*ScreenBuffer` | Not nil | Main terminal buffer (persistent, feeds scrollback) |
| `altBuffer` | `*ScreenBuffer` | Not nil | Alternate screen buffer (cleared on entry, no scrollback) |
| `usingAltBuffer` | `bool` | - | True when alternate screen is active (vim, less, htop) |
| `scrollback` | `*ScrollbackBuffer` | Not nil | Ring buffer for scrollback history (100k+ lines) |
| `cursor` | `Position` | Row ∈ [0, height-1], Col ∈ [0, width-1] | Current cursor position in active buffer |
| `savedCursor` | `Position` | Row ∈ [-∞, height-1], Col ∈ [0, width-1] | Saved cursor for main buffer (mode 1049) |
| `altSavedCursor` | `Position` | Row ∈ [0, height-1], Col ∈ [0, width-1] | Saved cursor for alternate buffer |
| `cursorStyle` | `tcell.Style` | - | Current text style (color, bold, underline) |
| `savedStyle` | `tcell.Style` | - | Saved style for main buffer |
| `scrollTop` | `int` | ∈ [0, height-1] | Top of scrolling region (DECSTBM) |
| `scrollBottom` | `int` | ∈ [scrollTop, height-1] | Bottom of scrolling region (DECSTBM) |
| `scrollOffset` | `int` | ≥ 0 | Lines scrolled up into scrollback (0 = viewing current screen) |
| `useDECSpecial` | `bool` | - | True when DEC Special Graphics (SO) active for line-drawing |
| `bracketedPaste` | `bool` | - | True when bracketed paste mode enabled |
| `width` | `int` | > 0 | Terminal width in columns |
| `height` | `int` | > 0 | Terminal height in rows |

**State Transitions**:
1. **Enter Alternate Screen** (`CSI ?1049h`):
   - `savedCursor = cursor` (if saveCursor=true)
   - `savedStyle = cursorStyle` (if saveCursor=true)
   - `usingAltBuffer = true`
   - `altBuffer.Clear()`
   - `cursor = {Row: 0, Col: 0}`
   - `scrollOffset = 0`

2. **Leave Alternate Screen** (`CSI ?1049l`):
   - `usingAltBuffer = false`
   - `cursor = savedCursor` (if restoreCursor=true)
   - `cursorStyle = savedStyle` (if restoreCursor=true)

3. **Scroll Region Up** (`CSI n S`):
   - Lines in `[scrollTop, scrollBottom]` shift up by n
   - Top n lines scrolled off → scrollback (if main buffer)
   - Bottom n lines filled with blanks

4. **DEC Special Toggle** (`SO`/`SI`):
   - `SO` (0x0E) → `useDECSpecial = true`
   - `SI` (0x0F) → `useDECSpecial = false`

**Invariants**:
- `scrollTop ≤ scrollBottom`
- `scrollOffset == 0` when `usingAltBuffer == true` (no scrollback in alt screen)
- `altBuffer` lines never feed into `scrollback`
- `cursor.Row` within `[0, height-1]` for active buffer
- `savedCursor.Row` may be negative (from scrollback) for main buffer

---

### ScreenBuffer

**Description**: 2D array of terminal cells with dirty tracking for efficient rendering.

**Fields**:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `lines` | `[]*Line` | Length == height | Array of terminal lines (row index → Line) |
| `dirtyLines` | `map[int]bool` | Keys ∈ [0, height-1] | Set of line indices modified since last render |
| `width` | `int` | > 0 | Buffer width in columns |
| `height` | `int` | > 0 | Buffer height in rows |

**Operations**:
- `Clear()`: Fill all lines with empty cells, mark all dirty
- `GetLine(row int) *Line`: Return line at row index (nil if out of bounds)
- `SetCell(row, col int, cell Cell)`: Update cell and mark line dirty
- `Resize(newWidth, newHeight int)`: Expand/shrink buffer, reflow content

---

### ScrollbackBuffer

**Description**: Ring buffer for main terminal's scrollback history.

**Fields**:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `lines` | `[]*Line` | Circular buffer | Ring buffer of scrolled-off lines |
| `capacity` | `int` | ≥ 1000 (default 100,000) | Max lines to retain |
| `start` | `int` | ∈ [0, capacity-1] | Index of oldest line in ring |
| `count` | `int` | ∈ [0, capacity] | Number of lines currently stored |

**Operations**:
- `Append(line *Line)`: Add line to end, evict oldest if at capacity
- `GetLine(offset int) *Line`: Get line at offset from newest (0 = newest)
- `Count() int`: Return number of lines available
- `Clear()`: Reset buffer to empty

**Invariants**:
- Lines appended only from main buffer scroll operations (not alternate screen)
- Newest line at index `(start + count - 1) % capacity`

---

### Configuration

**Description**: User configuration loaded from YAML, with defaults and validation.

**Fields**:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `prefix` | `string` | Non-empty, valid key (default: "Ctrl+B") | Prefix key for chord bindings |
| `keybindings` | `map[string]KeyBinding` | No conflicting bindings | Action → key sequence mappings |
| `scrollback_lines` | `int` | ≥ 1000 (default: 100,000) | Max scrollback buffer size |
| `scroll_off` | `int` | ≥ 0 (default: 3) | Lines to keep visible when scrolling near edge |
| `config_path` | `string` | Valid file path or "" | Path to config file (empty = use defaults) |

**Relationships**:
- `keybindings` entries reference actions defined in `internal/keybindings/actions.go`
- `prefix` key used for chord sequences (e.g., `Ctrl+B,C` = prefix + C)

**Validation Rules**:
1. `prefix` must be valid tcell key event string
2. `keybindings` keys must match registered action names
3. No two actions bound to same key sequence
4. `scrollback_lines` must fit in memory (cap at 1M lines)

**State Transitions**:
1. **Load Config**:
   - Parse YAML → Config struct
   - Validate all fields
   - If invalid → return error, do not apply
   - If valid → return Config

2. **Apply Config**:
   - Update keybindings registry
   - Resize scrollback buffer if `scrollback_lines` changed
   - No visual disruption (preserve active terminal state)

3. **Hot-Reload**:
   - Load new config
   - If error → show error in status bar, retain previous config
   - If success → apply config, show success message

---

### KeyBinding

**Description**: Maps an action to a key sequence.

**Fields**:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `action` | `string` | Registered action name | Action to trigger (e.g., "split_pane", "close_pane") |
| `key` | `string` | Valid tcell key string | Key sequence (e.g., "Ctrl+B,C", "Alt+Enter") |
| `mode` | `string` | "normal", "copy", "resize" | Context where binding is active |

**Relationships**:
- Action references handler in `internal/keybindings/actions.go`
- Mode references context in `internal/contexts/`

**Validation Rules**:
- Action must exist in action registry
- Key must be valid tcell event (parseable by tcell)
- Mode must be valid context name

---

### Beta Checklist Entry

**Description**: Single test case in beta acceptance checklist.

**Fields**:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `test_id` | `string` | Format: "SC-###" or "T###" | Unique test identifier (from spec or tasks) |
| `description` | `string` | Non-empty | Test objective (e.g., "Less scrolls 10/10 times") |
| `pass_criteria` | `string` | Non-empty | Success definition (e.g., "No visual glitches, <100ms each") |
| `result` | `enum` | "PASS", "FAIL", "SKIP" | Test outcome |
| `notes` | `string` | Optional | Failure details or skip reason |
| `test_type` | `enum` | "manual", "automated" | How test is executed |

**Relationships**:
- `test_id` with "SC-" prefix references Success Criteria from spec
- `test_id` with "T" prefix references task from tasks.md

**Validation Rules**:
- All "FAIL" results must have non-empty `notes`
- Automated tests must have `test_id` matching `go test` function name

---

## Data Relationships

```
Terminal State
├── screen (ScreenBuffer) ──┬──> lines ([]Line)
│                           └──> dirtyLines (map)
├── altBuffer (ScreenBuffer) ─> lines ([]Line)
├── scrollback (ScrollbackBuffer) ─> lines ([]Line, ring)
└── cursor, savedCursor (Position)

Configuration
├── keybindings (map) ──> KeyBinding[]
└── prefix (string)

Beta Checklist
└── entries (BetaChecklistEntry[])
```

---

## Validation Rules Summary

| Entity | Rules |
|--------|-------|
| Terminal State | scrollTop ≤ scrollBottom, scrollOffset == 0 when usingAltBuffer, cursor within [0, height-1] |
| ScreenBuffer | width > 0, height > 0, lines.length == height |
| ScrollbackBuffer | capacity ≥ 1000, count ≤ capacity, start < capacity |
| Configuration | prefix valid key, no keybinding conflicts, scrollback_lines ∈ [1000, 1M] |
| KeyBinding | action exists, key parseable, mode valid |
| Beta Checklist Entry | FAIL → notes non-empty, automated → test_id matches test function |

---

## Edge Cases

1. **Rapid Alternate Screen Toggle**:
   - Multiple Enter/Leave in quick succession should not corrupt buffers
   - Mitigation: Lock-protected state transitions, buffer isolation

2. **Scroll Region Smaller Than Viewport**:
   - E.g., DECSTBM sets region (5, 6) in 80x24 terminal
   - Mitigation: Clamp region to [0, height-1], operations only affect region rows

3. **Config Reload During Alternate Screen**:
   - User reloads config while vim is open
   - Mitigation: Config update does not affect terminal buffer state, only keybindings

4. **Scrollback at Max Capacity**:
   - Oldest lines evicted as new lines scroll off
   - Mitigation: Ring buffer wraps correctly, no memory overflow

5. **DEC Special Mid-Line**:
   - SO/SI toggled multiple times within a single line
   - Mitigation: Each cell stores character with useDECSpecial flag at time of write

---

## Performance Considerations

- **ScreenBuffer dirty tracking**: Only render changed lines (avoid full-screen redraw each frame)
- **ScrollbackBuffer ring**: O(1) append, O(1) access, bounded memory (100k lines ~10MB)
- **Config hot-reload**: Single atomic swap (no locking during rendering)
- **Alternate screen switch**: O(height) clear operation, acceptable for 24-200 row terminals

---

## References

1. Terminal State: `internal/terminal/terminal.go`
2. ScreenBuffer: `internal/terminal/buffer.go`
3. ScrollbackBuffer: `internal/terminal/buffer.go`
4. Configuration: `internal/config/config.go`, `config.example.yaml`
5. KeyBinding: `internal/keybindings/keybindings.go`
6. Feature Spec: `specs/005-finalize-beta/spec.md`
