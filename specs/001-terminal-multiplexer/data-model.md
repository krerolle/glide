# Data Model: Modern Terminal Multiplexer

**Feature**: 001-terminal-multiplexer
**Date**: 2025-12-05

## Core Entities

### Pane

A terminal session within a rectangular region of the screen.

| Field | Type | Description |
|-------|------|-------------|
| ID | string | Unique identifier (UUID) |
| PTY | *os.File | Pseudo-terminal file descriptor |
| Shell | *exec.Cmd | Shell process |
| Buffer | *ScrollbackBuffer | Terminal output history |
| Viewport | Viewport | Current visible region |
| CWD | string | Current working directory |
| Title | string | Pane title (from shell or user) |
| IsFocused | bool | Whether this pane has input focus |
| Mode | PaneMode | Current mode (Normal, Copy, etc.) |
| Selection | *Selection | Active text selection (if any) |

**States**: Active (shell running) → Exited (shell terminated) → Closed (removed)

**Relationships**:
- Belongs to one Layout (via LayoutNode)
- Has one ScrollbackBuffer
- Has one PTY connection

---

### Layout

Hierarchical arrangement of panes using a binary tree structure.

| Field | Type | Description |
|-------|------|-------------|
| Root | *LayoutNode | Root node of the layout tree |
| FocusedPane | *Pane | Currently focused pane |
| Bounds | Rectangle | Total available space |

---

### LayoutNode

A node in the layout binary tree.

| Field | Type | Description |
|-------|------|-------------|
| Type | NodeType | Leaf, HSplit, or VSplit |
| Ratio | float64 | Split position (0.0-1.0) |
| Parent | *LayoutNode | Parent node (nil for root) |
| Left | *LayoutNode | Left/Top child (for splits) |
| Right | *LayoutNode | Right/Bottom child (for splits) |
| Pane | *Pane | Associated pane (for Leaf only) |
| Bounds | Rectangle | Calculated screen bounds |

**NodeType Enum**:
- `Leaf` - Contains a single pane
- `HSplit` - Horizontal split (left/right children)
- `VSplit` - Vertical split (top/bottom children)

---

### ScrollbackBuffer

Ring buffer storing terminal output history.

| Field | Type | Description |
|-------|------|-------------|
| Lines | []Line | Pre-allocated line storage |
| Capacity | int | Maximum lines (configurable) |
| Head | int | Index of oldest line |
| Tail | int | Index of newest line |
| Count | int | Current number of lines |

---

### Line

A single line of terminal output.

| Field | Type | Description |
|-------|------|-------------|
| Content | string | Text content |
| Attributes | []CellAttr | Per-cell styling |
| Timestamp | time.Time | When line was added |

---

### Viewport

The visible portion of a scrollback buffer.

| Field | Type | Description |
|-------|------|-------------|
| TopLine | int | First visible line index |
| Height | int | Number of visible lines |
| ScrollOffset | int | Lines scrolled from bottom |
| AtBottom | bool | Whether viewing latest output |

---

### Selection

Text selection state for copy operations.

| Field | Type | Description |
|-------|------|-------------|
| Start | Position | Selection start (line, column) |
| End | Position | Selection end (line, column) |
| Mode | SelectionMode | Line or Rectangle |
| Active | bool | Whether selection is in progress |

**SelectionMode Enum**:
- `LineMode` - Selection follows text flow
- `RectMode` - Rectangular block selection

---

### Session

Named collection of panes with layout for save/restore.

| Field | Type | Description |
|-------|------|-------------|
| Name | string | Session identifier |
| CreatedAt | time.Time | Creation timestamp |
| UpdatedAt | time.Time | Last modification |
| LayoutData | LayoutSnapshot | Serializable layout state |
| AutoSave | bool | Whether to auto-save on exit |

---

### LayoutSnapshot

Serializable representation of layout for session persistence.

| Field | Type | Description |
|-------|------|-------------|
| Type | string | "leaf", "hsplit", or "vsplit" |
| Ratio | float64 | Split ratio (for splits) |
| CWD | string | Working directory (for leaf) |
| Left | *LayoutSnapshot | Left/top child |
| Right | *LayoutSnapshot | Right/bottom child |

---

### Keybinding

Mapping from key combination to action.

| Field | Type | Description |
|-------|------|-------------|
| Key | Key | Key combination |
| Mode | BindingMode | Context where binding is active |
| Action | string | Action identifier |
| Description | string | Human-readable description |

**BindingMode Enum**:
- `Normal` - Default input mode
- `Copy` - Selection/copy mode
- `Resize` - Pane resize mode
- `Global` - Active in all modes

---

### Configuration

User preferences and settings.

| Field | Type | Description |
|-------|------|-------------|
| General | GeneralConfig | General settings |
| Keybindings | KeybindingsConfig | Keybinding mappings |
| Colors | ColorsConfig | Color scheme |
| ActivePreset | string | Active keybinding preset |

---

### GeneralConfig

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| ScrollbackLines | int | 100000 | Max scrollback per pane |
| ScrollOffMargin | int | 2 | Context lines when scrolling |
| ScrollHeight | int | 3 | Lines per scroll wheel tick |
| ConfirmOnExit | bool | true | Confirm before closing last pane |
| Shell | string | $SHELL | Shell to spawn |
| SessionDir | string | ~/.local/share/glide | Session storage path |

---

## Entity Relationships

```
Session 1──* LayoutSnapshot
                    │
                    ▼
Layout 1────1 LayoutNode (root)
                    │
                    ├──* LayoutNode (children)
                    │
                    └──1 Pane (for Leaf nodes)
                            │
                            ├──1 ScrollbackBuffer
                            │       └──* Line
                            │
                            ├──1 Viewport
                            │
                            └──0..1 Selection

Configuration 1──1 GeneralConfig
             1──1 KeybindingsConfig ──* Keybinding
             1──1 ColorsConfig
```

## State Transitions

### Pane Lifecycle

```
[Created] ──spawn shell──▶ [Active] ──shell exits──▶ [Exited]
                               │                         │
                               │                         ▼
                               └──close command──▶ [Closed] ◀──respawn/close──┘
```

### Mode Transitions

```
[Normal] ◀──────────────────────────────────────────────┐
    │                                                   │
    ├──enter copy mode──▶ [Copy] ──copy/escape──────────┤
    │                                                   │
    └──enter resize mode──▶ [Resize] ──confirm/escape───┘
```

## Validation Rules

1. **Pane.ID**: Must be unique across all panes
2. **LayoutNode.Ratio**: Must be in range (0.0, 1.0) exclusive
3. **ScrollbackBuffer.Capacity**: Must be > 0, default 100000
4. **Viewport.TopLine**: Must be >= 0 and < Buffer.Count
5. **Selection.Start/End**: Must be valid positions within buffer
6. **Keybinding.Key**: Must not conflict within same Mode
7. **Configuration.ScrollOffMargin**: Must be >= 0
