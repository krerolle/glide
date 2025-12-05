package contracts

import "time"

// Session Interfaces
// ==================

// LayoutSnapshot is a serializable representation of the layout.
type LayoutSnapshot struct {
	Type  string          `json:"type"`  // "leaf", "hsplit", or "vsplit"
	Ratio float64         `json:"ratio"` // Split ratio (for splits)
	CWD   string          `json:"cwd"`   // Working directory (for leaf)
	Left  *LayoutSnapshot `json:"left,omitempty"`
	Right *LayoutSnapshot `json:"right,omitempty"`
}

// Session represents a saved terminal session.
type Session struct {
	Name      string         `json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Layout    LayoutSnapshot `json:"layout"`
	AutoSave  bool           `json:"auto_save"`
}

// SessionManager handles session persistence.
type SessionManager interface {
	// Save persists the current session.
	Save(name string, layout LayoutSnapshot) error

	// Load retrieves a saved session.
	Load(name string) (*Session, error)

	// Delete removes a saved session.
	Delete(name string) error

	// List returns all saved session names.
	List() ([]string, error)

	// Exists checks if a session exists.
	Exists(name string) bool

	// GetSessionDir returns the session storage directory.
	GetSessionDir() string
}

// SessionSerializer handles session serialization.
type SessionSerializer interface {
	// Serialize converts a session to bytes.
	Serialize(session *Session) ([]byte, error)

	// Deserialize converts bytes to a session.
	Deserialize(data []byte) (*Session, error)
}
