package views

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/glide-term/glide/internal/layout"
	"github.com/glide-term/glide/internal/pty"
	"github.com/glide-term/glide/internal/scrollback"
	"github.com/google/uuid"
)

// PaneMode represents the current input mode of a pane.
type PaneMode int

const (
	// PaneModeNormal is the default input mode.
	PaneModeNormal PaneMode = iota
	// PaneModeCopy is the selection/copy mode.
	PaneModeCopy
	// PaneModeResize is the pane resize mode.
	PaneModeResize
)

// String returns the string representation of PaneMode.
func (m PaneMode) String() string {
	switch m {
	case PaneModeNormal:
		return "normal"
	case PaneModeCopy:
		return "copy"
	case PaneModeResize:
		return "resize"
	default:
		return "unknown"
	}
}

// Pane represents a terminal session within a screen region.
type Pane struct {
	id       string
	shell    *pty.Shell
	buffer   *scrollback.Buffer
	viewport *scrollback.Viewport
	cwd      string
	title    string
	mode     PaneMode
	focused  bool
	bounds   layout.Rectangle

	mu sync.RWMutex

	// Output channel for notifying GUI of new content
	onOutput func()
}

// PaneConfig holds configuration for creating a new pane.
type PaneConfig struct {
	Shell           string
	CWD             string
	ScrollbackLines int
	OnOutput        func()
}

// DefaultPaneConfig returns the default pane configuration.
func DefaultPaneConfig() PaneConfig {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	cwd, _ := os.Getwd()
	if cwd == "" {
		cwd = os.Getenv("HOME")
	}
	return PaneConfig{
		Shell:           shell,
		CWD:             cwd,
		ScrollbackLines: 10000,
	}
}

// NewPane creates a new terminal pane.
func NewPane(config PaneConfig) (*Pane, error) {
	spawner := pty.NewSpawner()
	shell, err := pty.NewShell(spawner, config.Shell, config.CWD)
	if err != nil {
		return nil, fmt.Errorf("failed to spawn shell: %w", err)
	}

	buffer := scrollback.NewBuffer(config.ScrollbackLines)
	viewport := scrollback.NewViewport(buffer, 24) // Default height, will be resized

	p := &Pane{
		id:       uuid.New().String(),
		shell:    shell,
		buffer:   buffer,
		viewport: viewport,
		cwd:      config.CWD,
		title:    config.Shell,
		mode:     PaneModeNormal,
		focused:  false,
		onOutput: config.OnOutput,
	}

	// Start reading from PTY
	go p.readLoop()

	return p, nil
}

// ID returns the unique pane identifier.
func (p *Pane) ID() string {
	return p.id
}

// CWD returns the current working directory.
func (p *Pane) CWD() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.cwd
}

// SetCWD sets the current working directory.
func (p *Pane) SetCWD(cwd string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cwd = cwd
}

// Title returns the pane title.
func (p *Pane) Title() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.title
}

// SetTitle sets the pane title.
func (p *Pane) SetTitle(title string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.title = title
}

// Mode returns the current pane mode.
func (p *Pane) Mode() PaneMode {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.mode
}

// SetMode changes the pane mode.
func (p *Pane) SetMode(mode PaneMode) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = mode
}

// IsFocused returns whether this pane has input focus.
func (p *Pane) IsFocused() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.focused
}

// SetFocused sets the focus state.
func (p *Pane) SetFocused(focused bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.focused = focused
}

// Bounds returns the pane bounds.
func (p *Pane) Bounds() layout.Rectangle {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.bounds
}

// SetBounds sets the pane bounds and resizes the PTY.
func (p *Pane) SetBounds(bounds layout.Rectangle) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.bounds = bounds

	// Update viewport height
	p.viewport.SetHeight(bounds.Height())

	// Resize PTY
	if p.shell != nil {
		if err := p.shell.Resize(bounds.Width(), bounds.Height()); err != nil {
			return fmt.Errorf("failed to resize PTY: %w", err)
		}
	}

	return nil
}

// Write sends input to the shell.
func (p *Pane) Write(data []byte) (int, error) {
	p.mu.RLock()
	shell := p.shell
	p.mu.RUnlock()

	if shell == nil {
		return 0, fmt.Errorf("shell not running")
	}

	return shell.Write(data)
}

// WriteString sends string input to the shell.
func (p *Pane) WriteString(s string) (int, error) {
	return p.Write([]byte(s))
}

// Close terminates the shell and cleans up.
func (p *Pane) Close() error {
	p.mu.Lock()
	shell := p.shell
	p.shell = nil
	p.mu.Unlock()

	if shell != nil {
		return shell.Close()
	}
	return nil
}

// Buffer returns the scrollback buffer.
func (p *Pane) Buffer() *scrollback.Buffer {
	return p.buffer
}

// Viewport returns the viewport state.
func (p *Pane) Viewport() *scrollback.Viewport {
	return p.viewport
}

// VisibleLines returns the currently visible lines.
func (p *Pane) VisibleLines() []scrollback.Line {
	return p.viewport.VisibleLines()
}

// ScrollUp scrolls the viewport up.
func (p *Pane) ScrollUp(lines int) {
	p.viewport.ScrollUp(lines)
}

// ScrollDown scrolls the viewport down.
func (p *Pane) ScrollDown(lines int) {
	p.viewport.ScrollDown(lines)
}

// ScrollPageUp scrolls up by a page.
func (p *Pane) ScrollPageUp() {
	p.viewport.ScrollPageUp()
}

// ScrollPageDown scrolls down by a page.
func (p *Pane) ScrollPageDown() {
	p.viewport.ScrollPageDown()
}

// JumpToTop scrolls to the top of the buffer.
func (p *Pane) JumpToTop() {
	p.viewport.JumpToTop()
}

// JumpToBottom scrolls to the bottom of the buffer.
func (p *Pane) JumpToBottom() {
	p.viewport.JumpToBottom()
}

// IsAtBottom returns whether the viewport is at the bottom.
func (p *Pane) IsAtBottom() bool {
	return p.viewport.AtBottom()
}

// Follow enables auto-scroll to follow new output.
func (p *Pane) Follow() {
	p.viewport.Follow()
}

// readLoop continuously reads from the PTY and appends to the buffer.
func (p *Pane) readLoop() {
	buf := make([]byte, 4096)
	for {
		p.mu.RLock()
		shell := p.shell
		p.mu.RUnlock()

		if shell == nil {
			return
		}

		n, err := shell.Read(buf)
		if err != nil {
			if err != io.EOF {
				// Log error but don't crash
			}
			return
		}

		if n > 0 {
			// Append to buffer (each chunk as a line for now)
			// TODO: Proper line parsing with ANSI codes
			p.buffer.Append(scrollback.Line{Content: string(buf[:n])})

			// Notify GUI of new content
			if p.onOutput != nil {
				p.onOutput()
			}
		}
	}
}

// IsRunning returns whether the shell is still running.
func (p *Pane) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.shell != nil
}

// PaneManager manages pane creation and lifecycle.
type PaneManager struct {
	panes       map[string]*Pane
	focusedPane *Pane
	config      PaneConfig
	mu          sync.RWMutex
}

// NewPaneManager creates a new pane manager.
func NewPaneManager(config PaneConfig) *PaneManager {
	return &PaneManager{
		panes:  make(map[string]*Pane),
		config: config,
	}
}

// CreatePane creates a new pane.
func (m *PaneManager) CreatePane() (*Pane, error) {
	pane, err := NewPane(m.config)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.panes[pane.ID()] = pane
	if m.focusedPane == nil {
		m.focusedPane = pane
		pane.SetFocused(true)
	}
	m.mu.Unlock()

	return pane, nil
}

// GetPane returns a pane by ID.
func (m *PaneManager) GetPane(id string) (*Pane, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	pane, ok := m.panes[id]
	return pane, ok
}

// ClosePane closes and removes a pane.
func (m *PaneManager) ClosePane(id string) error {
	m.mu.Lock()
	pane, ok := m.panes[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("pane not found: %s", id)
	}
	delete(m.panes, id)

	// Update focused pane if needed
	if m.focusedPane == pane {
		m.focusedPane = nil
		for _, p := range m.panes {
			m.focusedPane = p
			p.SetFocused(true)
			break
		}
	}
	m.mu.Unlock()

	return pane.Close()
}

// FocusPane sets focus to the specified pane.
func (m *PaneManager) FocusPane(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	pane, ok := m.panes[id]
	if !ok {
		return fmt.Errorf("pane not found: %s", id)
	}

	if m.focusedPane != nil {
		m.focusedPane.SetFocused(false)
	}

	m.focusedPane = pane
	pane.SetFocused(true)

	return nil
}

// FocusedPane returns the currently focused pane.
func (m *PaneManager) FocusedPane() *Pane {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.focusedPane
}

// AllPanes returns all active panes.
func (m *PaneManager) AllPanes() []*Pane {
	m.mu.RLock()
	defer m.mu.RUnlock()

	panes := make([]*Pane, 0, len(m.panes))
	for _, p := range m.panes {
		panes = append(panes, p)
	}
	return panes
}

// PaneCount returns the number of panes.
func (m *PaneManager) PaneCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.panes)
}

// CloseAll closes all panes.
func (m *PaneManager) CloseAll() {
	m.mu.Lock()
	panes := m.panes
	m.panes = make(map[string]*Pane)
	m.focusedPane = nil
	m.mu.Unlock()

	for _, pane := range panes {
		pane.Close()
	}
}
