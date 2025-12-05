package contracts

import (
	"io"
	"os"
)

// Pane Interfaces
// ===============

// PaneMode represents the current input mode of a pane.
type PaneMode int

const (
	PaneModeNormal PaneMode = iota
	PaneModeCopy
	PaneModeResize
)

// Pane represents a terminal session within a screen region.
type Pane interface {
	// ID returns the unique pane identifier.
	ID() string

	// View returns the associated view.
	View() View

	// PTY returns the pseudo-terminal file.
	PTY() *os.File

	// Mode returns the current pane mode.
	Mode() PaneMode

	// SetMode changes the pane mode.
	SetMode(mode PaneMode)

	// IsFocused returns whether this pane has input focus.
	IsFocused() bool

	// SetFocused sets the focus state.
	SetFocused(focused bool)

	// CWD returns the current working directory.
	CWD() string

	// Title returns the pane title.
	Title() string

	// SetTitle sets the pane title.
	SetTitle(title string)

	// Write sends input to the shell.
	Write(p []byte) (n int, err error)

	// Resize updates the PTY size.
	Resize(cols, rows int) error

	// Close terminates the shell and cleans up.
	Close() error

	// Scrollback returns the scrollback buffer.
	Scrollback() ScrollbackBuffer

	// Viewport returns the viewport state.
	Viewport() Viewport
}

// PaneManager manages pane creation and lifecycle.
type PaneManager interface {
	// CreatePane creates a new pane with a shell.
	CreatePane() (Pane, error)

	// GetPane returns a pane by ID.
	GetPane(id string) (Pane, error)

	// ClosePane closes and removes a pane.
	ClosePane(id string) error

	// FocusPane sets focus to the specified pane.
	FocusPane(id string) error

	// FocusedPane returns the currently focused pane.
	FocusedPane() Pane

	// AllPanes returns all active panes.
	AllPanes() []Pane
}

// PTYSpawner handles shell process creation.
type PTYSpawner interface {
	// Spawn creates a new shell with PTY.
	Spawn(shell string, cwd string) (*os.File, io.Closer, error)

	// Resize updates the PTY window size.
	Resize(pty *os.File, cols, rows int) error
}
