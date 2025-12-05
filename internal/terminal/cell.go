package terminal

import (
	"github.com/gdamore/tcell/v2"
)

// Cell represents a single character cell with styling.
type Cell struct {
	Rune  rune
	Style tcell.Style
}

// NewCell creates a new cell with the given rune and style.
func NewCell(r rune, style tcell.Style) Cell {
	return Cell{Rune: r, Style: style}
}

// Empty returns an empty cell with default styling.
func EmptyCell() Cell {
	return Cell{Rune: ' ', Style: tcell.StyleDefault}
}

// Clear resets the cell to empty.
func (c *Cell) Clear() {
	c.Rune = ' '
	c.Style = tcell.StyleDefault
}

// Set updates the cell with new values.
func (c *Cell) Set(r rune, style tcell.Style) {
	c.Rune = r
	c.Style = style
}

// IsEmpty returns true if the cell is empty (space with default style).
func (c *Cell) IsEmpty() bool {
	return c.Rune == ' ' && c.Style == tcell.StyleDefault
}
