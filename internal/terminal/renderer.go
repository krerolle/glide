package terminal

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// Renderer handles rendering a terminal to a tcell screen.
type Renderer struct {
	screen tcell.Screen
}

// NewRenderer creates a new terminal renderer.
func NewRenderer(screen tcell.Screen) *Renderer {
	return &Renderer{screen: screen}
}

// Render draws the terminal content to the screen within the given bounds.
// x0, y0 is the top-left corner, x1, y1 is the bottom-right (exclusive).
func (r *Renderer) Render(t *Terminal, x0, y0, x1, y1 int, showCursor bool) {
	width := x1 - x0
	height := y1 - y0

	termWidth, termHeight := t.Size()

	for row := 0; row < height && row < termHeight; row++ {
		line := t.GetLine(row)
		if line == nil {
			continue
		}

		for col := 0; col < width && col < termWidth; col++ {
			cell := line.GetCell(col)
			style := cell.Style

			// Highlight if in selection
			// Selection uses screen coordinates (row/col as displayed)
			pos := Position{Row: row, Col: col}
			if t.Selection().Contains(pos) {
				style = style.Reverse(true)
			}

			r.screen.SetContent(x0+col, y0+row, cell.Rune, nil, style)
		}

		// Fill remaining columns with spaces
		for col := termWidth; col < width; col++ {
			r.screen.SetContent(x0+col, y0+row, ' ', nil, tcell.StyleDefault)
		}
	}

	// Fill remaining rows with empty lines
	for row := termHeight; row < height; row++ {
		for col := 0; col < width; col++ {
			r.screen.SetContent(x0+col, y0+row, ' ', nil, tcell.StyleDefault)
		}
	}

	// Draw cursor
	if showCursor && t.CursorVisible() {
		cursor := t.Cursor()
		if cursor.Col >= 0 && cursor.Col < width && cursor.Row >= 0 && cursor.Row < height {
			// Get current cell at cursor position
			cell := t.GetCell(cursor.Col, cursor.Row)
			// Draw cursor by reversing colors
			cursorStyle := cell.Style.Reverse(true)
			r.screen.SetContent(x0+cursor.Col, y0+cursor.Row, cell.Rune, nil, cursorStyle)
		}
	}
}

// RenderScrollIndicator draws a scroll position indicator in top-right corner.
// Format: "[current/total]" where current is lines scrolled up, total is scrollback count.
// Numbers are padded to fixed width so the indicator doesn't move during scrolling.
func (r *Renderer) RenderScrollIndicator(t *Terminal, x0, y0, x1, y1 int) {
	scrollbackCount := t.ScrollbackCount()
	if scrollbackCount == 0 {
		return
	}

	scrollOffset := t.ScrollOffset()
	if scrollOffset == 0 {
		return
	}

	// Calculate width needed for max number (scrollbackCount)
	maxWidth := len(fmt.Sprintf("%d", scrollbackCount))

	// Format with padding: "[  5/100]" instead of "[5/100]"
	indicator := fmt.Sprintf("[%*d/%d]", maxWidth, scrollOffset, scrollbackCount)

	// Draw in top-right corner
	startX := x1 - len(indicator)
	if startX < x0 {
		startX = x0
	}

	style := tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
	for i, ch := range indicator {
		if startX+i < x1 {
			r.screen.SetContent(startX+i, y0, ch, nil, style)
		}
	}
}

// ClearArea clears a rectangular area of the screen.
func (r *Renderer) ClearArea(x0, y0, x1, y1 int, style tcell.Style) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r.screen.SetContent(x, y, ' ', nil, style)
		}
	}
}
