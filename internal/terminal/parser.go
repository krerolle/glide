package terminal

import (
	"strconv"
)

// Parser states
const (
	stateGround = iota
	stateEscape
	stateCSI
	stateCSIParam
	stateOSC
)

// ANSIParser parses ANSI escape sequences.
type ANSIParser struct {
	terminal *Terminal
	state    int
	params   []int
	param    string
	oscData  string
}

// NewANSIParser creates a new ANSI parser for a terminal.
func NewANSIParser(t *Terminal) *ANSIParser {
	return &ANSIParser{
		terminal: t,
		state:    stateGround,
		params:   make([]int, 0, 8),
	}
}

// ProcessByte processes a single byte of terminal output.
func (p *ANSIParser) ProcessByte(b byte) {
	switch p.state {
	case stateGround:
		p.handleGround(b)
	case stateEscape:
		p.handleEscape(b)
	case stateCSI, stateCSIParam:
		p.handleCSI(b)
	case stateOSC:
		p.handleOSC(b)
	}
}

// handleGround handles bytes in the ground state.
func (p *ANSIParser) handleGround(b byte) {
	switch b {
	case 0x07: // Bell
		// Ignore bell
	case 0x08: // Backspace
		p.terminal.backspace()
	case 0x09: // Tab
		p.terminal.tab()
	case 0x0A, 0x0B, 0x0C: // LF, VT, FF
		p.terminal.newline()
	case 0x0D: // CR
		p.terminal.carriageReturn()
	case 0x1B: // ESC
		p.state = stateEscape
	default:
		if b >= 0x20 {
			p.terminal.putChar(rune(b))
		}
	}
}

// handleEscape handles bytes after ESC.
func (p *ANSIParser) handleEscape(b byte) {
	switch b {
	case '[': // CSI
		p.state = stateCSI
		p.params = p.params[:0]
		p.param = ""
	case ']': // OSC
		p.state = stateOSC
		p.oscData = ""
	case '7': // DECSC - Save cursor
		p.terminal.saveCursor()
		p.state = stateGround
	case '8': // DECRC - Restore cursor
		p.terminal.restoreCursor()
		p.state = stateGround
	case 'c': // RIS - Reset
		p.terminal.Clear()
		p.state = stateGround
	case 'D': // IND - Index (line feed)
		p.terminal.newline()
		p.state = stateGround
	case 'E': // NEL - Next line
		p.terminal.carriageReturn()
		p.terminal.newline()
		p.state = stateGround
	case 'M': // RI - Reverse index
		p.terminal.moveCursorUp(1)
		p.state = stateGround
	case '(', ')', '*', '+': // Character set selection
		// Ignore, read next byte and discard
		p.state = stateGround
	default:
		p.state = stateGround
	}
}

// handleCSI handles CSI sequences.
func (p *ANSIParser) handleCSI(b byte) {
	switch {
	case b >= '0' && b <= '9':
		p.param += string(b)
		p.state = stateCSIParam
	case b == ';':
		p.pushParam()
		p.state = stateCSIParam
	case b == '?':
		// Private mode marker, ignore for now
	case b >= 0x40 && b <= 0x7E:
		// Final byte
		p.pushParam()
		p.executeCSI(b)
		p.state = stateGround
	default:
		p.state = stateGround
	}
}

// pushParam adds the current parameter to the list.
func (p *ANSIParser) pushParam() {
	if p.param == "" {
		p.params = append(p.params, 0)
	} else {
		n, _ := strconv.Atoi(p.param)
		p.params = append(p.params, n)
	}
	p.param = ""
}

// getParam returns parameter n with a default value.
func (p *ANSIParser) getParam(n, defaultVal int) int {
	if n < len(p.params) && p.params[n] > 0 {
		return p.params[n]
	}
	return defaultVal
}

// executeCSI executes a CSI sequence.
func (p *ANSIParser) executeCSI(final byte) {
	switch final {
	case 'A': // CUU - Cursor up
		p.terminal.moveCursorUp(p.getParam(0, 1))
	case 'B': // CUD - Cursor down
		p.terminal.moveCursorDown(p.getParam(0, 1))
	case 'C': // CUF - Cursor forward
		p.terminal.moveCursorForward(p.getParam(0, 1))
	case 'D': // CUB - Cursor back
		p.terminal.moveCursorBack(p.getParam(0, 1))
	case 'E': // CNL - Cursor next line
		p.terminal.moveCursorDown(p.getParam(0, 1))
		p.terminal.carriageReturn()
	case 'F': // CPL - Cursor previous line
		p.terminal.moveCursorUp(p.getParam(0, 1))
		p.terminal.carriageReturn()
	case 'G': // CHA - Cursor horizontal absolute
		p.terminal.cursor.Col = p.getParam(0, 1) - 1
		if p.terminal.cursor.Col < 0 {
			p.terminal.cursor.Col = 0
		}
		if p.terminal.cursor.Col >= p.terminal.width {
			p.terminal.cursor.Col = p.terminal.width - 1
		}
	case 'H', 'f': // CUP/HVP - Cursor position
		row := p.getParam(0, 1)
		col := p.getParam(1, 1)
		p.terminal.moveCursor(row, col)
	case 'J': // ED - Erase in display
		p.terminal.eraseInDisplay(p.getParam(0, 0))
	case 'K': // EL - Erase in line
		p.terminal.eraseInLine(p.getParam(0, 0))
	case 'L': // IL - Insert lines
		// TODO: Implement insert lines
	case 'M': // DL - Delete lines
		// TODO: Implement delete lines
	case 'P': // DCH - Delete characters
		// TODO: Implement delete characters
	case 'S': // SU - Scroll up
		p.terminal.screen.ScrollUp(p.getParam(0, 1))
	case 'T': // SD - Scroll down
		p.terminal.screen.ScrollDown(p.getParam(0, 1))
	case 'X': // ECH - Erase characters
		n := p.getParam(0, 1)
		for i := 0; i < n && p.terminal.cursor.Col+i < p.terminal.width; i++ {
			p.terminal.screen.SetCell(p.terminal.cursor.Col+i, p.terminal.cursor.Row, ' ', p.terminal.cursorStyle)
		}
	case 'd': // VPA - Line position absolute
		row := p.getParam(0, 1) - 1
		if row < 0 {
			row = 0
		}
		if row >= p.terminal.height {
			row = p.terminal.height - 1
		}
		p.terminal.cursor.Row = row
	case 'h': // SM - Set mode
		// Private modes handled elsewhere
	case 'l': // RM - Reset mode
		// Private modes handled elsewhere
	case 'm': // SGR - Select graphic rendition
		p.terminal.setStyle(p.params)
	case 'r': // DECSTBM - Set scrolling region
		top := p.getParam(0, 1)
		bottom := p.getParam(1, p.terminal.height)
		if top > 0 && top <= p.terminal.height {
			p.terminal.scrollTop = top - 1
		}
		if bottom > 0 && bottom <= p.terminal.height {
			p.terminal.scrollBottom = bottom - 1
		}
	case 's': // SCOSC - Save cursor position
		p.terminal.saveCursor()
	case 'u': // SCORC - Restore cursor position
		p.terminal.restoreCursor()
	case '@': // ICH - Insert characters
		// TODO: Implement insert characters
	case '`': // HPA - Character position absolute (same as CHA)
		p.terminal.cursor.Col = p.getParam(0, 1) - 1
		if p.terminal.cursor.Col < 0 {
			p.terminal.cursor.Col = 0
		}
	}
}

// handleOSC handles OSC (Operating System Command) sequences.
func (p *ANSIParser) handleOSC(b byte) {
	switch b {
	case 0x07: // Bell - end of OSC
		p.executeOSC()
		p.state = stateGround
	case 0x1B: // ESC - might be followed by backslash
		// For simplicity, treat as end
		p.executeOSC()
		p.state = stateEscape
	default:
		p.oscData += string(b)
	}
}

// executeOSC executes an OSC command.
func (p *ANSIParser) executeOSC() {
	// OSC commands like title setting are ignored for now
	// Format: OSC Ps ; Pt BEL
	// Ps = 0: Set icon name and window title
	// Ps = 1: Set icon name
	// Ps = 2: Set window title
	p.oscData = ""
}
