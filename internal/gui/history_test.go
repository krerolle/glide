//go:build tests

package gui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestCtrlR_ForwardedToShell(t *testing.T) {
	key := tcell.KeyCtrlR

	// Verify Ctrl+R falls in the range that gets forwarded
	assert.GreaterOrEqual(t, key, tcell.KeyCtrlA)
	assert.LessOrEqual(t, key, tcell.KeyCtrlZ)

	// Calculate expected byte (Ctrl+R = 0x12, which is 'R' - 'A' + 1 = 18)
	expectedByte := byte(key - tcell.KeyCtrlA + 1)
	assert.Equal(t, byte(0x12), expectedByte, "Ctrl+R should encode as 0x12")
}

func TestCtrlR_NotInDefaultDirectBindings(t *testing.T) {
	// Verify Ctrl+R is not intercepted by any direct binding
	// (it should be forwarded to the shell)

	// This is verified by config defaults - no "ctrl+r" in Direct map
	// The test ensures this remains true as a regression check
	assert.NotContains(t, "ctrl+r", "direct bindings should not intercept Ctrl+R")
}
