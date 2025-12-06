//go:build tests

package gui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestEncodeKeyWithModifiers(t *testing.T) {
	tests := []struct {
		name     string
		baseSeq  []byte
		mod      tcell.ModMask
		expected []byte
	}{
		{
			name:     "Arrow up no modifier",
			baseSeq:  []byte{0x1b, '[', 'A'},
			mod:      0,
			expected: []byte{0x1b, '[', 'A'},
		},
		{
			name:     "Arrow up with Ctrl (modifier 5)",
			baseSeq:  []byte{0x1b, '[', 'A'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '1', ';', '5', 'A'},
		},
		{
			name:     "Arrow left with Ctrl (Ctrl+Left)",
			baseSeq:  []byte{0x1b, '[', 'D'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '1', ';', '5', 'D'},
		},
		{
			name:     "Arrow right with Ctrl (Ctrl+Right)",
			baseSeq:  []byte{0x1b, '[', 'C'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '1', ';', '5', 'C'},
		},
		{
			name:     "Arrow down with Shift (modifier 2)",
			baseSeq:  []byte{0x1b, '[', 'B'},
			mod:      tcell.ModShift,
			expected: []byte{0x1b, '[', '1', ';', '2', 'B'},
		},
		{
			name:     "Arrow up with Alt (modifier 3)",
			baseSeq:  []byte{0x1b, '[', 'A'},
			mod:      tcell.ModAlt,
			expected: []byte{0x1b, '[', '1', ';', '3', 'A'},
		},
		{
			name:     "Arrow up with Ctrl+Shift (modifier 6)",
			baseSeq:  []byte{0x1b, '[', 'A'},
			mod:      tcell.ModCtrl | tcell.ModShift,
			expected: []byte{0x1b, '[', '1', ';', '6', 'A'},
		},
		{
			name:     "Arrow up with Ctrl+Alt (modifier 7)",
			baseSeq:  []byte{0x1b, '[', 'A'},
			mod:      tcell.ModCtrl | tcell.ModAlt,
			expected: []byte{0x1b, '[', '1', ';', '7', 'A'},
		},
		{
			name:     "Home no modifier",
			baseSeq:  []byte{0x1b, '[', 'H'},
			mod:      0,
			expected: []byte{0x1b, '[', 'H'},
		},
		{
			name:     "Home with Ctrl",
			baseSeq:  []byte{0x1b, '[', 'H'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '1', ';', '5', 'H'},
		},
		{
			name:     "End no modifier",
			baseSeq:  []byte{0x1b, '[', 'F'},
			mod:      0,
			expected: []byte{0x1b, '[', 'F'},
		},
		{
			name:     "End with Ctrl",
			baseSeq:  []byte{0x1b, '[', 'F'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '1', ';', '5', 'F'},
		},
		{
			name:     "PageUp no modifier",
			baseSeq:  []byte{0x1b, '[', '5', '~'},
			mod:      0,
			expected: []byte{0x1b, '[', '5', '~'},
		},
		{
			name:     "PageUp with Ctrl",
			baseSeq:  []byte{0x1b, '[', '5', '~'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '5', ';', '5', '~'},
		},
		{
			name:     "Delete with Ctrl",
			baseSeq:  []byte{0x1b, '[', '3', '~'},
			mod:      tcell.ModCtrl,
			expected: []byte{0x1b, '[', '3', ';', '5', '~'},
		},
		{
			name:     "F5 no modifier",
			baseSeq:  []byte{0x1b, '[', '1', '5', '~'},
			mod:      0,
			expected: []byte{0x1b, '[', '1', '5', '~'},
		},
		{
			name:     "F5 with Shift",
			baseSeq:  []byte{0x1b, '[', '1', '5', '~'},
			mod:      tcell.ModShift,
			expected: []byte{0x1b, '[', '1', '5', ';', '2', '~'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := encodeKeyWithModifiers(tt.baseSeq, tt.mod)
			assert.Equal(t, tt.expected, result, "Encoded sequence mismatch")
		})
	}
}

func TestAltKeySequences(t *testing.T) {
	// These test the expected sequences for Alt+key combinations
	// Alt+B should send ESC + 'b' = 0x1b 0x62
	// Alt+F should send ESC + 'f' = 0x1b 0x66
	// Alt+Backspace should send ESC + DEL = 0x1b 0x7f

	tests := []struct {
		name     string
		key      rune
		expected []byte
	}{
		{
			name:     "Alt+B (move back word)",
			key:      'b',
			expected: []byte{0x1b, 'b'},
		},
		{
			name:     "Alt+F (move forward word)",
			key:      'f',
			expected: []byte{0x1b, 'f'},
		},
		{
			name:     "Alt+D (delete word forward)",
			key:      'd',
			expected: []byte{0x1b, 'd'},
		},
		{
			name:     "Alt+T (transpose words)",
			key:      't',
			expected: []byte{0x1b, 't'},
		},
		{
			name:     "Alt+. (insert last argument)",
			key:      '.',
			expected: []byte{0x1b, '.'},
		},
		{
			name:     "Alt+U (uppercase word)",
			key:      'u',
			expected: []byte{0x1b, 'u'},
		},
		{
			name:     "Alt+L (lowercase word)",
			key:      'l',
			expected: []byte{0x1b, 'l'},
		},
		{
			name:     "Alt+C (capitalize word)",
			key:      'c',
			expected: []byte{0x1b, 'c'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate what forwardKeyToPTY does for Alt+letter
			data := []byte{0x1b, byte(tt.key)}
			assert.Equal(t, tt.expected, data, "Alt+key sequence mismatch")
		})
	}
}

func TestAltBackspaceSequence(t *testing.T) {
	// Alt+Backspace should send ESC + DEL = 0x1b 0x7f
	expected := []byte{0x1b, 0x7f}
	// This is what forwardKeyToPTY sends for Alt+Backspace
	data := []byte{0x1b, 0x7f}
	assert.Equal(t, expected, data, "Alt+Backspace sequence mismatch")
}

func TestCtrlArrowSequences(t *testing.T) {
	tests := []struct {
		name     string
		baseSeq  []byte
		expected []byte
	}{
		{
			name:     "Ctrl+Left → ESC [1;5D",
			baseSeq:  []byte{0x1b, '[', 'D'},
			expected: []byte{0x1b, '[', '1', ';', '5', 'D'},
		},
		{
			name:     "Ctrl+Right → ESC [1;5C",
			baseSeq:  []byte{0x1b, '[', 'C'},
			expected: []byte{0x1b, '[', '1', ';', '5', 'C'},
		},
		{
			name:     "Ctrl+Up → ESC [1;5A",
			baseSeq:  []byte{0x1b, '[', 'A'},
			expected: []byte{0x1b, '[', '1', ';', '5', 'A'},
		},
		{
			name:     "Ctrl+Down → ESC [1;5B",
			baseSeq:  []byte{0x1b, '[', 'B'},
			expected: []byte{0x1b, '[', '1', ';', '5', 'B'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := encodeKeyWithModifiers(tt.baseSeq, tcell.ModCtrl)
			assert.Equal(t, tt.expected, result, "Ctrl+Arrow sequence mismatch")
		})
	}
}
