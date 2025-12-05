//go:build tests

package views

import (
	"testing"

	"github.com/glide-term/glide/internal/layout"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPane(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	require.NotNil(t, pane)
	defer pane.Close()

	assert.NotEmpty(t, pane.ID())
	assert.Equal(t, PaneModeNormal, pane.Mode())
}

func TestPane_SetMode(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	pane.SetMode(PaneModeCopy)
	assert.Equal(t, PaneModeCopy, pane.Mode())

	pane.SetMode(PaneModeResize)
	assert.Equal(t, PaneModeResize, pane.Mode())

	pane.SetMode(PaneModeNormal)
	assert.Equal(t, PaneModeNormal, pane.Mode())
}

func TestPane_SetBounds(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 120, Y1: 40}
	err = pane.SetBounds(bounds)
	require.NoError(t, err)
	assert.Equal(t, bounds, pane.Bounds())
}

func TestPane_GetID(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane1, err := NewPane(config)
	require.NoError(t, err)
	defer pane1.Close()

	pane2, err := NewPane(config)
	require.NoError(t, err)
	defer pane2.Close()

	assert.NotEqual(t, pane1.ID(), pane2.ID())
}

func TestPane_Buffer(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	assert.NotNil(t, pane.Buffer())
}

func TestPane_Viewport(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	assert.NotNil(t, pane.Viewport())
}

func TestPaneMode_String(t *testing.T) {
	assert.Equal(t, "normal", PaneModeNormal.String())
	assert.Equal(t, "copy", PaneModeCopy.String())
	assert.Equal(t, "resize", PaneModeResize.String())
	assert.Equal(t, "unknown", PaneMode(99).String())
}

func TestDefaultPaneConfig(t *testing.T) {
	config := DefaultPaneConfig()
	assert.NotEmpty(t, config.Shell)
	assert.Equal(t, 10000, config.ScrollbackLines)
}

func TestPane_CWD(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	assert.Equal(t, "/tmp", pane.CWD())

	pane.SetCWD("/home")
	assert.Equal(t, "/home", pane.CWD())
}

func TestPane_Title(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	pane.SetTitle("My Pane")
	assert.Equal(t, "My Pane", pane.Title())
}

func TestPane_Focus(t *testing.T) {
	config := PaneConfig{
		Shell:           "/bin/sh",
		CWD:             "/tmp",
		ScrollbackLines: 1000,
	}
	pane, err := NewPane(config)
	require.NoError(t, err)
	defer pane.Close()

	assert.False(t, pane.IsFocused())

	pane.SetFocused(true)
	assert.True(t, pane.IsFocused())

	pane.SetFocused(false)
	assert.False(t, pane.IsFocused())
}
