package gui

import (
	"fmt"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/gdamore/tcell/v2/encoding"
	"github.com/glide-term/glide/internal/clipboard"
	"github.com/glide-term/glide/internal/config"
	"github.com/glide-term/glide/internal/keybindings"
	"github.com/glide-term/glide/internal/pty"
	"github.com/glide-term/glide/internal/session"
	"github.com/glide-term/glide/internal/statusbar"
	"github.com/glide-term/glide/internal/tabs"
	"github.com/glide-term/glide/internal/terminal"
)

// Gui is the main GUI controller for the tab-based terminal.
type Gui struct {
	screen         tcell.Screen
	config         *config.Config
	tabManager     *tabs.Manager
	sessionManager *session.Manager
	statusBar      *statusbar.StatusBar
	registry       *keybindings.Registry
	clipboard      clipboard.Clipboard

	mu         sync.RWMutex
	running    bool
	needRedraw bool

	// Terminal instances per tab
	terminals map[string]*terminal.Terminal
	renderer  *terminal.Renderer

	// Mouse state for selection
	lastClickTime time.Time
	clickCount    int

	onQuit func()
}

// Options holds GUI initialization options.
type Options struct {
	Config      *config.Config
	SessionName string
}

// New creates a new GUI instance.
func New(opts Options) (*Gui, error) {
	// Set encoding to UTF-8 before creating screen
	encoding.Register()

	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, fmt.Errorf("failed to create screen: %w", err)
	}

	if err := screen.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize screen: %w", err)
	}

	// Enable UTF-8 character set
	screen.SetStyle(tcell.StyleDefault.
		Background(tcell.ColorReset).
		Foreground(tcell.ColorReset))

	screen.EnableMouse()
	screen.EnablePaste()

	cfg := opts.Config
	if cfg == nil {
		cfg = config.Default()
	}

	registry := keybindings.NewRegistry()
	if err := loadKeybindingsFromConfig(registry, cfg); err != nil {
		// Fall back to default preset if config keybindings fail
		keybindings.LoadDefaultPreset(registry)
	}

	tabManager := tabs.NewManager()

	sessionName := opts.SessionName
	if sessionName == "" {
		sessionName = "main"
	}

	sessionManager := session.NewManager(tabManager, cfg.General.SessionDir)
	sessionManager.SetSessionName(sessionName)

	// Configure status bar from config
	sbPosition := statusbar.PositionBottom
	if cfg.StatusBar.Position == "top" {
		sbPosition = statusbar.PositionTop
	}

	sbColors := statusbar.DefaultColors()
	switch cfg.StatusBar.ColorScheme {
	case "gruvbox":
		sbColors = statusbar.GruvboxColors()
	case "tokyonight":
		sbColors = statusbar.TokyoNightColors()
	}

	sbConfig := statusbar.Config{
		Position:     sbPosition,
		SessionName:  sessionName,
		UseNerdFonts: cfg.StatusBar.UseNerdFonts,
		Colors:       sbColors,
	}
	sb := statusbar.New(screen, tabManager, sbConfig)

	g := &Gui{
		screen:         screen,
		config:         cfg,
		tabManager:     tabManager,
		sessionManager: sessionManager,
		statusBar:      sb,
		registry:       registry,
		clipboard:      clipboard.New(),
		terminals:      make(map[string]*terminal.Terminal),
		renderer:       terminal.NewRenderer(screen),
		running:        false,
		needRedraw:     true,
	}

	// Notify GUI when tabs change
	tabManager.SetOnChange(func() {
		g.Refresh()
	})

	return g, nil
}

// Run starts the main event loop.
func (g *Gui) Run() error {
	g.mu.Lock()
	g.running = true
	g.mu.Unlock()

	// Create initial tab
	if err := g.createNewTab(); err != nil {
		return fmt.Errorf("failed to create initial tab: %w", err)
	}

	ticker := time.NewTicker(16 * time.Millisecond) // ~60fps
	defer ticker.Stop()

	for g.isRunning() {
		// Process all pending events
		for g.screen.HasPendingEvent() {
			ev := g.screen.PollEvent()
			if ev != nil {
				g.handleEvent(ev)
			}
		}

		// Redraw if needed
		if g.needsRedraw() {
			g.draw()
		}

		// Wait for next frame
		<-ticker.C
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

// Close cleans up GUI resources.
func (g *Gui) Close() {
	g.SaveSession()
	g.tabManager.CloseAll()
	g.screen.Fini()
}

// SaveSession persists the current session state to disk.
func (g *Gui) SaveSession() error {
	return g.sessionManager.SaveSession()
}

// RestoreSession loads a previously saved session.
func (g *Gui) RestoreSession() error {
	return g.sessionManager.RestoreSession(g.sessionManager.SessionName(), func(cwd string) error {
		tab := g.tabManager.CreateTab()
		tab.UpdateCWD(cwd)

		width, height := g.screen.Size()
		_, termY0, _, termY1 := g.terminalBoundsFor(width, height)
		termHeight := termY1 - termY0
		if termHeight <= 0 {
			termHeight = height - 1
		}

		term := terminal.NewTerminal(width, termHeight, g.config.General.ScrollbackLines)
		g.terminals[tab.ID] = term

		shell := g.config.General.Shell
		p, err := pty.New(shell, cwd)
		if err != nil {
			delete(g.terminals, tab.ID)
			return err
		}

		p.Resize(uint16(termHeight), uint16(width))
		tab.SetPTY(p)

		go func(p *pty.PTY, term *terminal.Terminal, tab *tabs.Tab) {
			buf := make([]byte, 32*1024)
			for {
				n, err := p.Read(buf)
				if err != nil {
					if tab.OnExit() != nil {
						tab.OnExit()(nil)
					}
					return
				}
				if n > 0 {
					term.Write(buf[:n])
					g.Refresh()
				}
			}
		}(p, term, tab)

		return nil
	})
}

// TabManager returns the tab manager.
func (g *Gui) TabManager() *tabs.Manager {
	return g.tabManager
}

// Config returns the configuration.
func (g *Gui) Config() *config.Config {
	return g.config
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

func (g *Gui) handleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		g.handleKeyEvent(ev)
	case *tcell.EventMouse:
		g.handleMouseEvent(ev)
	case *tcell.EventResize:
		g.handleResize(ev)
	case *tcell.EventPaste:
		g.handlePaste(ev)
	}
}

func (g *Gui) handleKeyEvent(ev *tcell.EventKey) {
	// Normalize the key for lookup
	// tcell sends Ctrl+letter as KeyCtrlA-KeyCtrlZ, but we store them as
	// KeyRune with ModCtrl, so we need to convert
	key := g.normalizeKey(ev)

	if action, ok := g.registry.Lookup(key, keybindings.ModeGlobal); ok {
		g.executeAction(action)
		g.Refresh()
		return
	}

	// Otherwise, forward to active terminal
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}

	// Convert key event to bytes and send to PTY
	data := g.keyEventToBytes(ev)
	if len(data) > 0 {
		tab.Write(data)
	}
}

// normalizeKey converts tcell key events to our normalized Key format.
// tcell represents Ctrl+letter as KeyCtrlA-KeyCtrlZ, but we need to match
// against keys parsed from config which use KeyRune + ModCtrl.
func (g *Gui) normalizeKey(ev *tcell.EventKey) keybindings.Key {
	k := ev.Key()
	mod := ev.Modifiers()
	r := ev.Rune()

	// Convert KeyCtrlA-KeyCtrlZ to KeyRune + ModCtrl
	if k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ {
		letter := rune('a' + (k - tcell.KeyCtrlA))
		return keybindings.Key{
			Rune:      letter,
			Key:       tcell.KeyRune,
			Modifiers: mod | tcell.ModCtrl,
		}
	}

	return keybindings.Key{
		Rune:      r,
		Key:       k,
		Modifiers: mod,
	}
}

func (g *Gui) handleMouseEvent(ev *tcell.EventMouse) {
	x, y := ev.Position()
	buttons := ev.Buttons()

	// Get terminal bounds
	_, termY0, _, termY1 := g.terminalBounds()

	// Check if click is in terminal area
	if y < termY0 || y >= termY1 {
		return
	}

	// Convert to terminal coordinates
	termRow := y - termY0

	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}

	term := g.terminals[tab.ID]
	if term == nil {
		return
	}

	switch {
	case buttons&tcell.WheelUp != 0:
		term.ScrollUp(3)
		g.Refresh()
	case buttons&tcell.WheelDown != 0:
		term.ScrollDown(3)
		g.Refresh()
	case buttons&tcell.Button1 != 0:
		g.handleMouseClick(x, termRow, term)
	case buttons == tcell.ButtonNone:
		// Mouse up - finalize selection and copy
		sel := term.Selection()
		if sel.IsActive() {
			text := sel.GetSelectedText(func(row int) *terminal.Line {
				return term.GetLine(row)
			}, g.config.General.ScrollbackLines)
			if text != "" {
				g.clipboard.CopyPrimary(text)
			}
		}
	}
}

func (g *Gui) handleMouseClick(x, row int, term *terminal.Terminal) {
	now := time.Now()
	pos := terminal.Position{Row: row, Col: x}

	// Detect double/triple click
	if now.Sub(g.lastClickTime) < 400*time.Millisecond {
		g.clickCount++
	} else {
		g.clickCount = 1
	}
	g.lastClickTime = now

	sel := term.Selection()
	width, _ := term.Size()

	switch g.clickCount {
	case 1:
		sel.OnMouseDown(pos)
	case 2:
		sel.OnDoubleClick(pos, func(row int) *terminal.Line {
			return term.GetLine(row)
		})
	case 3:
		sel.OnTripleClick(pos, width)
		g.clickCount = 0
	}

	g.Refresh()
}

func (g *Gui) handleResize(ev *tcell.EventResize) {
	g.screen.Sync()
	width, height := ev.Size()

	// Resize all terminals
	_, termY0, _, termY1 := g.terminalBoundsFor(width, height)
	termHeight := termY1 - termY0

	for _, term := range g.terminals {
		term.Resize(width, termHeight)
	}

	// Resize PTYs
	for _, tab := range g.tabManager.Tabs() {
		if p, ok := tab.PTY().(*pty.PTY); ok {
			p.Resize(uint16(termHeight), uint16(width))
		}
	}

	g.Refresh()
}

func (g *Gui) handlePaste(ev *tcell.EventPaste) {
	// Get pasted text
	// Note: tcell.EventPaste doesn't directly give us the text
	// We need to use the clipboard instead
	if text, err := g.clipboard.Paste(); err == nil && text != "" {
		tab := g.tabManager.ActiveTab()
		if tab != nil {
			tab.Write([]byte(text))
		}
	}
}

func (g *Gui) executeAction(action string) {
	switch action {
	case "new_tab":
		g.createNewTab()
	case "close_tab":
		g.closeCurrentTab()
	case "next_tab":
		g.tabManager.NextTab()
	case "prev_tab":
		g.tabManager.PrevTab()
	case "move_tab_left":
		g.tabManager.MoveLeft()
	case "move_tab_right":
		g.tabManager.MoveRight()
	case "rename_tab":
		// TODO: Implement inline rename
	case "scroll_page_up":
		g.scrollPageUp()
	case "scroll_page_down":
		g.scrollPageDown()
	case "scroll_top":
		g.scrollTop()
	case "scroll_bottom":
		g.scrollBottom()
	case "save_session":
		// TODO: Implement session save
	case "show_help":
		// TODO: Implement help display
	}
}

func (g *Gui) createNewTab() error {
	tab := g.tabManager.CreateTab()

	width, height := g.screen.Size()
	_, termY0, _, termY1 := g.terminalBoundsFor(width, height)
	termHeight := termY1 - termY0
	if termHeight <= 0 {
		termHeight = height - 1
	}

	// Create terminal emulator for this tab
	term := terminal.NewTerminal(width, termHeight, g.config.General.ScrollbackLines)
	g.terminals[tab.ID] = term

	// Create PTY
	shell := g.config.General.Shell
	p, err := pty.New(shell, tab.CWD)
	if err != nil {
		delete(g.terminals, tab.ID)
		return fmt.Errorf("failed to create PTY: %w", err)
	}

	p.Resize(uint16(termHeight), uint16(width))
	tab.SetPTY(p)

	// Set up output handler - THIS IS CRITICAL for displaying content
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := p.Read(buf)
			if err != nil {
				// PTY closed
				if tab.OnExit() != nil {
					tab.OnExit()(nil)
				}
				return
			}
			if n > 0 {
				term.Write(buf[:n])
				g.Refresh()
			}
		}
	}()

	return nil
}

func (g *Gui) closeCurrentTab() {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}

	// Clean up terminal
	delete(g.terminals, tab.ID)

	// Close the tab (this also closes the PTY)
	if err := g.tabManager.CloseActive(); err == tabs.ErrNoTabs {
		// Last tab closed, quit
		g.Quit()
	}
}

func (g *Gui) scrollPageUp() {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}
	if term := g.terminals[tab.ID]; term != nil {
		_, height := term.Size()
		term.ScrollUp(height / 2)
		g.Refresh()
	}
}

func (g *Gui) scrollPageDown() {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}
	if term := g.terminals[tab.ID]; term != nil {
		_, height := term.Size()
		term.ScrollDown(height / 2)
		g.Refresh()
	}
}

func (g *Gui) scrollTop() {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}
	if term := g.terminals[tab.ID]; term != nil {
		term.ScrollToTop()
		g.Refresh()
	}
}

func (g *Gui) scrollBottom() {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}
	if term := g.terminals[tab.ID]; term != nil {
		term.ScrollToBottom()
		g.Refresh()
	}
}

func (g *Gui) terminalBounds() (x0, y0, x1, y1 int) {
	width, height := g.screen.Size()
	return g.terminalBoundsFor(width, height)
}

func (g *Gui) terminalBoundsFor(width, height int) (x0, y0, x1, y1 int) {
	if g.statusBar.Position() == statusbar.PositionTop {
		return 0, 1, width, height
	}
	return 0, 0, width, height - 1
}

func (g *Gui) draw() {
	g.mu.Lock()
	g.needRedraw = false
	g.mu.Unlock()

	g.screen.Clear()

	// Draw terminal content
	g.drawTerminal()

	// Draw status bar
	g.drawStatusBar()

	g.screen.Show()
}

func (g *Gui) drawTerminal() {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}

	term := g.terminals[tab.ID]
	if term == nil {
		return
	}

	x0, y0, x1, y1 := g.terminalBounds()
	g.renderer.Render(term, x0, y0, x1, y1, true)

	// Draw scroll indicator if scrolled
	if term.ScrollOffset() > 0 {
		g.renderer.RenderScrollIndicator(term, x1-1, y0, y1)
	}
}

func (g *Gui) drawStatusBar() {
	width, height := g.screen.Size()
	y := g.statusBar.GetY(height)
	g.statusBar.Render(width, y)
}

// keyEventToBytes converts a tcell key event to terminal input bytes.
func (g *Gui) keyEventToBytes(ev *tcell.EventKey) []byte {
	// Handle special keys
	switch ev.Key() {
	case tcell.KeyRune:
		return []byte(string(ev.Rune()))
	case tcell.KeyEnter:
		return []byte{'\r'}
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return []byte{0x7f}
	case tcell.KeyTab:
		return []byte{'\t'}
	case tcell.KeyEscape:
		return []byte{0x1b}
	case tcell.KeyUp:
		return []byte{0x1b, '[', 'A'}
	case tcell.KeyDown:
		return []byte{0x1b, '[', 'B'}
	case tcell.KeyRight:
		return []byte{0x1b, '[', 'C'}
	case tcell.KeyLeft:
		return []byte{0x1b, '[', 'D'}
	case tcell.KeyHome:
		return []byte{0x1b, '[', 'H'}
	case tcell.KeyEnd:
		return []byte{0x1b, '[', 'F'}
	case tcell.KeyPgUp:
		return []byte{0x1b, '[', '5', '~'}
	case tcell.KeyPgDn:
		return []byte{0x1b, '[', '6', '~'}
	case tcell.KeyInsert:
		return []byte{0x1b, '[', '2', '~'}
	case tcell.KeyDelete:
		return []byte{0x1b, '[', '3', '~'}
	case tcell.KeyF1:
		return []byte{0x1b, 'O', 'P'}
	case tcell.KeyF2:
		return []byte{0x1b, 'O', 'Q'}
	case tcell.KeyF3:
		return []byte{0x1b, 'O', 'R'}
	case tcell.KeyF4:
		return []byte{0x1b, 'O', 'S'}
	case tcell.KeyF5:
		return []byte{0x1b, '[', '1', '5', '~'}
	case tcell.KeyF6:
		return []byte{0x1b, '[', '1', '7', '~'}
	case tcell.KeyF7:
		return []byte{0x1b, '[', '1', '8', '~'}
	case tcell.KeyF8:
		return []byte{0x1b, '[', '1', '9', '~'}
	case tcell.KeyF9:
		return []byte{0x1b, '[', '2', '0', '~'}
	case tcell.KeyF10:
		return []byte{0x1b, '[', '2', '1', '~'}
	case tcell.KeyF11:
		return []byte{0x1b, '[', '2', '3', '~'}
	case tcell.KeyF12:
		return []byte{0x1b, '[', '2', '4', '~'}
	case tcell.KeyCtrlSpace:
		return []byte{0x00}
	default:
		// Handle Ctrl+letter
		if ev.Key() >= tcell.KeyCtrlA && ev.Key() <= tcell.KeyCtrlZ {
			return []byte{byte(ev.Key() - tcell.KeyCtrlA + 1)}
		}
	}

	return nil
}

// loadKeybindingsFromConfig loads keybindings from configuration.
func loadKeybindingsFromConfig(registry *keybindings.Registry, cfg *config.Config) error {
	// Tab keybindings from config
	tabBindings := map[string]string{
		cfg.Keybindings.Tabs.NewTab:    "new_tab",
		cfg.Keybindings.Tabs.CloseTab:  "close_tab",
		cfg.Keybindings.Tabs.NextTab:   "next_tab",
		cfg.Keybindings.Tabs.PrevTab:   "prev_tab",
		cfg.Keybindings.Tabs.MoveLeft:  "move_tab_left",
		cfg.Keybindings.Tabs.MoveRight: "move_tab_right",
		cfg.Keybindings.Tabs.RenameTab: "rename_tab",
	}

	for keyStr, action := range tabBindings {
		if keyStr == "" {
			continue
		}
		if err := registry.RegisterFromString(keyStr, keybindings.ModeGlobal, action, ""); err != nil {
			return err
		}
	}

	// Global keybindings from config
	for keyStr, action := range cfg.Keybindings.Global {
		if keyStr == "" {
			continue
		}
		if err := registry.RegisterFromString(keyStr, keybindings.ModeGlobal, action, ""); err != nil {
			return err
		}
	}

	return nil
}
