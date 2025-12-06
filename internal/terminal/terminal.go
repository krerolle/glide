package terminal

import (
	"sync"

	"github.com/gdamore/tcell/v2"
)

// Terminal represents a VT100/ANSI terminal emulator.
type Terminal struct {
	mu         sync.RWMutex
	screen     *ScreenBuffer
	scrollback *ScrollbackBuffer
	cursor     Position
	selection  *Selection
	width      int
	height     int

	// ANSI state
	cursorStyle    tcell.Style
	savedCursor    Position
	savedStyle     tcell.Style
	scrollTop      int
	scrollBottom   int
	altBuffer      *ScreenBuffer
	usingAltBuffer bool

	// Alternate screen saved state
	altSavedCursor Position
	altSavedStyle  tcell.Style

	// Bracketed paste mode
	bracketedPaste bool

	// Scroll position for viewing scrollback
	scrollOffset int

	// Parser state
	parser *ANSIParser
}

// Position represents a position in terminal coordinates.
type Position struct {
	Row int // Row index (0-based, negative for scrollback)
	Col int // Column index (0-based)
}

// NewTerminal creates a new terminal with the given dimensions.
func NewTerminal(width, height int, scrollbackLines int) *Terminal {
	t := &Terminal{
		screen:       NewScreenBuffer(width, height),
		scrollback:   NewScrollbackBuffer(scrollbackLines),
		altBuffer:    NewScreenBuffer(width, height),
		cursor:       Position{Row: 0, Col: 0},
		selection:    NewSelection(),
		width:        width,
		height:       height,
		cursorStyle:  tcell.StyleDefault,
		scrollTop:    0,
		scrollBottom: height - 1,
	}
	t.parser = NewANSIParser(t)
	return t
}

// Size returns the terminal dimensions.
func (t *Terminal) Size() (width, height int) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.width, t.height
}

// Resize changes the terminal dimensions.
func (t *Terminal) Resize(width, height int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if width <= 0 || height <= 0 {
		return
	}

	t.width = width
	t.height = height
	t.screen.Resize(width, height)
	t.altBuffer.Resize(width, height)
	t.scrollBottom = height - 1

	// Clamp cursor position
	if t.cursor.Col >= width {
		t.cursor.Col = width - 1
	}
	if t.cursor.Row >= height {
		t.cursor.Row = height - 1
	}
}

// Write processes PTY output and updates the terminal state.
func (t *Terminal) Write(data []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Auto-scroll to bottom on new output
	t.scrollOffset = 0

	for _, b := range data {
		t.parser.ProcessByte(b)
	}

	return len(data), nil
}

// GetCell returns the cell at the given screen position.
// Uses the same scroll logic as GetLine.
func (t *Terminal) GetCell(col, row int) Cell {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Get the active buffer (main or alternate)
	activeBuffer := t.screen
	if t.usingAltBuffer {
		activeBuffer = t.altBuffer
	}

	// In alternate screen mode, no scrollback
	if t.usingAltBuffer {
		return activeBuffer.GetCell(col, row)
	}

	scrollbackCount := t.scrollback.Count()

	if t.scrollOffset == 0 {
		// Not scrolled: show current screen buffer
		return activeBuffer.GetCell(col, row)
	}

	// When scrolled: we show a mix of scrollback and screen buffer
	linesToShowFromScrollback := t.scrollOffset
	if linesToShowFromScrollback > scrollbackCount {
		linesToShowFromScrollback = scrollbackCount
	}

	if row < linesToShowFromScrollback {
		// This row should show scrollback content
		scrollbackIdx := scrollbackCount - t.scrollOffset + row
		if scrollbackIdx < 0 || scrollbackIdx >= scrollbackCount {
			return EmptyCell()
		}
		if line := t.scrollback.Get(scrollbackIdx); line != nil {
			return line.GetCell(col)
		}
		return EmptyCell()
	}

	// This row shows screen buffer content
	screenRow := row - linesToShowFromScrollback
	return activeBuffer.GetCell(col, screenRow)
}

// GetLine returns the line at the given screen row.
// When scrollOffset > 0, we're looking into scrollback history.
// scrollOffset represents how many lines we've scrolled up into scrollback.
func (t *Terminal) GetLine(row int) *Line {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Get the active buffer (main or alternate)
	activeBuffer := t.screen
	if t.usingAltBuffer {
		activeBuffer = t.altBuffer
	}

	// In alternate screen mode, no scrollback
	if t.usingAltBuffer {
		return activeBuffer.GetLine(row)
	}

	scrollbackCount := t.scrollback.Count()

	if t.scrollOffset == 0 {
		// Not scrolled: show current screen buffer
		return activeBuffer.GetLine(row)
	}

	// When scrolled: we show a mix of scrollback and screen buffer
	// scrollOffset lines from scrollback, then screen buffer

	// Calculate how many scrollback lines to show at the top
	linesToShowFromScrollback := t.scrollOffset
	if linesToShowFromScrollback > scrollbackCount {
		linesToShowFromScrollback = scrollbackCount
	}

	if row < linesToShowFromScrollback {
		// This row should show scrollback content
		// Start from (scrollbackCount - scrollOffset) and go forward
		scrollbackIdx := scrollbackCount - t.scrollOffset + row
		if scrollbackIdx < 0 {
			scrollbackIdx = 0
		}
		if scrollbackIdx >= scrollbackCount {
			return nil
		}
		return t.scrollback.Get(scrollbackIdx)
	}

	// This row shows screen buffer content
	// Adjust: row in screen = row - linesToShowFromScrollback
	screenRow := row - linesToShowFromScrollback
	return activeBuffer.GetLine(screenRow)
}

// Cursor returns the cursor position.
func (t *Terminal) Cursor() Position {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.cursor
}

// CursorVisible returns true if the cursor should be visible.
func (t *Terminal) CursorVisible() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	// Cursor is only visible when not scrolled up into scrollback
	return t.scrollOffset == 0
}

// Selection returns the current selection.
func (t *Terminal) Selection() *Selection {
	return t.selection
}

// ScrollUp scrolls the viewport up into scrollback.
func (t *Terminal) ScrollUp(lines int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	maxScroll := t.scrollback.Count()
	t.scrollOffset += lines
	if t.scrollOffset > maxScroll {
		t.scrollOffset = maxScroll
	}
}

// ScrollDown scrolls the viewport down toward current output.
func (t *Terminal) ScrollDown(lines int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.scrollOffset -= lines
	if t.scrollOffset < 0 {
		t.scrollOffset = 0
	}
}

// ScrollToBottom scrolls to the current output (no scrollback visible).
func (t *Terminal) ScrollToBottom() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.scrollOffset = 0
}

// ScrollToTop scrolls to the top of scrollback.
func (t *Terminal) ScrollToTop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.scrollOffset = t.scrollback.Count()
}

// ScrollOffset returns the current scroll offset.
func (t *Terminal) ScrollOffset() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.scrollOffset
}

// ScrollbackCount returns the number of lines in scrollback.
func (t *Terminal) ScrollbackCount() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.scrollback.Count()
}

// InAlternateScreen returns true if the terminal is using the alternate screen buffer.
func (t *Terminal) InAlternateScreen() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.usingAltBuffer
}

// EnterAlternateScreen switches to the alternate screen buffer.
// If saveCursor is true, the cursor position is saved before switching.
func (t *Terminal) EnterAlternateScreen(saveCursor bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.enterAlternateScreenLocked(saveCursor)
}

// enterAlternateScreenLocked is the internal version called with lock held.
func (t *Terminal) enterAlternateScreenLocked(saveCursor bool) {
	if t.usingAltBuffer {
		return // Already in alternate screen
	}

	// Save cursor if requested (mode 1049)
	if saveCursor {
		t.savedCursor = t.cursor
		t.savedStyle = t.cursorStyle
	}

	// Switch to alternate buffer
	t.usingAltBuffer = true
	t.altBuffer.Clear()

	// Reset cursor for alternate screen
	t.cursor = Position{Row: 0, Col: 0}

	// Disable scrollback in alternate mode
	t.scrollOffset = 0
}

// LeaveAlternateScreen switches back to the main screen buffer.
// If restoreCursor is true, the cursor position is restored.
func (t *Terminal) LeaveAlternateScreen(restoreCursor bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.leaveAlternateScreenLocked(restoreCursor)
}

// leaveAlternateScreenLocked is the internal version called with lock held.
func (t *Terminal) leaveAlternateScreenLocked(restoreCursor bool) {
	if !t.usingAltBuffer {
		return // Not in alternate screen
	}

	// Switch back to main buffer
	t.usingAltBuffer = false

	// Restore cursor if requested (mode 1049)
	if restoreCursor {
		t.cursor = t.savedCursor
		t.cursorStyle = t.savedStyle
	}
}

// SetBracketedPasteMode enables or disables bracketed paste mode.
func (t *Terminal) SetBracketedPasteMode(enabled bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.bracketedPaste = enabled
}

// setBracketedPasteModeLocked is the internal version called with lock held.
func (t *Terminal) setBracketedPasteModeLocked(enabled bool) {
	t.bracketedPaste = enabled
}

// BracketedPasteMode returns true if bracketed paste mode is enabled.
func (t *Terminal) BracketedPasteMode() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.bracketedPaste
}

// activeBuffer returns the currently active screen buffer (main or alternate).
// Must be called with lock held.
func (t *Terminal) activeBuffer() *ScreenBuffer {
	if t.usingAltBuffer {
		return t.altBuffer
	}
	return t.screen
}

// MarkDirty marks all lines as needing redraw.
func (t *Terminal) MarkDirty() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.activeBuffer().MarkAllDirty()
}

// Clear clears the terminal screen.
func (t *Terminal) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.activeBuffer().Clear()
	t.cursor = Position{Row: 0, Col: 0}
}

// putChar writes a character at the cursor position.
func (t *Terminal) putChar(r rune) {
	buf := t.activeBuffer()
	if t.cursor.Col >= t.width {
		t.newline()
		t.cursor.Col = 0
	}

	buf.SetCell(t.cursor.Col, t.cursor.Row, r, t.cursorStyle)
	t.cursor.Col++
}

// newline handles line feed.
func (t *Terminal) newline() {
	buf := t.activeBuffer()
	if t.cursor.Row >= t.scrollBottom {
		// Scroll up
		scrolled := buf.ScrollUp(1)
		t.scrollback.AppendLines(scrolled)
	} else {
		t.cursor.Row++
	}
}

// carriageReturn moves cursor to beginning of line.
func (t *Terminal) carriageReturn() {
	t.cursor.Col = 0
}

// backspace moves cursor back one position.
func (t *Terminal) backspace() {
	if t.cursor.Col > 0 {
		t.cursor.Col--
	}
}

// tab moves cursor to next tab stop.
func (t *Terminal) tab() {
	t.cursor.Col = ((t.cursor.Col / 8) + 1) * 8
	if t.cursor.Col >= t.width {
		t.cursor.Col = t.width - 1
	}
}

// moveCursor moves the cursor to the given position (1-based).
func (t *Terminal) moveCursor(row, col int) {
	// Convert from 1-based to 0-based
	row--
	col--

	if row < 0 {
		row = 0
	}
	if row >= t.height {
		row = t.height - 1
	}
	if col < 0 {
		col = 0
	}
	if col >= t.width {
		col = t.width - 1
	}

	t.cursor.Row = row
	t.cursor.Col = col
}

// moveCursorUp moves cursor up by n rows.
func (t *Terminal) moveCursorUp(n int) {
	t.cursor.Row -= n
	if t.cursor.Row < 0 {
		t.cursor.Row = 0
	}
}

// moveCursorDown moves cursor down by n rows.
func (t *Terminal) moveCursorDown(n int) {
	t.cursor.Row += n
	if t.cursor.Row >= t.height {
		t.cursor.Row = t.height - 1
	}
}

// moveCursorForward moves cursor forward by n columns.
func (t *Terminal) moveCursorForward(n int) {
	t.cursor.Col += n
	if t.cursor.Col >= t.width {
		t.cursor.Col = t.width - 1
	}
}

// moveCursorBack moves cursor back by n columns.
func (t *Terminal) moveCursorBack(n int) {
	t.cursor.Col -= n
	if t.cursor.Col < 0 {
		t.cursor.Col = 0
	}
}

// saveCursor saves the current cursor position.
func (t *Terminal) saveCursor() {
	t.savedCursor = t.cursor
	t.savedStyle = t.cursorStyle
}

// restoreCursor restores the saved cursor position.
func (t *Terminal) restoreCursor() {
	t.cursor = t.savedCursor
	t.cursorStyle = t.savedStyle
}

// eraseInLine erases part of the current line.
func (t *Terminal) eraseInLine(mode int) {
	buf := t.activeBuffer()
	switch mode {
	case 0: // Erase from cursor to end of line
		for col := t.cursor.Col; col < t.width; col++ {
			buf.SetCell(col, t.cursor.Row, ' ', tcell.StyleDefault)
		}
	case 1: // Erase from start to cursor
		for col := 0; col <= t.cursor.Col; col++ {
			buf.SetCell(col, t.cursor.Row, ' ', tcell.StyleDefault)
		}
	case 2: // Erase entire line
		buf.ClearLine(t.cursor.Row)
	}
}

// eraseInDisplay erases part of the display.
func (t *Terminal) eraseInDisplay(mode int) {
	buf := t.activeBuffer()
	switch mode {
	case 0: // Erase from cursor to end of display
		t.eraseInLine(0)
		for row := t.cursor.Row + 1; row < t.height; row++ {
			buf.ClearLine(row)
		}
	case 1: // Erase from start to cursor
		for row := 0; row < t.cursor.Row; row++ {
			buf.ClearLine(row)
		}
		t.eraseInLine(1)
	case 2, 3: // Erase entire display
		buf.Clear()
	}
}

// setStyle sets the current text style from SGR parameters.
func (t *Terminal) setStyle(params []int) {
	if len(params) == 0 {
		t.cursorStyle = tcell.StyleDefault
		return
	}

	for i := 0; i < len(params); i++ {
		p := params[i]
		switch p {
		case 0: // Reset
			t.cursorStyle = tcell.StyleDefault
		case 1: // Bold
			t.cursorStyle = t.cursorStyle.Bold(true)
		case 2: // Dim
			t.cursorStyle = t.cursorStyle.Dim(true)
		case 3: // Italic
			t.cursorStyle = t.cursorStyle.Italic(true)
		case 4: // Underline
			t.cursorStyle = t.cursorStyle.Underline(true)
		case 5, 6: // Blink
			t.cursorStyle = t.cursorStyle.Blink(true)
		case 7: // Reverse
			t.cursorStyle = t.cursorStyle.Reverse(true)
		case 8: // Hidden
			// Not directly supported by tcell
		case 9: // Strikethrough
			t.cursorStyle = t.cursorStyle.StrikeThrough(true)
		case 22: // Normal intensity
			t.cursorStyle = t.cursorStyle.Bold(false).Dim(false)
		case 23: // Not italic
			t.cursorStyle = t.cursorStyle.Italic(false)
		case 24: // Not underlined
			t.cursorStyle = t.cursorStyle.Underline(false)
		case 25: // Not blinking
			t.cursorStyle = t.cursorStyle.Blink(false)
		case 27: // Not reversed
			t.cursorStyle = t.cursorStyle.Reverse(false)
		case 29: // Not strikethrough
			t.cursorStyle = t.cursorStyle.StrikeThrough(false)
		case 30, 31, 32, 33, 34, 35, 36, 37: // Standard foreground colors
			t.cursorStyle = t.cursorStyle.Foreground(ansiToTcellColor(p - 30))
		case 38: // Extended foreground color
			if i+2 < len(params) && params[i+1] == 5 {
				// 256 color mode
				t.cursorStyle = t.cursorStyle.Foreground(tcell.PaletteColor(params[i+2]))
				i += 2
			} else if i+4 < len(params) && params[i+1] == 2 {
				// RGB mode
				t.cursorStyle = t.cursorStyle.Foreground(tcell.NewRGBColor(int32(params[i+2]), int32(params[i+3]), int32(params[i+4])))
				i += 4
			}
		case 39: // Default foreground
			t.cursorStyle = t.cursorStyle.Foreground(tcell.ColorDefault)
		case 40, 41, 42, 43, 44, 45, 46, 47: // Standard background colors
			t.cursorStyle = t.cursorStyle.Background(ansiToTcellColor(p - 40))
		case 48: // Extended background color
			if i+2 < len(params) && params[i+1] == 5 {
				// 256 color mode
				t.cursorStyle = t.cursorStyle.Background(tcell.PaletteColor(params[i+2]))
				i += 2
			} else if i+4 < len(params) && params[i+1] == 2 {
				// RGB mode
				t.cursorStyle = t.cursorStyle.Background(tcell.NewRGBColor(int32(params[i+2]), int32(params[i+3]), int32(params[i+4])))
				i += 4
			}
		case 49: // Default background
			t.cursorStyle = t.cursorStyle.Background(tcell.ColorDefault)
		case 90, 91, 92, 93, 94, 95, 96, 97: // Bright foreground colors
			t.cursorStyle = t.cursorStyle.Foreground(ansiToTcellColor(p - 90 + 8))
		case 100, 101, 102, 103, 104, 105, 106, 107: // Bright background colors
			t.cursorStyle = t.cursorStyle.Background(ansiToTcellColor(p - 100 + 8))
		}
	}
}

// ansiToTcellColor converts ANSI color index (0-15) to tcell color.
func ansiToTcellColor(idx int) tcell.Color {
	// Standard colors (0-7)
	colors := []tcell.Color{
		tcell.ColorBlack,  // 0
		tcell.ColorMaroon, // 1 (red)
		tcell.ColorGreen,  // 2
		tcell.ColorOlive,  // 3 (yellow)
		tcell.ColorNavy,   // 4 (blue)
		tcell.ColorPurple, // 5 (magenta)
		tcell.ColorTeal,   // 6 (cyan)
		tcell.ColorSilver, // 7 (white)
		// Bright colors (8-15)
		tcell.ColorGray,    // 8 (bright black)
		tcell.ColorRed,     // 9 (bright red)
		tcell.ColorLime,    // 10 (bright green)
		tcell.ColorYellow,  // 11 (bright yellow)
		tcell.ColorBlue,    // 12 (bright blue)
		tcell.ColorFuchsia, // 13 (bright magenta)
		tcell.ColorAqua,    // 14 (bright cyan)
		tcell.ColorWhite,   // 15 (bright white)
	}
	if idx >= 0 && idx < len(colors) {
		return colors[idx]
	}
	return tcell.ColorDefault
}
