// Package contracts defines internal interfaces for the Glide terminal multiplexer.
// These interfaces enable testability and define component boundaries.

package contracts

// GUI Interfaces
// ==============

// Gui is the main GUI controller interface.
type Gui interface {
	// Run starts the main event loop. Blocks until exit.
	Run() error

	// Quit signals the GUI to exit.
	Quit()

	// Refresh forces a screen redraw.
	Refresh()

	// Size returns the current terminal dimensions.
	Size() (width, height int)
}

// View represents a drawable region of the screen.
type View interface {
	// Name returns the view identifier.
	Name() string

	// SetBounds sets the view's screen position.
	SetBounds(x0, y0, x1, y1 int)

	// Bounds returns the current bounds.
	Bounds() (x0, y0, x1, y1 int)

	// Write writes content to the view.
	Write(p []byte) (n int, err error)

	// Clear clears the view content.
	Clear()

	// SetCursor sets the cursor position within the view.
	SetCursor(x, y int)

	// SetTitle sets the view title.
	SetTitle(title string)

	// SetHighlight enables/disables the focused highlight.
	SetHighlight(enabled bool)
}

// ViewManager manages view creation and lifecycle.
type ViewManager interface {
	// CreateView creates a new view with the given name.
	CreateView(name string) (View, error)

	// GetView returns a view by name.
	GetView(name string) (View, error)

	// DeleteView removes a view.
	DeleteView(name string) error

	// SetCurrentView sets the focused view.
	SetCurrentView(name string) error

	// CurrentView returns the currently focused view.
	CurrentView() View
}
