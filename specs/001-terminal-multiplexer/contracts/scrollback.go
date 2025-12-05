package contracts

import "time"

// Scrollback Interfaces
// =====================

// Line represents a single line of terminal output.
type Line struct {
	Content   string
	Timestamp time.Time
}

// ScrollbackBuffer stores terminal output history.
type ScrollbackBuffer interface {
	// Append adds a new line to the buffer.
	Append(line Line)

	// GetRange returns lines in the specified range.
	// Returns lines from start (inclusive) to end (exclusive).
	GetRange(start, end int) []Line

	// Len returns the current number of lines.
	Len() int

	// Capacity returns the maximum buffer size.
	Capacity() int

	// Clear removes all lines from the buffer.
	Clear()
}

// Viewport represents the visible portion of a scrollback buffer.
type Viewport interface {
	// TopLine returns the index of the first visible line.
	TopLine() int

	// SetTopLine sets the first visible line.
	SetTopLine(line int)

	// Height returns the number of visible lines.
	Height() int

	// SetHeight sets the viewport height.
	SetHeight(height int)

	// ScrollOffset returns lines scrolled from bottom.
	ScrollOffset() int

	// AtBottom returns whether viewing the latest output.
	AtBottom() bool

	// ScrollUp scrolls the viewport up by n lines.
	ScrollUp(n int)

	// ScrollDown scrolls the viewport down by n lines.
	ScrollDown(n int)

	// JumpToBottom scrolls to the latest output.
	JumpToBottom()
}

// Selection Interfaces
// ====================

// SelectionMode defines the type of text selection.
type SelectionMode int

const (
	SelectionModeLine SelectionMode = iota
	SelectionModeRect
)

// Position represents a location in the scrollback buffer.
type Position struct {
	Line   int
	Column int
}

// Selection represents a text selection.
type Selection interface {
	// Start returns the selection start position.
	Start() Position

	// End returns the selection end position.
	End() Position

	// SetStart sets the selection start.
	SetStart(pos Position)

	// SetEnd sets the selection end.
	SetEnd(pos Position)

	// Mode returns the selection mode.
	Mode() SelectionMode

	// SetMode sets the selection mode.
	SetMode(mode SelectionMode)

	// Active returns whether selection is in progress.
	Active() bool

	// SetActive sets the selection state.
	SetActive(active bool)

	// GetSelectedText returns the selected text from the buffer.
	GetSelectedText(buffer ScrollbackBuffer) string

	// Clear removes the selection.
	Clear()
}
