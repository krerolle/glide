package session

import "time"

// Session represents a saved session state.
type Session struct {
	Name           string     `json:"name"`
	Tabs           []TabState `json:"tabs"`
	ActiveTabIndex int        `json:"active_tab_index"`
	SavedAt        time.Time  `json:"saved_at"`
}

// TabState represents the saved state of a single tab.
type TabState struct {
	Name       string `json:"name"`
	CustomName bool   `json:"custom_name"`
	CWD        string `json:"cwd"`
}

// NewSession creates a new empty session.
func NewSession(name string) *Session {
	return &Session{
		Name:           name,
		Tabs:           make([]TabState, 0),
		ActiveTabIndex: 0,
		SavedAt:        time.Now(),
	}
}

// AddTab adds a tab state to the session.
func (s *Session) AddTab(tab TabState) {
	s.Tabs = append(s.Tabs, tab)
}

// TabCount returns the number of tabs in the session.
func (s *Session) TabCount() int {
	return len(s.Tabs)
}

// IsEmpty returns true if the session has no tabs.
func (s *Session) IsEmpty() bool {
	return len(s.Tabs) == 0
}
