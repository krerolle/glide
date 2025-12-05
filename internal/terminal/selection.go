package terminal

import (
	"sync"
)

// SelectionType indicates the type of text selection.
type SelectionType int

const (
	SelectionCharacter SelectionType = iota
	SelectionWord
	SelectionLine
)

// Selection represents a text selection for copy operations.
type Selection struct {
	mu     sync.RWMutex
	Start  Position
	End    Position
	Active bool
	Type   SelectionType
}

// NewSelection creates a new selection.
func NewSelection() *Selection {
	return &Selection{}
}

// Clear clears the selection.
func (s *Selection) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Active = false
	s.Start = Position{}
	s.End = Position{}
}

// IsActive returns true if there is an active selection.
func (s *Selection) IsActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Active
}

// OnMouseDown starts a character selection at the given position.
func (s *Selection) OnMouseDown(pos Position) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Start = pos
	s.End = pos
	s.Active = true
	s.Type = SelectionCharacter
}

// OnMouseDrag extends the selection to the given position.
func (s *Selection) OnMouseDrag(pos Position) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.Active {
		return
	}
	s.End = pos
}

// OnMouseUp finalizes the selection.
func (s *Selection) OnMouseUp() {
	// Selection remains active until cleared or new selection started
}

// OnDoubleClick starts a word selection at the given position.
func (s *Selection) OnDoubleClick(pos Position, getLine func(row int) *Line) {
	s.mu.Lock()
	defer s.mu.Unlock()

	line := getLine(pos.Row)
	if line == nil {
		return
	}

	// Find word boundaries
	start, end := findWordBoundaries(line.Cells, pos.Col)

	s.Start = Position{Row: pos.Row, Col: start}
	s.End = Position{Row: pos.Row, Col: end}
	s.Active = true
	s.Type = SelectionWord
}

// OnTripleClick selects the entire line.
func (s *Selection) OnTripleClick(pos Position, lineWidth int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Start = Position{Row: pos.Row, Col: 0}
	s.End = Position{Row: pos.Row, Col: lineWidth - 1}
	s.Active = true
	s.Type = SelectionLine
}

// GetBounds returns the selection bounds in normalized order (start before end).
func (s *Selection) GetBounds() (start, end Position) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	start, end = s.Start, s.End

	// Normalize: ensure start is before end
	if start.Row > end.Row || (start.Row == end.Row && start.Col > end.Col) {
		start, end = end, start
	}

	return start, end
}

// Contains returns true if the given position is within the selection.
func (s *Selection) Contains(pos Position) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.Active {
		return false
	}

	start, end := s.Start, s.End
	// Normalize
	if start.Row > end.Row || (start.Row == end.Row && start.Col > end.Col) {
		start, end = end, start
	}

	if pos.Row < start.Row || pos.Row > end.Row {
		return false
	}

	if pos.Row == start.Row && pos.Row == end.Row {
		return pos.Col >= start.Col && pos.Col <= end.Col
	}

	if pos.Row == start.Row {
		return pos.Col >= start.Col
	}

	if pos.Row == end.Row {
		return pos.Col <= end.Col
	}

	return true
}

// GetSelectedText returns the selected text from the terminal.
func (s *Selection) GetSelectedText(getLine func(row int) *Line, width int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.Active {
		return ""
	}

	start, end := s.Start, s.End
	// Normalize
	if start.Row > end.Row || (start.Row == end.Row && start.Col > end.Col) {
		start, end = end, start
	}

	var result []rune

	for row := start.Row; row <= end.Row; row++ {
		line := getLine(row)
		if line == nil {
			continue
		}

		startCol := 0
		endCol := len(line.Cells) - 1

		if row == start.Row {
			startCol = start.Col
		}
		if row == end.Row {
			endCol = end.Col
		}

		for col := startCol; col <= endCol && col < len(line.Cells); col++ {
			result = append(result, line.Cells[col].Rune)
		}

		// Add newline between lines, but not after the last line
		if row < end.Row && !line.Wrapped {
			result = append(result, '\n')
		}
	}

	return trimTrailingSpaces(string(result))
}

// findWordBoundaries finds the start and end column of the word at the given column.
// If on whitespace, selects contiguous whitespace.
func findWordBoundaries(cells []Cell, col int) (start, end int) {
	if col < 0 || col >= len(cells) {
		return col, col
	}

	// Check if we're on a word character
	isWordChar := func(c Cell) bool {
		r := c.Rune
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-'
	}

	// Check if we're on whitespace
	isSpace := func(c Cell) bool {
		return c.Rune == ' ' || c.Rune == '\t' || c.Rune == 0
	}

	currentCell := cells[col]

	if isWordChar(currentCell) {
		// Find word boundaries
		start = col
		for start > 0 && isWordChar(cells[start-1]) {
			start--
		}
		end = col
		for end < len(cells)-1 && isWordChar(cells[end+1]) {
			end++
		}
		return start, end
	}

	if isSpace(currentCell) {
		// Find whitespace boundaries
		start = col
		for start > 0 && isSpace(cells[start-1]) {
			start--
		}
		end = col
		for end < len(cells)-1 && isSpace(cells[end+1]) {
			end++
		}
		return start, end
	}

	// Other character (punctuation): just select single character
	return col, col
}

// trimTrailingSpaces removes trailing spaces from each line.
func trimTrailingSpaces(s string) string {
	var result []rune
	var lineStart int
	runes := []rune(s)

	for i := 0; i <= len(runes); i++ {
		if i == len(runes) || runes[i] == '\n' {
			// Trim trailing spaces from this line
			lineEnd := i
			for lineEnd > lineStart && runes[lineEnd-1] == ' ' {
				lineEnd--
			}
			result = append(result, runes[lineStart:lineEnd]...)
			if i < len(runes) {
				result = append(result, '\n')
			}
			lineStart = i + 1
		}
	}

	return string(result)
}
