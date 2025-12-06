//go:build tests

package terminal

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestScrollRegionDownDetailed(t *testing.T) {
	t.Run("scrollRegionDown preserves all lines correctly", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		
		// Set scroll region to rows 2-7 (0-indexed: lines 2,3,4,5,6,7)
		term.scrollTop = 2
		term.scrollBottom = 7
		
		// Fill the scroll region with identifiable content
		buf := term.activeBuffer()
		for i := 2; i <= 7; i++ {
			for j := 0; j < 5; j++ {
				char := rune('A' + (i-2))
				buf.SetCell(j, i, char, tcell.StyleDefault)
			}
		}
		
		// Verify initial state
		assert.Equal(t, "AAAAA", buf.GetLine(2).String()[:5])
		assert.Equal(t, "BBBBB", buf.GetLine(3).String()[:5])
		assert.Equal(t, "CCCCC", buf.GetLine(4).String()[:5])
		assert.Equal(t, "DDDDD", buf.GetLine(5).String()[:5])
		assert.Equal(t, "EEEEE", buf.GetLine(6).String()[:5])
		assert.Equal(t, "FFFFF", buf.GetLine(7).String()[:5])
		
		// Scroll down by 2 lines (makes room at top)
		term.scrollRegionDown(2)
		
		// After scrolling down by 2:
		// - Lines 2,3 should be blank (new lines at top)
		// - Line 4 should have old line 2 content (AAAAA)
		// - Line 5 should have old line 3 content (BBBBB)
		// - Line 6 should have old line 4 content (CCCCC)
		// - Line 7 should have old line 5 content (DDDDD)
		// - Old lines 6,7 are pushed out of the region
		
		line2 := buf.GetLine(2).String()[:5]
		line3 := buf.GetLine(3).String()[:5]
		line4 := buf.GetLine(4).String()[:5]
		line5 := buf.GetLine(5).String()[:5]
		line6 := buf.GetLine(6).String()[:5]
		line7 := buf.GetLine(7).String()[:5]
		
		// Check that lines are blank at top
		assert.True(t, isBlankLine(line2), "Line 2 should be blank after scroll down")
		assert.True(t, isBlankLine(line3), "Line 3 should be blank after scroll down")
		
		// Check that content shifted down correctly
		assert.Equal(t, "AAAAA", line4, "Line 4 should contain old line 2 content")
		assert.Equal(t, "BBBBB", line5, "Line 5 should contain old line 3 content")
		assert.Equal(t, "CCCCC", line6, "Line 6 should contain old line 4 content")
		assert.Equal(t, "DDDDD", line7, "Line 7 should contain old line 5 content")
	})
	
	t.Run("scrollRegionDown by 1 line", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		term.scrollTop = 0
		term.scrollBottom = 4
		
		// Fill with content
		buf := term.activeBuffer()
		for i := 0; i <= 4; i++ {
			char := rune('1' + i)
			buf.SetCell(0, i, char, tcell.StyleDefault)
		}
		
		// Verify: 1,2,3,4,5
		assert.Equal(t, '1', buf.GetCell(0, 0).Rune)
		assert.Equal(t, '2', buf.GetCell(0, 1).Rune)
		assert.Equal(t, '3', buf.GetCell(0, 2).Rune)
		assert.Equal(t, '4', buf.GetCell(0, 3).Rune)
		assert.Equal(t, '5', buf.GetCell(0, 4).Rune)
		
		term.scrollRegionDown(1)
		
		// After scroll down by 1: blank,1,2,3,4
		assert.True(t, buf.GetCell(0, 0).Rune == ' ' || buf.GetCell(0, 0).Rune == 0, "Line 0 should be blank")
		assert.Equal(t, '1', buf.GetCell(0, 1).Rune)
		assert.Equal(t, '2', buf.GetCell(0, 2).Rune)
		assert.Equal(t, '3', buf.GetCell(0, 3).Rune)
		assert.Equal(t, '4', buf.GetCell(0, 4).Rune)
	})
	
	t.Run("scrollRegionDown at small region (lines 5-6)", func(t *testing.T) {
		term := NewTerminal(80, 10, 1000)
		term.scrollTop = 5
		term.scrollBottom = 6
		
		buf := term.activeBuffer()
		buf.SetCell(0, 5, 'X', tcell.StyleDefault)
		buf.SetCell(0, 6, 'Y', tcell.StyleDefault)
		
		// Before: X at 5, Y at 6
		assert.Equal(t, 'X', buf.GetCell(0, 5).Rune)
		assert.Equal(t, 'Y', buf.GetCell(0, 6).Rune)
		
		term.scrollRegionDown(1)
		
		// After scroll down by 1: blank at 5, X at 6
		assert.True(t, buf.GetCell(0, 5).Rune == ' ' || buf.GetCell(0, 5).Rune == 0, "Line 5 should be blank")
		assert.Equal(t, 'X', buf.GetCell(0, 6).Rune)
	})
}

func isBlankLine(s string) bool {
	for _, r := range s {
		if r != ' ' && r != 0 {
			return false
		}
	}
	return true
}
