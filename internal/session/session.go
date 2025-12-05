package session

import (
	"fmt"
	"time"

	"github.com/glide-term/glide/internal/tabs"
)

// Manager handles session save and restore operations.
type Manager struct {
	serializer  *Serializer
	tabManager  *tabs.Manager
	sessionName string
	autoSave    bool
}

// NewManager creates a new session manager.
func NewManager(tabManager *tabs.Manager, sessionDir string) *Manager {
	return &Manager{
		serializer:  NewSerializer(sessionDir),
		tabManager:  tabManager,
		sessionName: "main",
		autoSave:    true,
	}
}

// SetSessionName sets the current session name.
func (m *Manager) SetSessionName(name string) {
	m.sessionName = name
}

// SessionName returns the current session name.
func (m *Manager) SessionName() string {
	return m.sessionName
}

// SetAutoSave enables or disables auto-save on exit.
func (m *Manager) SetAutoSave(enabled bool) {
	m.autoSave = enabled
}

// AutoSaveEnabled returns whether auto-save is enabled.
func (m *Manager) AutoSaveEnabled() bool {
	return m.autoSave
}

// SaveSession saves the current tab state to a session file.
func (m *Manager) SaveSession() error {
	return m.SaveSessionAs(m.sessionName)
}

// SaveSessionAs saves the current tab state with a specific name.
func (m *Manager) SaveSessionAs(name string) error {
	session := &Session{
		Name:           name,
		Tabs:           make([]TabState, 0),
		ActiveTabIndex: m.tabManager.ActiveIndex(),
		SavedAt:        time.Now(),
	}

	for _, tab := range m.tabManager.Tabs() {
		state := TabState{
			Name:       tab.Name,
			CustomName: tab.CustomName,
			CWD:        tab.CWD,
		}
		session.Tabs = append(session.Tabs, state)
	}

	if err := m.serializer.Save(session); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	return nil
}

// LoadSession loads a session and returns it (does not restore tabs).
func (m *Manager) LoadSession(name string) (*Session, error) {
	session, err := m.serializer.Load(name)
	if err != nil {
		return nil, fmt.Errorf("failed to load session: %w", err)
	}
	return session, nil
}

// RestoreSession loads and restores tabs from a session.
// The createTab callback should create a new tab with the given CWD.
func (m *Manager) RestoreSession(name string, createTab func(cwd string) error) error {
	session, err := m.LoadSession(name)
	if err != nil {
		return err
	}

	if session.IsEmpty() {
		return fmt.Errorf("session is empty: %s", name)
	}

	// Create tabs from saved state
	for i, tabState := range session.Tabs {
		if err := createTab(tabState.CWD); err != nil {
			return fmt.Errorf("failed to create tab %d: %w", i, err)
		}

		// Set custom name if applicable
		if tabState.CustomName && tabState.Name != "" {
			m.tabManager.RenameTab(i, tabState.Name)
		}
	}

	// Activate the previously active tab
	if session.ActiveTabIndex >= 0 && session.ActiveTabIndex < m.tabManager.Count() {
		m.tabManager.ActivateTab(session.ActiveTabIndex)
	}

	m.sessionName = name
	return nil
}

// DeleteSession removes a saved session.
func (m *Manager) DeleteSession(name string) error {
	return m.serializer.Delete(name)
}

// SessionExists checks if a session exists.
func (m *Manager) SessionExists(name string) bool {
	return m.serializer.Exists(name)
}

// ListSessions returns all saved session names.
func (m *Manager) ListSessions() ([]string, error) {
	return m.serializer.List()
}

// OnExit should be called when the application exits.
// It saves the session if auto-save is enabled.
func (m *Manager) OnExit() error {
	if m.autoSave && m.tabManager.Count() > 0 {
		return m.SaveSession()
	}
	return nil
}
