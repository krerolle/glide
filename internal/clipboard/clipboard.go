package clipboard

// Clipboard provides access to the system clipboard.
type Clipboard interface {
	// Copy copies text to the clipboard (CLIPBOARD selection).
	Copy(text string) error

	// CopyPrimary copies text to the primary selection (X11 PRIMARY).
	CopyPrimary(text string) error

	// Paste retrieves text from the clipboard.
	Paste() (string, error)

	// PastePrimary retrieves text from the primary selection.
	PastePrimary() (string, error)
}

// New creates a new clipboard instance for the current platform.
func New() Clipboard {
	return newClipboard()
}
