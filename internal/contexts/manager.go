package contexts

import (
	"sync"

	"github.com/gdamore/tcell/v2"
)

// Mode represents the current input mode.
type Mode int

const (
	// ModeNormal is the default input mode.
	ModeNormal Mode = iota
	// ModeCopy is the selection/copy mode.
	ModeCopy
	// ModeResize is the pane resize mode.
	ModeResize
)

// String returns the string representation of Mode.
func (m Mode) String() string {
	switch m {
	case ModeNormal:
		return "NORMAL"
	case ModeCopy:
		return "COPY"
	case ModeResize:
		return "RESIZE"
	default:
		return "UNKNOWN"
	}
}

// Context defines the interface for input handling contexts.
type Context interface {
	// Mode returns the context's mode.
	Mode() Mode

	// HandleKey processes a key event and returns true if handled.
	HandleKey(ev *tcell.EventKey) bool

	// OnEnter is called when entering this context.
	OnEnter()

	// OnExit is called when leaving this context.
	OnExit()
}

// ContextHandler provides callback hooks for context actions.
type ContextHandler interface {
	// FocusedPaneWrite writes to the focused pane.
	FocusedPaneWrite(data []byte) error

	// ExecuteAction executes a named action.
	ExecuteAction(action string) error

	// RequestMode requests a mode change.
	RequestMode(mode Mode)
}

// Manager manages the context stack and mode transitions.
type Manager struct {
	mu           sync.RWMutex
	contexts     map[Mode]Context
	current      Mode
	handler      ContextHandler
	onModeChange func(Mode)
}

// NewManager creates a new context manager.
func NewManager(handler ContextHandler) *Manager {
	m := &Manager{
		contexts: make(map[Mode]Context),
		current:  ModeNormal,
		handler:  handler,
	}
	return m
}

// RegisterContext registers a context for a mode.
func (m *Manager) RegisterContext(ctx Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.contexts[ctx.Mode()] = ctx
}

// CurrentMode returns the current mode.
func (m *Manager) CurrentMode() Mode {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

// CurrentContext returns the current active context.
func (m *Manager) CurrentContext() Context {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.contexts[m.current]
}

// SetMode changes the current mode.
func (m *Manager) SetMode(mode Mode) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.current == mode {
		return
	}

	// Exit current context
	if currentCtx, ok := m.contexts[m.current]; ok {
		currentCtx.OnExit()
	}

	// Enter new context
	m.current = mode
	if newCtx, ok := m.contexts[mode]; ok {
		newCtx.OnEnter()
	}

	// Notify listener
	if m.onModeChange != nil {
		m.onModeChange(mode)
	}
}

// OnModeChange sets a callback for mode changes.
func (m *Manager) OnModeChange(fn func(Mode)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onModeChange = fn
}

// HandleKey dispatches key events to the current context.
func (m *Manager) HandleKey(ev *tcell.EventKey) bool {
	m.mu.RLock()
	ctx, ok := m.contexts[m.current]
	m.mu.RUnlock()

	if !ok {
		return false
	}

	return ctx.HandleKey(ev)
}

// Handler returns the context handler.
func (m *Manager) Handler() ContextHandler {
	return m.handler
}
