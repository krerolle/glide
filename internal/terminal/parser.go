package terminal

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

// Parser states
const (
	stateGround = iota
	stateEscape
	stateCSI
	stateCSIParam
	stateOSC
	stateUTF8 // accumulating UTF-8 bytes
	stateCharset
)

// ANSIParser parses ANSI escape sequences.
type ANSIParser struct {
	terminal    *Terminal
	state       int
	params      []int
	param       string
	oscData     string
	utf8Buf     []byte // buffer for UTF-8 multi-byte sequences
	utf8Need    int    // number of bytes needed to complete UTF-8 sequence
	privateMode bool   // true when CSI sequence starts with '?'
	charsetLead byte   // remembers which charset selector '(' or ')' was used
}

// NewANSIParser creates a new ANSI parser for a terminal.
func NewANSIParser(t *Terminal) *ANSIParser {
	return &ANSIParser{
		terminal: t,
		state:    stateGround,
		params:   make([]int, 0, 8),
		utf8Buf:  make([]byte, 0, 4),
	}
}

// ProcessByte processes a single byte of terminal output.
func (p *ANSIParser) ProcessByte(b byte) {
	// If we're accumulating UTF-8 bytes
	if p.state == stateUTF8 {
		p.utf8Buf = append(p.utf8Buf, b)
		if len(p.utf8Buf) >= p.utf8Need {
			// We have all the bytes, decode the rune
			r, _ := utf8.DecodeRune(p.utf8Buf)
			if r != utf8.RuneError {
				p.terminal.putChar(r)
			}
			p.utf8Buf = p.utf8Buf[:0]
			p.state = stateGround
		}
		return
	}

	if p.state == stateCharset {
		p.handleCharsetSelect(b)
		return
	}

	switch p.state {
	case stateGround:
		p.handleGround(b)
	case stateEscape:
		p.handleEscape(b)
	case stateCSI, stateCSIParam:
		p.handleCSI(b)
	case stateOSC:
		p.handleOSC(b)
	case stateCharset:
		p.handleCharsetSelect(b)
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
	case 0x0E: // SO - Shift Out (activate DEC Special Graphics)
		p.terminal.setDECSpecial(true)
	case 0x0F: // SI - Shift In (deactivate DEC Special Graphics)
		p.terminal.setDECSpecial(false)
	case 0x1B: // ESC
		p.state = stateEscape
	default:
		if b >= 0x20 && b < 0x80 {
			// ASCII printable character
			p.terminal.putChar(rune(b))
		} else if b >= 0xC0 {
			// Start of UTF-8 multi-byte sequence
			p.utf8Buf = p.utf8Buf[:0]
			p.utf8Buf = append(p.utf8Buf, b)
			p.utf8Need = utf8ByteCount(b)
			if p.utf8Need > 1 {
				p.state = stateUTF8
			} else {
				// Invalid UTF-8 start byte, ignore
				p.utf8Buf = p.utf8Buf[:0]
			}
		}
		// Bytes 0x80-0xBF are continuation bytes, ignore if not in UTF-8 state
	}
}

// utf8ByteCount returns the expected byte count for a UTF-8 sequence
// based on the first byte.
func utf8ByteCount(b byte) int {
	if b < 0x80 {
		return 1
	} else if b < 0xC0 {
		return 0 // continuation byte, invalid as start
	} else if b < 0xE0 {
		return 2
	} else if b < 0xF0 {
		return 3
	} else if b < 0xF8 {
		return 4
	}
	return 0 // invalid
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
		p.terminal.reverseIndex()
		p.state = stateGround
	case '(', ')', '*', '+': // Character set selection
		p.charsetLead = b
		p.state = stateCharset
	default:
		p.state = stateGround
	}
}

// handleCharsetSelect processes the final byte of a charset selection sequence.
// We only care about DEC Special Graphics (0) vs ASCII (B) for line drawing.
func (p *ANSIParser) handleCharsetSelect(b byte) {
	switch b {
	case '0':
		// ESC ( 0  or ESC ) 0
		p.terminal.setDECSpecial(true)
	case 'B':
		// ESC ( B  or ESC ) B
		p.terminal.setDECSpecial(false)
	}

	// Reset state regardless of value
	p.state = stateGround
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
	case b == ':':
		// Sub-parameter separator (used in modern SGR sequences like \e[4:3m)
		// Treat as regular separator for now, ignore sub-params
		p.pushParam()
		p.state = stateCSIParam
	case b == '?':
		// Private mode marker for DEC sequences
		p.privateMode = true
		p.state = stateCSIParam
	case b == '>' || b == '<' || b == '=' || b == '!':
		// Other private mode markers, ignore but stay in CSI state
		p.state = stateCSIParam
	case b >= 0x20 && b <= 0x2F:
		// Intermediate bytes (space to /), collect but ignore for now
		p.state = stateCSIParam
	case b >= 0x40 && b <= 0x7E:
		// Final byte
		p.pushParam()
		if p.privateMode {
			p.executePrivateCSI(b)
		} else {
			p.executeCSI(b)
		}
		p.privateMode = false
		p.state = stateGround
	default:
		p.privateMode = false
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
		p.terminal.insertLines(p.getParam(0, 1))
	case 'M': // DL - Delete lines
		p.terminal.deleteLines(p.getParam(0, 1))
	case 'P': // DCH - Delete characters
		p.terminal.deleteChars(p.getParam(0, 1))
	case 'S': // SU - Scroll up
		scrolled := p.terminal.scrollRegionUp(p.getParam(0, 1))
		p.terminal.appendScrollback(scrolled)
	case 'T': // SD - Scroll down
		p.terminal.scrollRegionDown(p.getParam(0, 1))
	case 'X': // ECH - Erase characters
		n := p.getParam(0, 1)
		buf := p.terminal.activeBuffer()
		for i := 0; i < n && p.terminal.cursor.Col+i < p.terminal.width; i++ {
			buf.SetCell(p.terminal.cursor.Col+i, p.terminal.cursor.Row, ' ', p.terminal.cursorStyle)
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
		if top < 1 {
			top = 1
		}
		if bottom < 1 {
			bottom = p.terminal.height
		}
		if top > p.terminal.height {
			top = p.terminal.height
		}
		if bottom > p.terminal.height {
			bottom = p.terminal.height
		}
		if top > bottom {
			top = 1
			bottom = p.terminal.height
		}
		p.terminal.scrollTop = top - 1
		p.terminal.scrollBottom = bottom - 1
	case 's': // SCOSC - Save cursor position
		p.terminal.saveCursor()
	case 'u': // SCORC - Restore cursor position
		p.terminal.restoreCursor()
	case '@': // ICH - Insert characters
		p.terminal.insertChars(p.getParam(0, 1))
	case '`': // HPA - Character position absolute (same as CHA)
		p.terminal.cursor.Col = p.getParam(0, 1) - 1
		if p.terminal.cursor.Col < 0 {
			p.terminal.cursor.Col = 0
		}
	case 't': // XTWINOPS - Window manipulation
		p.handleWindowOps()
	case 'n': // DSR - Device Status Report
		p.handleDeviceStatusReport()
	case 'c': // DA - Device Attributes
		p.handleDeviceAttributes()
	}
}

// executePrivateCSI executes a private CSI sequence (CSI ? ... h/l).
func (p *ANSIParser) executePrivateCSI(final byte) {
	// Handle each parameter as a mode number
	for _, mode := range p.params {
		switch final {
		case 'h': // DECSET - Set private mode
			p.setPrivateMode(mode, true)
		case 'l': // DECRST - Reset private mode
			p.setPrivateMode(mode, false)
		}
	}
}

// setPrivateMode sets or resets a private DEC mode.
func (p *ANSIParser) setPrivateMode(mode int, set bool) {
	switch mode {
	case 1: // DECCKM - Application cursor keys
		p.terminal.setCursorKeyMode(set)
	case 7: // DECAWM - Auto-wrap mode
		// TODO: Track auto-wrap mode
	case 12: // Cursor blinking
		// Ignore
	case 25: // DECTCEM - Cursor visible
		// TODO: Track cursor visibility
	case 47: // Use alternate screen buffer (older)
		if set {
			p.terminal.enterAlternateScreenLocked(false)
		} else {
			p.terminal.leaveAlternateScreenLocked(false)
		}
	case 1000, 1002, 1003, 1006, 1015: // Mouse tracking modes
		// TODO: Track mouse mode
	case 1047: // Use alternate screen buffer (variant)
		if set {
			p.terminal.enterAlternateScreenLocked(false)
		} else {
			p.terminal.leaveAlternateScreenLocked(false)
		}
	case 1048: // Save/restore cursor
		if set {
			p.terminal.saveCursor()
		} else {
			p.terminal.restoreCursor()
		}
	case 1049: // Save cursor and use alternate screen buffer (combined)
		if set {
			p.terminal.enterAlternateScreenLocked(true)
		} else {
			p.terminal.leaveAlternateScreenLocked(true)
		}
	case 2004: // Bracketed paste mode
		p.terminal.setBracketedPasteModeLocked(set)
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

// handleWindowOps handles CSI t (XTWINOPS) window manipulation commands.
// This is used by programs like fzf to query terminal size.
func (p *ANSIParser) handleWindowOps() {
	if len(p.params) == 0 {
		return
	}
	op := p.params[0]
	switch op {
	case 18: // Report terminal size in characters
		// Response: CSI 8 ; height ; width t
		response := fmt.Sprintf("\x1b[8;%d;%dt", p.terminal.height, p.terminal.width)
		p.terminal.sendResponse(response)
	case 14: // Report window size in pixels (we fake it)
		// Response: CSI 4 ; height ; width t
		// Approximate pixels based on common 10x20 cell size
		response := fmt.Sprintf("\x1b[4;%d;%dt", p.terminal.height*20, p.terminal.width*10)
		p.terminal.sendResponse(response)
	}
}

// handleDeviceStatusReport handles CSI n (DSR) commands.
func (p *ANSIParser) handleDeviceStatusReport() {
	if len(p.params) == 0 {
		return
	}
	switch p.params[0] {
	case 5: // Status report - respond "OK"
		p.terminal.sendResponse("\x1b[0n")
	case 6: // Cursor position report
		response := fmt.Sprintf("\x1b[%d;%dR", p.terminal.cursor.Row+1, p.terminal.cursor.Col+1)
		p.terminal.sendResponse(response)
	}
}

// handleDeviceAttributes handles CSI c (DA) commands.
func (p *ANSIParser) handleDeviceAttributes() {
	// Respond as VT100 with advanced video option
	p.terminal.sendResponse("\x1b[?1;2c")
}
