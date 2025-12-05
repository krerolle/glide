package tabs

import (
	"errors"
	"sync"
)

// ErrNoTabs is returned when there are no tabs.
var ErrNoTabs = errors.New("no tabs")

// ErrInvalidIndex is returned when an index is out of range.
var ErrInvalidIndex = errors.New("invalid tab index")

// Manager manages an ordered list of tabs.
type Manager struct {
	mu          sync.RWMutex
	tabs        []*Tab
	activeIndex int
	onChange    func()
}

// NewManager creates a new tab manager.
func NewManager() *Manager {
	return &Manager{
		tabs:        make([]*Tab, 0),
		activeIndex: 0,
	}
}

// SetOnChange sets the callback called when tabs change.
func (m *Manager) SetOnChange(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onChange = fn
}

// notifyChange calls the onChange callback if set.
func (m *Manager) notifyChange() {
	if m.onChange != nil {
		m.onChange()
	}
}

// CreateTab creates a new tab and adds it at the end.
// Returns the new tab. The caller is responsible for setting up the PTY.
func (m *Manager) CreateTab() *Tab {
	m.mu.Lock()
	defer m.mu.Unlock()

	tab := NewTab()
	m.tabs = append(m.tabs, tab)

	// If this is the first tab, make it active
	if len(m.tabs) == 1 {
		m.activeIndex = 0
	}

	m.notifyChange()
	return tab
}

// AddTab adds an existing tab to the manager.
func (m *Manager) AddTab(tab *Tab) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tabs = append(m.tabs, tab)
	if len(m.tabs) == 1 {
		m.activeIndex = 0
	}
	m.notifyChange()
}

// CloseTab closes the tab at the given index.
// Returns ErrInvalidIndex if index is out of range.
// Returns ErrNoTabs if it was the last tab.
func (m *Manager) CloseTab(idx int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if idx < 0 || idx >= len(m.tabs) {
		return ErrInvalidIndex
	}

	// Close the tab's PTY
	tab := m.tabs[idx]
	if err := tab.Close(); err != nil {
		// Log but don't fail
	}

	// Remove from slice
	m.tabs = append(m.tabs[:idx], m.tabs[idx+1:]...)

	// Adjust active index
	if len(m.tabs) == 0 {
		m.activeIndex = 0
		m.notifyChange()
		return ErrNoTabs
	}

	if m.activeIndex >= len(m.tabs) {
		m.activeIndex = len(m.tabs) - 1
	} else if m.activeIndex > idx {
		m.activeIndex--
	}

	m.notifyChange()
	return nil
}

// CloseActive closes the currently active tab.
func (m *Manager) CloseActive() error {
	m.mu.RLock()
	idx := m.activeIndex
	m.mu.RUnlock()
	return m.CloseTab(idx)
}

// CloseByID closes the tab with the given ID.
func (m *Manager) CloseByID(tabID string) error {
	m.mu.RLock()
	idx := -1
	for i, tab := range m.tabs {
		if tab.ID == tabID {
			idx = i
			break
		}
	}
	m.mu.RUnlock()

	if idx == -1 {
		return nil // Tab already closed
	}

	return m.CloseTab(idx)
}

// NextTab activates the next tab (wraps around).
func (m *Manager) NextTab() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.tabs) <= 1 {
		return
	}

	m.activeIndex = (m.activeIndex + 1) % len(m.tabs)
	m.notifyChange()
}

// PrevTab activates the previous tab (wraps around).
func (m *Manager) PrevTab() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.tabs) <= 1 {
		return
	}

	m.activeIndex--
	if m.activeIndex < 0 {
		m.activeIndex = len(m.tabs) - 1
	}
	m.notifyChange()
}

// ActivateTab activates the tab at the given index.
func (m *Manager) ActivateTab(idx int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if idx < 0 || idx >= len(m.tabs) {
		return ErrInvalidIndex
	}

	m.activeIndex = idx
	m.notifyChange()
	return nil
}

// MoveLeft moves the active tab one position to the left.
func (m *Manager) MoveLeft() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.tabs) <= 1 || m.activeIndex == 0 {
		return
	}

	idx := m.activeIndex
	m.tabs[idx-1], m.tabs[idx] = m.tabs[idx], m.tabs[idx-1]
	m.activeIndex--
	m.notifyChange()
}

// MoveRight moves the active tab one position to the right.
func (m *Manager) MoveRight() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.tabs) <= 1 || m.activeIndex >= len(m.tabs)-1 {
		return
	}

	idx := m.activeIndex
	m.tabs[idx], m.tabs[idx+1] = m.tabs[idx+1], m.tabs[idx]
	m.activeIndex++
	m.notifyChange()
}

// RenameTab renames the tab at the given index.
func (m *Manager) RenameTab(idx int, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if idx < 0 || idx >= len(m.tabs) {
		return ErrInvalidIndex
	}

	m.tabs[idx].Rename(name)
	m.notifyChange()
	return nil
}

// RenameActive renames the currently active tab.
func (m *Manager) RenameActive(name string) error {
	m.mu.RLock()
	idx := m.activeIndex
	m.mu.RUnlock()
	return m.RenameTab(idx, name)
}

// ActiveTab returns the currently active tab.
func (m *Manager) ActiveTab() *Tab {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.tabs) == 0 {
		return nil
	}
	return m.tabs[m.activeIndex]
}

// ActiveIndex returns the index of the active tab.
func (m *Manager) ActiveIndex() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeIndex
}

// Tab returns the tab at the given index.
func (m *Manager) Tab(idx int) *Tab {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if idx < 0 || idx >= len(m.tabs) {
		return nil
	}
	return m.tabs[idx]
}

// Tabs returns all tabs.
func (m *Manager) Tabs() []*Tab {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*Tab, len(m.tabs))
	copy(result, m.tabs)
	return result
}

// Count returns the number of tabs.
func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.tabs)
}

// CloseAll closes all tabs.
func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, tab := range m.tabs {
		tab.Close()
	}
	m.tabs = make([]*Tab, 0)
	m.activeIndex = 0
}
