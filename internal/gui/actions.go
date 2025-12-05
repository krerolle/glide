package gui

import (
	"github.com/glide-term/glide/internal/layout"
	"github.com/glide-term/glide/internal/views"
)

// ActionHandler handles keybinding actions.
type ActionHandler struct {
	gui     *Gui
	actions map[string]func() error
}

// NewActionHandler creates a new action handler.
func NewActionHandler(gui *Gui) *ActionHandler {
	h := &ActionHandler{
		gui:     gui,
		actions: make(map[string]func() error),
	}
	h.registerDefaultActions()
	return h
}

// Register registers an action handler.
func (h *ActionHandler) Register(name string, fn func() error) {
	h.actions[name] = fn
}

// Execute runs the named action.
func (h *ActionHandler) Execute(action string) error {
	fn, ok := h.actions[action]
	if !ok {
		return nil // Ignore unknown actions
	}
	return fn()
}

// registerDefaultActions sets up the built-in actions.
func (h *ActionHandler) registerDefaultActions() {
	// Quit
	h.Register("quit", h.actionQuit)

	// Navigation
	h.Register("focus_left", h.actionFocusLeft)
	h.Register("focus_right", h.actionFocusRight)
	h.Register("focus_up", h.actionFocusUp)
	h.Register("focus_down", h.actionFocusDown)

	// Splits
	h.Register("split_horizontal", h.actionSplitHorizontal)
	h.Register("split_vertical", h.actionSplitVertical)

	// Pane management
	h.Register("close_pane", h.actionClosePane)

	// Scrolling
	h.Register("scroll_up", h.actionScrollUp)
	h.Register("scroll_down", h.actionScrollDown)
	h.Register("scroll_page_up", h.actionScrollPageUp)
	h.Register("scroll_page_down", h.actionScrollPageDown)
	h.Register("scroll_top", h.actionScrollTop)
	h.Register("scroll_bottom", h.actionScrollBottom)

	// Resize
	h.Register("resize_left", h.actionResizeLeft)
	h.Register("resize_right", h.actionResizeRight)
	h.Register("resize_up", h.actionResizeUp)
	h.Register("resize_down", h.actionResizeDown)
}

// Action implementations

func (h *ActionHandler) actionQuit() error {
	h.gui.Quit()
	return nil
}

func (h *ActionHandler) actionFocusLeft() error {
	if err := h.gui.layout.NavigateLeft(); err != nil {
		return nil // Ignore navigation errors
	}
	h.syncFocus()
	return nil
}

func (h *ActionHandler) actionFocusRight() error {
	if err := h.gui.layout.NavigateRight(); err != nil {
		return nil
	}
	h.syncFocus()
	return nil
}

func (h *ActionHandler) actionFocusUp() error {
	if err := h.gui.layout.NavigateUp(); err != nil {
		return nil
	}
	h.syncFocus()
	return nil
}

func (h *ActionHandler) actionFocusDown() error {
	if err := h.gui.layout.NavigateDown(); err != nil {
		return nil
	}
	h.syncFocus()
	return nil
}

func (h *ActionHandler) actionSplitHorizontal() error {
	// Create a pane factory adapter
	factory := &paneFactoryAdapter{pm: h.gui.paneManager}
	newPane, err := h.gui.layout.SplitHorizontal(factory)
	if err != nil {
		return err
	}

	// Update bounds for all panes
	h.gui.updatePaneBounds()

	// Focus the new pane
	h.gui.paneManager.FocusPane(newPane.ID())

	return nil
}

func (h *ActionHandler) actionSplitVertical() error {
	factory := &paneFactoryAdapter{pm: h.gui.paneManager}
	newPane, err := h.gui.layout.SplitVertical(factory)
	if err != nil {
		return err
	}

	h.gui.updatePaneBounds()
	h.gui.paneManager.FocusPane(newPane.ID())

	return nil
}

func (h *ActionHandler) actionClosePane() error {
	focusedPane := h.gui.layout.FocusedPane()
	if focusedPane == nil {
		return nil
	}

	// Try to close in layout
	if err := h.gui.layout.ClosePane(focusedPane); err != nil {
		// If it's the last pane, quit instead
		h.gui.Quit()
		return nil
	}

	// Close the actual pane
	h.gui.paneManager.ClosePane(focusedPane.ID())

	// Sync focus with layout
	h.syncFocus()

	// Update bounds
	h.gui.updatePaneBounds()

	return nil
}

func (h *ActionHandler) actionScrollUp() error {
	pane := h.gui.paneManager.FocusedPane()
	if pane != nil {
		pane.ScrollUp(h.gui.config.General.ScrollHeight)
	}
	return nil
}

func (h *ActionHandler) actionScrollDown() error {
	pane := h.gui.paneManager.FocusedPane()
	if pane != nil {
		pane.ScrollDown(h.gui.config.General.ScrollHeight)
	}
	return nil
}

func (h *ActionHandler) actionScrollPageUp() error {
	pane := h.gui.paneManager.FocusedPane()
	if pane != nil {
		pane.ScrollPageUp()
	}
	return nil
}

func (h *ActionHandler) actionScrollPageDown() error {
	pane := h.gui.paneManager.FocusedPane()
	if pane != nil {
		pane.ScrollPageDown()
	}
	return nil
}

func (h *ActionHandler) actionScrollTop() error {
	pane := h.gui.paneManager.FocusedPane()
	if pane != nil {
		pane.JumpToTop()
	}
	return nil
}

func (h *ActionHandler) actionScrollBottom() error {
	pane := h.gui.paneManager.FocusedPane()
	if pane != nil {
		pane.JumpToBottom()
	}
	return nil
}

func (h *ActionHandler) actionResizeLeft() error {
	return h.gui.layout.ResizeShrink(true, 5)
}

func (h *ActionHandler) actionResizeRight() error {
	return h.gui.layout.ResizeGrow(true, 5)
}

func (h *ActionHandler) actionResizeUp() error {
	return h.gui.layout.ResizeShrink(false, 2)
}

func (h *ActionHandler) actionResizeDown() error {
	return h.gui.layout.ResizeGrow(false, 2)
}

// syncFocus synchronizes pane manager focus with layout focus.
func (h *ActionHandler) syncFocus() {
	focusedPane := h.gui.layout.FocusedPane()
	if focusedPane != nil {
		h.gui.paneManager.FocusPane(focusedPane.ID())
	}
}

// paneFactoryAdapter adapts PaneManager to layout.PaneFactory.
type paneFactoryAdapter struct {
	pm *views.PaneManager
}

func (a *paneFactoryAdapter) CreatePane() (layout.PaneInfo, error) {
	return a.pm.CreatePane()
}
