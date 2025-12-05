package terminal

import (
	"sync"

	"github.com/gdamore/tcell/v2"
)

// Line represents a single line of terminal output.
type Line struct {
	Cells   []Cell
	Wrapped bool
}

// NewLine creates a new line with the given width.
func NewLine(width int) *Line {
	cells := make([]Cell, width)
	for i := range cells {
		cells[i] = EmptyCell()
	}
	return &Line{Cells: cells, Wrapped: false}
}

// Clear clears all cells in the line.
func (l *Line) Clear() {
	for i := range l.Cells {
		l.Cells[i].Clear()
	}
	l.Wrapped = false
}

// SetCell sets the cell at the given column.
func (l *Line) SetCell(col int, cell Cell) {
	if col >= 0 && col < len(l.Cells) {
		l.Cells[col] = cell
	}
}

// GetCell returns the cell at the given column.
func (l *Line) GetCell(col int) Cell {
	if col >= 0 && col < len(l.Cells) {
		return l.Cells[col]
	}
	return EmptyCell()
}

// Width returns the number of cells in the line.
func (l *Line) Width() int {
	return len(l.Cells)
}

// Resize adjusts the line to a new width.
func (l *Line) Resize(width int) {
	if width == len(l.Cells) {
		return
	}

	newCells := make([]Cell, width)
	copy(newCells, l.Cells)

	// Fill new cells with empty
	for i := len(l.Cells); i < width; i++ {
		newCells[i] = EmptyCell()
	}

	l.Cells = newCells
}

// String returns the line content as a string.
func (l *Line) String() string {
	runes := make([]rune, len(l.Cells))
	for i, cell := range l.Cells {
		runes[i] = cell.Rune
	}
	return string(runes)
}

// ScreenBuffer represents the visible terminal screen.
type ScreenBuffer struct {
	mu         sync.RWMutex
	lines      []*Line
	width      int
	height     int
	dirtyLines []bool
}

// NewScreenBuffer creates a new screen buffer.
func NewScreenBuffer(width, height int) *ScreenBuffer {
	lines := make([]*Line, height)
	dirtyLines := make([]bool, height)

	for i := range lines {
		lines[i] = NewLine(width)
		dirtyLines[i] = true
	}

	return &ScreenBuffer{
		lines:      lines,
		width:      width,
		height:     height,
		dirtyLines: dirtyLines,
	}
}

// Size returns the buffer dimensions.
func (b *ScreenBuffer) Size() (width, height int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.width, b.height
}

// SetCell sets a cell at the given position.
func (b *ScreenBuffer) SetCell(col, row int, r rune, style tcell.Style) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if row < 0 || row >= b.height || col < 0 || col >= b.width {
		return
	}

	b.lines[row].SetCell(col, NewCell(r, style))
	b.dirtyLines[row] = true
}

// GetCell returns the cell at the given position.
func (b *ScreenBuffer) GetCell(col, row int) Cell {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if row < 0 || row >= b.height || col < 0 || col >= b.width {
		return EmptyCell()
	}

	return b.lines[row].GetCell(col)
}

// GetLine returns a copy of the line at the given row.
func (b *ScreenBuffer) GetLine(row int) *Line {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if row < 0 || row >= b.height {
		return nil
	}

	// Return a copy
	line := NewLine(b.width)
	copy(line.Cells, b.lines[row].Cells)
	line.Wrapped = b.lines[row].Wrapped
	return line
}

// ClearLine clears the given row.
func (b *ScreenBuffer) ClearLine(row int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if row >= 0 && row < b.height {
		b.lines[row].Clear()
		b.dirtyLines[row] = true
	}
}

// Clear clears the entire buffer.
func (b *ScreenBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	for i := range b.lines {
		b.lines[i].Clear()
		b.dirtyLines[i] = true
	}
}

// ScrollUp scrolls the buffer up by n lines, returning the lines that scrolled off.
func (b *ScreenBuffer) ScrollUp(n int) []*Line {
	b.mu.Lock()
	defer b.mu.Unlock()

	if n <= 0 {
		return nil
	}
	if n > b.height {
		n = b.height
	}

	// Save lines that will scroll off
	scrolledOff := make([]*Line, n)
	for i := 0; i < n; i++ {
		scrolledOff[i] = b.lines[i]
	}

	// Shift lines up
	copy(b.lines, b.lines[n:])

	// Create new blank lines at the bottom
	for i := b.height - n; i < b.height; i++ {
		b.lines[i] = NewLine(b.width)
	}

	// Mark all lines as dirty
	for i := range b.dirtyLines {
		b.dirtyLines[i] = true
	}

	return scrolledOff
}

// ScrollDown scrolls the buffer down by n lines.
func (b *ScreenBuffer) ScrollDown(n int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if n <= 0 || n > b.height {
		return
	}

	// Shift lines down
	copy(b.lines[n:], b.lines[:b.height-n])

	// Create new blank lines at the top
	for i := 0; i < n; i++ {
		b.lines[i] = NewLine(b.width)
	}

	// Mark all lines as dirty
	for i := range b.dirtyLines {
		b.dirtyLines[i] = true
	}
}

// Resize resizes the buffer to new dimensions.
func (b *ScreenBuffer) Resize(width, height int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if width <= 0 || height <= 0 {
		return
	}

	// Resize existing lines
	for _, line := range b.lines {
		line.Resize(width)
	}

	// Add or remove lines for height change
	if height > b.height {
		for i := b.height; i < height; i++ {
			b.lines = append(b.lines, NewLine(width))
		}
	} else if height < b.height {
		b.lines = b.lines[:height]
	}

	// Resize dirty tracking
	newDirty := make([]bool, height)
	copy(newDirty, b.dirtyLines)
	for i := len(b.dirtyLines); i < height; i++ {
		newDirty[i] = true
	}
	b.dirtyLines = newDirty

	b.width = width
	b.height = height
}

// IsDirty returns true if the line at the given row needs redrawing.
func (b *ScreenBuffer) IsDirty(row int) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if row >= 0 && row < len(b.dirtyLines) {
		return b.dirtyLines[row]
	}
	return false
}

// ClearDirty marks all lines as clean.
func (b *ScreenBuffer) ClearDirty() {
	b.mu.Lock()
	defer b.mu.Unlock()

	for i := range b.dirtyLines {
		b.dirtyLines[i] = false
	}
}

// MarkAllDirty marks all lines as needing redraw.
func (b *ScreenBuffer) MarkAllDirty() {
	b.mu.Lock()
	defer b.mu.Unlock()

	for i := range b.dirtyLines {
		b.dirtyLines[i] = true
	}
}

// ScrollbackBuffer is a ring buffer for terminal history.
type ScrollbackBuffer struct {
	mu       sync.RWMutex
	lines    []*Line
	head     int
	count    int
	capacity int
}

// NewScrollbackBuffer creates a new scrollback buffer.
func NewScrollbackBuffer(capacity int) *ScrollbackBuffer {
	if capacity <= 0 {
		capacity = 10000
	}

	return &ScrollbackBuffer{
		lines:    make([]*Line, capacity),
		capacity: capacity,
	}
}

// Append adds a line to the scrollback buffer.
func (b *ScrollbackBuffer) Append(line *Line) {
	b.mu.Lock()
	defer b.mu.Unlock()

	idx := (b.head + b.count) % b.capacity
	b.lines[idx] = line

	if b.count < b.capacity {
		b.count++
	} else {
		b.head = (b.head + 1) % b.capacity
	}
}

// AppendLines adds multiple lines to the scrollback buffer.
func (b *ScrollbackBuffer) AppendLines(lines []*Line) {
	for _, line := range lines {
		b.Append(line)
	}
}

// Get returns the line at the given index (0 = oldest).
func (b *ScrollbackBuffer) Get(idx int) *Line {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if idx < 0 || idx >= b.count {
		return nil
	}

	actualIdx := (b.head + idx) % b.capacity
	return b.lines[actualIdx]
}

// Count returns the number of lines in the buffer.
func (b *ScrollbackBuffer) Count() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.count
}

// Capacity returns the maximum capacity.
func (b *ScrollbackBuffer) Capacity() int {
	return b.capacity
}

// Clear removes all lines from the buffer.
func (b *ScrollbackBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.lines = make([]*Line, b.capacity)
	b.head = 0
	b.count = 0
}

// GetRange returns a range of lines (from oldest to newest).
func (b *ScrollbackBuffer) GetRange(start, end int) []*Line {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if start < 0 {
		start = 0
	}
	if end > b.count {
		end = b.count
	}
	if start >= end {
		return nil
	}

	result := make([]*Line, end-start)
	for i := start; i < end; i++ {
		actualIdx := (b.head + i) % b.capacity
		result[i-start] = b.lines[actualIdx]
	}
	return result
}
