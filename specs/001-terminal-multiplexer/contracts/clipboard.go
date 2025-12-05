package contracts

// Clipboard Interfaces
// ====================

// Clipboard provides system clipboard integration.
type Clipboard interface {
	// Copy copies text to the system clipboard.
	Copy(text string) error

	// Paste retrieves text from the system clipboard.
	Paste() (string, error)

	// Available returns whether clipboard is accessible.
	Available() bool
}

// ClipboardProvider creates platform-specific clipboard implementations.
type ClipboardProvider interface {
	// GetClipboard returns the appropriate clipboard for the platform.
	GetClipboard() Clipboard
}
