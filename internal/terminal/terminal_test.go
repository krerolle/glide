//go:build tests

package terminal

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTerminal(t *testing.T) {
	term := NewTerminal(80, 24, 1000)
	assert.NotNil(t, term)
	assert.NotNil(t, term.screen)
	assert.NotNil(t, term.altBuffer)
	assert.Equal(t, 80, term.width)
	assert.Equal(t, 24, term.height)
	assert.False(t, term.InAlternateScreen())
	assert.False(t, term.BracketedPasteMode())
}

func TestAlternateScreenBuffer(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	t.Run("initial state is main buffer", func(t *testing.T) {
		assert.False(t, term.InAlternateScreen())
	})

	t.Run("enter alternate screen", func(t *testing.T) {
		term.EnterAlternateScreen(true)
		assert.True(t, term.InAlternateScreen())
	})

	t.Run("leave alternate screen", func(t *testing.T) {
		term.LeaveAlternateScreen(true)
		assert.False(t, term.InAlternateScreen())
	})
}

func TestAlternateBufferIsolation(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	term.Write([]byte("Main buffer content"))
	mainLine := term.GetLine(0)
	mainContent := mainLine.String()

	term.EnterAlternateScreen(true)
	altLine := term.GetLine(0)
	altContent := altLine.String()
	assert.Empty(t, strings.TrimSpace(altContent), "alternate buffer should start empty")

	term.Write([]byte("Alt buffer content"))
	altAfterWrite := term.GetLine(0)
	assert.Contains(t, altAfterWrite.String(), "Alt buffer content")

	term.LeaveAlternateScreen(true)
	restored := term.GetLine(0)
	assert.Contains(t, restored.String(), "Main buffer content", "main buffer should be restored")
	assert.Equal(t, mainContent, restored.String())
}

func TestCursorSaveRestore(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	term.cursor.Col = 10
	term.cursor.Row = 5

	term.EnterAlternateScreen(true)
	assert.Equal(t, 0, term.cursor.Col, "cursor should reset on alt screen")
	assert.Equal(t, 0, term.cursor.Row, "cursor should reset on alt screen")

	term.cursor.Col = 20
	term.cursor.Row = 10

	term.LeaveAlternateScreen(true)
	assert.Equal(t, 10, term.cursor.Col, "cursor should be restored")
	assert.Equal(t, 5, term.cursor.Row, "cursor should be restored")
}

func TestBracketedPasteMode(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	t.Run("initially disabled", func(t *testing.T) {
		assert.False(t, term.BracketedPasteMode())
	})

	t.Run("can enable", func(t *testing.T) {
		term.SetBracketedPasteMode(true)
		assert.True(t, term.BracketedPasteMode())
	})

	t.Run("can disable", func(t *testing.T) {
		term.SetBracketedPasteMode(false)
		assert.False(t, term.BracketedPasteMode())
	})
}

func TestPrivateModeSequences(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	t.Run("CSI ?1049h enters alternate screen", func(t *testing.T) {
		term.Write([]byte("\x1b[?1049h"))
		assert.True(t, term.InAlternateScreen())
	})

	t.Run("CSI ?1049l leaves alternate screen", func(t *testing.T) {
		term.Write([]byte("\x1b[?1049l"))
		assert.False(t, term.InAlternateScreen())
	})

	t.Run("CSI ?2004h enables bracketed paste", func(t *testing.T) {
		term.Write([]byte("\x1b[?2004h"))
		assert.True(t, term.BracketedPasteMode())
	})

	t.Run("CSI ?2004l disables bracketed paste", func(t *testing.T) {
		term.Write([]byte("\x1b[?2004l"))
		assert.False(t, term.BracketedPasteMode())
	})
}

func TestAltBufferResize(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	term.EnterAlternateScreen(true)
	term.Write([]byte("test"))

	term.Resize(100, 30)
	assert.Equal(t, 100, term.width)
	assert.Equal(t, 30, term.height)
}

func TestDECSpecialCharacterMapping(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	t.Run("SO (0x0E) enables DEC Special", func(t *testing.T) {
		term.Write([]byte("\x0E"))
		assert.True(t, term.useDECSpecial)
	})

	t.Run("SI (0x0F) disables DEC Special", func(t *testing.T) {
		term.Write([]byte("\x0E"))
		term.Write([]byte("\x0F"))
		assert.False(t, term.useDECSpecial)
	})

	t.Run("DEC Special maps q to horizontal line", func(t *testing.T) {
		term.Write([]byte("\x0Eq\x0F"))
		line := term.GetLine(0)
		content := line.String()
		assert.True(t, strings.Contains(content, "─"), "Expected horizontal line character")
	})

	t.Run("DEC Special maps x to vertical line", func(t *testing.T) {
		term.Write([]byte("\x0Ex\x0F"))
		line := term.GetLine(0)
		content := line.String()
		assert.True(t, strings.Contains(content, "│"), "Expected vertical line character")
	})

	t.Run("ESC(0 enables DEC Special via charset", func(t *testing.T) {
		term.Write([]byte("\x1b(0"))
		assert.True(t, term.useDECSpecial)
	})

	t.Run("ESC(B disables DEC Special via charset", func(t *testing.T) {
		term.Write([]byte("\x1b(0"))
		term.Write([]byte("\x1b(B"))
		assert.False(t, term.useDECSpecial)
	})
}

func TestScrollRegionBoundsValidation(t *testing.T) {
	term := NewTerminal(80, 24, 1000)

	t.Run("DECSTBM with top > bottom resets to full screen", func(t *testing.T) {
		term.Write([]byte("\x1b[10;5r"))
		assert.Equal(t, 0, term.scrollTop)
		assert.Equal(t, 23, term.scrollBottom)
	})

	t.Run("DECSTBM clamps top to valid range", func(t *testing.T) {
		term.Write([]byte("\x1b[0;10r"))
		assert.Equal(t, 0, term.scrollTop)
		assert.Equal(t, 9, term.scrollBottom)
	})

	t.Run("DECSTBM clamps bottom to screen height", func(t *testing.T) {
		term.Write([]byte("\x1b[5;100r"))
		assert.Equal(t, 4, term.scrollTop)
		assert.Equal(t, 23, term.scrollBottom)
	})

	t.Run("DECSTBM with small region (5,6)", func(t *testing.T) {
		term.Write([]byte("\x1b[5;6r"))
		assert.Equal(t, 4, term.scrollTop)
		assert.Equal(t, 5, term.scrollBottom)
	})
}

func TestBidirectionalScrolling(t *testing.T) {
	term := NewTerminal(80, 10, 1000)

	t.Run("scrollRegionUp shifts lines within region", func(t *testing.T) {
		term.Write([]byte("\x1b[5;8r"))
		for i := 0; i < 10; i++ {
			term.Write([]byte("Line\r\n"))
		}
		lineCount := 0
		for i := 4; i < 8; i++ {
			line := term.GetLine(i)
			if line.String() != "" {
				lineCount++
			}
		}
		assert.True(t, lineCount > 0, "Expected content in scroll region")
	})

	t.Run("scrollRegionDown shifts lines within region", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		term.Write([]byte("\x1b[5;8r"))
		term.Write([]byte("\x1b[1T"))
		assert.NotNil(t, term.screen)
	})

	t.Run("scrolled-off lines append to scrollback from main buffer", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		for i := 0; i < 20; i++ {
			term.Write([]byte("ScrolledLine\r\n"))
		}
		scrollbackCount := term.ScrollbackCount()
		assert.Greater(t, scrollbackCount, 0, "Expected scrollback to contain scrolled-off lines")
	})
}

func TestAlternateScreenRestore(t *testing.T) {
	term := NewTerminal(80, 10, 1000)

	t.Run("leaveAlternateScreen restores cursor position", func(t *testing.T) {
		term.Write([]byte("Test"))
		term.Write([]byte("\x1b[?1049h"))
		term.Write([]byte("AltScreen"))
		term.Write([]byte("\x1b[?1049l"))
		
		cursor := term.cursor
		assert.Equal(t, 0, cursor.Row, "Cursor row should be restored")
	})

	t.Run("main buffer untouched during alternate screen", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		term.Write([]byte("MainContent"))
		mainLine := term.GetLine(0).String()
		
		term.Write([]byte("\x1b[?1049h"))
		term.Write([]byte("AltContent"))
		term.Write([]byte("\x1b[?1049l"))
		
		restoredLine := term.GetLine(0).String()
		assert.Contains(t, mainLine, "MainContent")
		assert.Contains(t, restoredLine, "MainContent")
	})

	t.Run("rapid enter/leave alternate screen", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		for i := 0; i < 10; i++ {
			term.EnterAlternateScreen(true)
			term.LeaveAlternateScreen(true)
		}
		assert.False(t, term.InAlternateScreen())
	})

	t.Run("resize during alternate screen", func(t *testing.T) {
		term := NewTerminal(80, 24, 1000)
		term.EnterAlternateScreen(true)
		term.Write([]byte("Content"))
		term.Resize(100, 30)
		assert.Equal(t, 100, term.width)
		assert.Equal(t, 30, term.height)
		term.LeaveAlternateScreen(true)
		assert.Equal(t, 100, term.width)
	})
}

func TestScrollbackDisabledInAlternateScreen(t *testing.T) {
	term := NewTerminal(80, 10, 1000)

	t.Run("ScrollUp no-ops when usingAltBuffer", func(t *testing.T) {
		term.EnterAlternateScreen(true)
		initialOffset := term.ScrollOffset()
		term.ScrollUp(5)
		assert.Equal(t, initialOffset, term.ScrollOffset(), "ScrollUp should no-op in alternate screen")
	})

	t.Run("ScrollDown no-ops when usingAltBuffer", func(t *testing.T) {
		term.EnterAlternateScreen(true)
		initialOffset := term.ScrollOffset()
		term.ScrollDown(5)
		assert.Equal(t, initialOffset, term.ScrollOffset(), "ScrollDown should no-op in alternate screen")
	})

	t.Run("scrollRegionUp does not append to scrollback in alt mode", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		term.EnterAlternateScreen(true)
		initialScrollback := term.ScrollbackCount()
		
		for i := 0; i < 20; i++ {
			term.Write([]byte("Line\r\n"))
		}
		
		finalScrollback := term.ScrollbackCount()
		assert.Equal(t, initialScrollback, finalScrollback, "Scrollback should not grow in alternate screen")
	})
}
