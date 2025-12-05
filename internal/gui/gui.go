package gui

import (
	"fmt"
	"sync"

	"github.com/gdamore/tcell/v2"
	"github.com/glide-term/glide/internal/config"
	"github.com/glide-term/glide/internal/contexts"
	"github.com/glide-term/glide/internal/keybindings"
	"github.com/glide-term/glide/internal/layout"
	"github.com/glide-term/glide/internal/views"
)

// Gui is the main GUI controller.
type Gui struct {
	screen      tcell.Screen
	config      *config.Config
	layout      *layout.Layout
	paneManager *views.PaneManager
	registry    *keybindings.Registry
	contexts    *contexts.Manager
	actions     *ActionHandler

	mu         sync.RWMutex
	running    bool
	needRedraw bool

	onQuit func()
}

// Options holds GUI initialization options.
type Options struct {
	Config *config.Config
}

// New creates a new GUI instance.
func New(opts Options) (*Gui, error) {
	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, fmt.Errorf("failed to create screen: %w", err)
	}

	if err := screen.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize screen: %w", err)
	}

	screen.EnableMouse()

	cfg := opts.Config
	if cfg == nil {
		cfg = config.Default()
	}

	registry := keybindings.NewRegistry()
	keybindings.LoadDefaultPreset(registry)

	paneConfig := views.PaneConfig{
		Shell:           cfg.General.Shell,
		CWD:             "",
		ScrollbackLines: cfg.General.ScrollbackLines,
	}
	paneManager := views.NewPaneManager(paneConfig)

	g := &Gui{
		screen:      screen,
		config:      cfg,
		paneManager: paneManager,
		registry:    registry,
		running:     false,
		needRedraw:  true,
	}

	g.actions = NewActionHandler(g)
	g.contexts = contexts.NewManager(g)
	normalCtx := contexts.NewNormalContext(g.contexts, registry)
	g.contexts.RegisterContext(normalCtx)

	return g, nil
}

// Run starts the main event loop.
func (g *Gui) Run() error {
	g.mu.Lock()
	g.running = true
	g.mu.Unlock()

	initialPane, err := g.paneManager.CreatePane()
	if err != nil {
		return fmt.Errorf("failed to create initial pane: %w", err)
	}

	width, height := g.screen.Size()
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: width, Y1: height - 1}
	g.layout = layout.NewLayout(initialPane, bounds)
	initialPane.SetBounds(bounds)

	for g.isRunning() {
		g.processEvents()
		if g.needsRedraw() {
			g.draw()
		}
	}

	return nil
}

// Quit signals the GUI to exit.
func (g *Gui) Quit() {
	g.mu.Lock()
	g.running = false
	g.mu.Unlock()

	if g.onQuit != nil {
		g.onQuit()
	}
}

// OnQuit sets a callback for when the GUI quits.
func (g *Gui) OnQuit(fn func()) {
	g.onQuit = fn
}

// Refresh forces a screen redraw.
func (g *Gui) Refresh() {
	g.mu.Lock()
	g.needRedraw = true
	g.mu.Unlock()
}

// Size returns the current terminal dimensions.
func (g *Gui) Size() (width, height int) {
	return g.screen.Size()
}

// Layout returns the current layout.
func (g *Gui) Layout() *layout.Layout {
	return g.layout
}

// PaneManager returns the pane manager.
func (g *Gui) PaneManager() *views.PaneManager {
	return g.paneManager
}

// Registry returns the keybinding registry.
func (g *Gui) Registry() *keybindings.Registry {
	return g.registry
}

// Config returns the configuration.
func (g *Gui) Config() *config.Config {
	return g.config
}

// Close cleans up GUI resources.
func (g *Gui) Close() {
	g.paneManager.CloseAll()
	g.screen.Fini()
}

// FocusedPaneWrite writes data to the focused pane.
func (g *Gui) FocusedPaneWrite(data []byte) error {
	pane := g.paneManager.FocusedPane()
	if pane == nil {
		return fmt.Errorf("no focused pane")
	}
	_, err := pane.Write(data)
	return err
}

// ExecuteAction executes a named action.
func (g *Gui) ExecuteAction(action string) error {
	return g.actions.Execute(action)
}

// RequestMode requests a mode change.
func (g *Gui) RequestMode(mode contexts.Mode) {
	g.contexts.SetMode(mode)
}

func (g *Gui) isRunning() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.running
}

func (g *Gui) needsRedraw() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.needRedraw
}

func (g *Gui) processEvents() {
	if !g.screen.HasPendingEvent() {
		return
	}

	ev := g.screen.PollEvent()
	if ev == nil {
		return
	}

	switch ev := ev.(type) {
	case *tcell.EventKey:
		g.handleKeyEvent(ev)
	case *tcell.EventMouse:
		g.handleMouseEvent(ev)
	case *tcell.EventResize:
		g.handleResize(ev)
	}
}

func (g *Gui) handleKeyEvent(ev *tcell.EventKey) {
	g.contexts.HandleKey(ev)
	g.Refresh()
}

func (g *Gui) handleMouseEvent(ev *tcell.EventMouse) {
	x, y := ev.Position()
	buttons := ev.Buttons()

	switch {
	case buttons&tcell.WheelUp != 0:
		if pane := g.paneAtPosition(x, y); pane != nil {
			pane.ScrollUp(g.config.General.ScrollHeight)
			g.Refresh()
		}
	case buttons&tcell.WheelDown != 0:
		if pane := g.paneAtPosition(x, y); pane != nil {
			pane.ScrollDown(g.config.General.ScrollHeight)
			g.Refresh()
		}
	case buttons&tcell.Button1 != 0:
		if paneInfo := g.layout.FindPaneAt(x, y); paneInfo != nil {
			g.paneManager.FocusPane(paneInfo.ID())
			g.layout.SetFocusedPane(paneInfo)
			g.Refresh()
		}
	}
}

func (g *Gui) handleResize(ev *tcell.EventResize) {
	g.screen.Sync()
	width, height := ev.Size()

	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: width, Y1: height - 1}
	g.layout.SetBounds(bounds)
	g.layout.Recalculate()
	g.updatePaneBounds()
	g.Refresh()
}

func (g *Gui) paneAtPosition(x, y int) *views.Pane {
	paneInfo := g.layout.FindPaneAt(x, y)
	if paneInfo == nil {
		return nil
	}
	pane, _ := g.paneManager.GetPane(paneInfo.ID())
	return pane
}

func (g *Gui) updatePaneBounds() {
	for _, paneInfo := range g.layout.AllPanes() {
		node := g.layout.FindNode(paneInfo)
		if node == nil {
			continue
		}
		pane, ok := g.paneManager.GetPane(paneInfo.ID())
		if !ok {
			continue
		}
		pane.SetBounds(node.Bounds())
	}
}

func (g *Gui) draw() {
	g.mu.Lock()
	g.needRedraw = false
	g.mu.Unlock()

	g.screen.Clear()
	g.drawPanes()
	g.drawStatusBar()
	g.screen.Show()
}

func (g *Gui) drawPanes() {
	for _, paneInfo := range g.layout.AllPanes() {
		pane, ok := g.paneManager.GetPane(paneInfo.ID())
		if !ok {
			continue
		}
		g.drawPane(pane)
	}
}

func (g *Gui) drawPane(pane *views.Pane) {
	bounds := pane.Bounds()
	style := tcell.StyleDefault

	if pane.IsFocused() {
		g.drawBorder(bounds, tcell.StyleDefault.Foreground(tcell.ColorGreen))
	} else {
		g.drawBorder(bounds, tcell.StyleDefault.Foreground(tcell.ColorGray))
	}

	contentBounds := layout.Rectangle{
		X0: bounds.X0 + 1,
		Y0: bounds.Y0 + 1,
		X1: bounds.X1 - 1,
		Y1: bounds.Y1 - 1,
	}

	lines := pane.VisibleLines()
	for i, line := range lines {
		y := contentBounds.Y0 + i
		if y >= contentBounds.Y1 {
			break
		}
		g.drawText(contentBounds.X0, y, contentBounds.Width(), line.Content, style)
	}
}

func (g *Gui) drawBorder(bounds layout.Rectangle, style tcell.Style) {
	for x := bounds.X0; x < bounds.X1; x++ {
		g.screen.SetContent(x, bounds.Y0, tcell.RuneHLine, nil, style)
		g.screen.SetContent(x, bounds.Y1-1, tcell.RuneHLine, nil, style)
	}
	for y := bounds.Y0; y < bounds.Y1; y++ {
		g.screen.SetContent(bounds.X0, y, tcell.RuneVLine, nil, style)
		g.screen.SetContent(bounds.X1-1, y, tcell.RuneVLine, nil, style)
	}
	g.screen.SetContent(bounds.X0, bounds.Y0, tcell.RuneULCorner, nil, style)
	g.screen.SetContent(bounds.X1-1, bounds.Y0, tcell.RuneURCorner, nil, style)
	g.screen.SetContent(bounds.X0, bounds.Y1-1, tcell.RuneLLCorner, nil, style)
	g.screen.SetContent(bounds.X1-1, bounds.Y1-1, tcell.RuneLRCorner, nil, style)
}

func (g *Gui) drawText(x, y, maxWidth int, text string, style tcell.Style) {
	col := 0
	for _, r := range text {
		if col >= maxWidth {
			break
		}
		if r == '\n' || r == '\r' {
			continue
		}
		g.screen.SetContent(x+col, y, r, nil, style)
		col++
	}
}

func (g *Gui) drawStatusBar() {
	width, height := g.screen.Size()
	y := height - 1
	style := tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorWhite)

	for x := 0; x < width; x++ {
		g.screen.SetContent(x, y, ' ', nil, style)
	}

	mode := g.contexts.CurrentMode().String()
	paneCount := g.paneManager.PaneCount()
	focusedPane := g.paneManager.FocusedPane()

	var title string
	if focusedPane != nil {
		title = focusedPane.Title()
	}

	status := fmt.Sprintf(" [%s] Panes: %d | %s ", mode, paneCount, title)
	g.drawText(0, y, width, status, style)
}
