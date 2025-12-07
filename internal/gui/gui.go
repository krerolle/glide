package gui

import (
	"fmt"
	"os"
	"sync"
	"time"
	"unicode"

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

// debugMode is true when GLIDE_DEBUG=1 environment variable is set
var debugMode = os.Getenv("GLIDE_DEBUG") == "1"
var debugFile *os.File

func init() {
	if debugMode {
		var err error
		debugFile, err = os.OpenFile("/tmp/glide-debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			debugFile = nil
		}
	}
}

// debugLog logs a message to /tmp/glide-debug.log if debug mode is enabled
func debugLog(format string, args ...interface{}) {
	if debugMode && debugFile != nil {
		fmt.Fprintf(debugFile, "[GLIDE_DEBUG] "+format+"\n", args...)
		debugFile.Sync()
	}
}

// Gui is the main GUI controller for the tab-based terminal.
type Gui struct {
	screen         tcell.Screen
	config         *config.Config
	configLoader   *config.Loader
	tabManager     *tabs.Manager
	sessionManager *session.Manager
	statusBar      *statusbar.StatusBar
	registry       *keybindings.Registry
	clipboard      clipboard.Clipboard
	osc52          *clipboard.OSC52Writer // For copying via terminal escape sequences
	chordHandler   *keybindings.ChordHandler

	mu         sync.RWMutex
	running    bool
	needRedraw bool

	// Terminal instances per tab
	terminals map[string]*terminal.Terminal
	renderer  *terminal.Renderer

	// Mouse state for selection
	lastClickTime  time.Time
	clickCount     int
	mousePressed   bool              // Track if left mouse button is currently pressed
	lastMousePos   terminal.Position // Track last mouse position for drag detection
	selectionStart terminal.Position // Starting point of selection

	// Cleanup synchronization
	cleanupOnce sync.Once

	onQuit func()
}

// Options holds GUI initialization options.
type Options struct {
	Config       *config.Config
	ConfigLoader *config.Loader
	SessionName  string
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

	// Session manager - use default path since SessionDir was removed
	sessionManager := session.NewManager(tabManager, defaultSessionDir())
	sessionManager.SetSessionName(sessionName)

	// Configure status bar from config
	sbPosition := statusbar.PositionBottom
	if cfg.StatusBar.Position == "top" {
		sbPosition = statusbar.PositionTop
	}

	sbColors := statusbar.DefaultColors()

	sbConfig := statusbar.Config{
		Position:     sbPosition,
		SessionName:  sessionName,
		UseNerdFonts: cfg.StatusBar.UseNerdFonts,
		Colors:       sbColors,
	}
	sb := statusbar.New(screen, tabManager, sbConfig)

	// Create chord handler from config
	chordCfg := keybindings.DefaultChordConfig()
	if cfg.Keybindings.Prefix != "" {
		chordCfg.PrefixKey, chordCfg.PrefixRune, chordCfg.PrefixMod = keybindings.ParsePrefixString("ctrl+" + cfg.Keybindings.Prefix)
	}
	if cfg.Keybindings.TimeoutMs > 0 {
		chordCfg.Timeout = time.Duration(cfg.Keybindings.TimeoutMs) * time.Millisecond
	}
	chordHandler := keybindings.NewChordHandler(chordCfg)

	// Register chord bindings from config
	for key, action := range cfg.Keybindings.Chord {
		if len(key) == 1 {
			chordHandler.Bind(rune(key[0]), action, action)
		}
	}

	// Get the underlying TTY for OSC 52 clipboard operations
	var osc52Writer *clipboard.OSC52Writer
	if tty, ok := screen.Tty(); ok {
		osc52Writer = clipboard.NewOSC52Writer(tty)
	}

	g := &Gui{
		screen:         screen,
		config:         cfg,
		configLoader:   opts.ConfigLoader,
		tabManager:     tabManager,
		sessionManager: sessionManager,
		statusBar:      sb,
		registry:       registry,
		clipboard:      clipboard.New(),
		osc52:          osc52Writer,
		chordHandler:   chordHandler,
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
	// Ensure cleanup on panic
	defer func() {
		if r := recover(); r != nil {
			g.Close()
			panic(r) // Re-panic after cleanup
		}
	}()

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
	g.cleanupOnce.Do(func() {
		g.cleanup()
	})
}

// cleanup performs the actual cleanup. Must only be called once via cleanupOnce.
func (g *Gui) cleanup() {
	// Save session if enabled
	g.SaveSession()

	// Close all tabs (this gracefully closes PTYs)
	g.tabManager.CloseAll()

	// Finalize tcell screen
	g.screen.Fini()

	// Print reset sequence to ensure terminal is clean
	// \033c = Full reset
	// \033[H = Cursor to home
	// \033[2J = Clear screen
	fmt.Print("\033c\033[H\033[2J")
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

		// Connect terminal response writer to PTY for CSI queries (e.g., fzf --height)
		term.SetResponseWriter(p)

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
	key := ev.Key()
	r := ev.Rune()
	mod := ev.Modifiers()

	debugLog("KeyEvent: key=%v rune=%q mod=%v", key, r, mod)

	// Handle direct keybindings (Shift+Arrow for tab navigation)
	if g.handleDirectKeybinding(ev) {
		debugLog("  -> handled by direct keybinding")
		g.Refresh()
		return
	}

	// Process through chord handler
	result, action := g.chordHandler.HandleKey(key, r, mod)
	debugLog("  -> chord result=%v action=%q", result, action)

	switch result {
	case keybindings.ChordResultConsumed:
		// Entered pending state - update status bar to show prefix indicator
		g.statusBar.SetMessage(g.chordHandler.PrefixString() + "-")
		g.Refresh()
		return

	case keybindings.ChordResultAction:
		g.statusBar.ClearMessage()
		switch action {
		case "forward_prefix":
			// Send Ctrl+G to PTY
			g.forwardKeyToPTY(tcell.KeyCtrlG, 0, 0)
		case "forward_prefix_and_key":
			// Send Ctrl+G then the key to PTY
			g.forwardKeyToPTY(tcell.KeyCtrlG, 0, 0)
			g.forwardKeyToPTY(key, r, mod)
		default:
			g.executeAction(action)
		}
		g.Refresh()
		return

	case keybindings.ChordResultForward:
		// Clear any pending message if we were in pending state
		if g.statusBar != nil {
			g.statusBar.ClearMessage()
		}
		// Forward to active terminal
		g.forwardKeyToPTY(key, r, mod)
	}
}

// handleDirectKeybinding handles keybindings that don't use the chord prefix.
// All direct bindings come from the registry (loaded from config).
// Returns true if the key was handled, false to forward to PTY.
func (g *Gui) handleDirectKeybinding(ev *tcell.EventKey) bool {
	key := ev.Key()
	mod := ev.Modifiers()
	r := ev.Rune()

	// Normalize Ctrl+letter: tcell sends KeyCtrlA-KeyCtrlZ, but parser stores
	// as KeyRune with ModCtrl. Convert to parser format for lookup.
	if key >= tcell.KeyCtrlA && key <= tcell.KeyCtrlZ {
		r = rune('a' + (key - tcell.KeyCtrlA))
		key = tcell.KeyRune
		mod = tcell.ModCtrl
	}

	// Normalize rune to lowercase for lookup (parser stores lowercase)
	if key == tcell.KeyRune && r != 0 {
		r = unicode.ToLower(r)
	}

	// Check registry for direct bindings
	regKey := keybindings.Key{
		Key:       key,
		Rune:      r,
		Modifiers: mod,
	}
	if action, found := g.registry.Lookup(regKey, keybindings.ModeGlobal); found {
		debugLog("  -> direct binding from registry: %s", action)
		g.executeAction(action)
		return true
	}

	return false
}

// forwardKeyToPTY sends a key event to the active terminal's PTY.
// encodeKeyWithModifiers encodes a key with xterm-style modifier parameter.
// Modifier encoding: 1 + (shift ? 1 : 0) + (alt ? 2 : 0) + (ctrl ? 4 : 0)
// Results in: 2=Shift, 3=Alt, 4=Shift+Alt, 5=Ctrl, 6=Ctrl+Shift, 7=Ctrl+Alt, 8=Ctrl+Alt+Shift
func encodeKeyWithModifiers(baseSeq []byte, mod tcell.ModMask) []byte {
	// Calculate modifier value
	modVal := 1
	if mod&tcell.ModShift != 0 {
		modVal += 1
	}
	if mod&tcell.ModAlt != 0 {
		modVal += 2
	}
	if mod&tcell.ModCtrl != 0 {
		modVal += 4
	}

	// If no modifiers, return base sequence
	if modVal == 1 {
		return baseSeq
	}

	// For sequences like ESC [ A (arrow keys), insert modifier before final char
	// Result: ESC [ 1 ; <mod> A
	if len(baseSeq) >= 3 && baseSeq[0] == 0x1b && baseSeq[1] == '[' {
		finalChar := baseSeq[len(baseSeq)-1]
		// Check if it's a simple sequence (ESC [ X) or extended (ESC [ N ~ or ESC [ N ; M ~)
		if len(baseSeq) == 3 {
			// Simple: ESC [ A -> ESC [ 1 ; mod A
			return []byte{0x1b, '[', '1', ';', byte('0' + modVal), finalChar}
		} else if baseSeq[len(baseSeq)-1] == '~' {
			// Extended: ESC [ 5 ~ -> ESC [ 5 ; mod ~
			// Insert ; mod before the ~
			result := make([]byte, 0, len(baseSeq)+2)
			result = append(result, baseSeq[:len(baseSeq)-1]...)
			result = append(result, ';', byte('0'+modVal), '~')
			return result
		}
	}

	return baseSeq
}

func (g *Gui) forwardKeyToPTY(key tcell.Key, r rune, mod tcell.ModMask) {
	tab := g.tabManager.ActiveTab()
	if tab == nil {
		return
	}

	term := g.terminals[tab.ID]
	if term == nil {
		return
	}

	// Convert key to bytes
	var data []byte

	// Handle Alt modifier for regular keys - send ESC prefix
	// This must be checked before other key handling
	hasAlt := mod&tcell.ModAlt != 0

	// Handle special keys
	switch key {
	case tcell.KeyRune:
		if hasAlt {
			// Alt+letter: send ESC followed by the character
			data = []byte{0x1b, byte(r)}
		} else {
			data = []byte(string(r))
		}
	case tcell.KeyEnter:
		data = []byte{'\r'}
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if hasAlt {
			// Alt+Backspace: ESC + DEL (delete word backward)
			data = []byte{0x1b, 0x7f}
		} else {
			data = []byte{0x7f}
		}
	case tcell.KeyTab:
		data = []byte{'\t'}
	case tcell.KeyEscape:
		data = []byte{0x1b}
	case tcell.KeyUp:
		if term.CursorKeyMode() {
			data = encodeKeyWithModifiers([]byte{0x1b, 'O', 'A'}, mod)
		} else {
			data = encodeKeyWithModifiers([]byte{0x1b, '[', 'A'}, mod)
		}
	case tcell.KeyDown:
		if term.CursorKeyMode() {
			data = encodeKeyWithModifiers([]byte{0x1b, 'O', 'B'}, mod)
		} else {
			data = encodeKeyWithModifiers([]byte{0x1b, '[', 'B'}, mod)
		}
	case tcell.KeyRight:
		if term.CursorKeyMode() {
			data = encodeKeyWithModifiers([]byte{0x1b, 'O', 'C'}, mod)
		} else {
			data = encodeKeyWithModifiers([]byte{0x1b, '[', 'C'}, mod)
		}
	case tcell.KeyLeft:
		if term.CursorKeyMode() {
			data = encodeKeyWithModifiers([]byte{0x1b, 'O', 'D'}, mod)
		} else {
			data = encodeKeyWithModifiers([]byte{0x1b, '[', 'D'}, mod)
		}
	case tcell.KeyHome:
		// xterm-256color uses ESC O H for Home (application mode)
		// But with modifiers, use ESC [ 1 ; mod H
		if mod == 0 {
			data = []byte{0x1b, 'O', 'H'}
		} else {
			data = encodeKeyWithModifiers([]byte{0x1b, '[', 'H'}, mod)
		}
	case tcell.KeyEnd:
		// xterm-256color uses ESC O F for End (application mode)
		// But with modifiers, use ESC [ 1 ; mod F
		if mod == 0 {
			data = []byte{0x1b, 'O', 'F'}
		} else {
			data = encodeKeyWithModifiers([]byte{0x1b, '[', 'F'}, mod)
		}
	case tcell.KeyPgUp:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '5', '~'}, mod)
	case tcell.KeyPgDn:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '6', '~'}, mod)
	case tcell.KeyInsert:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '2', '~'}, mod)
	case tcell.KeyDelete:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '3', '~'}, mod)
	case tcell.KeyF1:
		data = []byte{0x1b, 'O', 'P'}
	case tcell.KeyF2:
		data = []byte{0x1b, 'O', 'Q'}
	case tcell.KeyF3:
		data = []byte{0x1b, 'O', 'R'}
	case tcell.KeyF4:
		data = []byte{0x1b, 'O', 'S'}
	case tcell.KeyF5:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '1', '5', '~'}, mod)
	case tcell.KeyF6:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '1', '7', '~'}, mod)
	case tcell.KeyF7:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '1', '8', '~'}, mod)
	case tcell.KeyF8:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '1', '9', '~'}, mod)
	case tcell.KeyF9:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '2', '0', '~'}, mod)
	case tcell.KeyF10:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '2', '1', '~'}, mod)
	case tcell.KeyF11:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '2', '3', '~'}, mod)
	case tcell.KeyF12:
		data = encodeKeyWithModifiers([]byte{0x1b, '[', '2', '4', '~'}, mod)
	case tcell.KeyCtrlSpace:
		data = []byte{0x00}
	default:
		// Handle Ctrl+letter
		if key >= tcell.KeyCtrlA && key <= tcell.KeyCtrlZ {
			data = []byte{byte(key - tcell.KeyCtrlA + 1)}
		}
	}

	if len(data) > 0 {
		n, err := tab.Write(data)
		debugLog("  -> wrote %d bytes to PTY (err=%v): %v", n, err, data)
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

	pos := terminal.Position{Row: termRow, Col: x}

	debugLog("MouseEvent: buttons=%v pos=%v", buttons, pos)

	// Handle wheel events
	if buttons&tcell.WheelUp != 0 {
		term.ScrollUp(3)
		g.Refresh()
		return
	}
	if buttons&tcell.WheelDown != 0 {
		term.ScrollDown(3)
		g.Refresh()
		return
	}

	// Right-click (Button3) is NOT handled here - let the parent terminal (VS Code)
	// handle it for paste operations. Configure VS Code to paste on right-click.

	// Middle-click (Button2) is NOT handled here either - let the parent terminal
	// handle primary selection paste on Linux/X11 systems.

	// Handle left button events
	if buttons&tcell.Button1 != 0 {
		if !g.mousePressed {
			// Mouse just pressed - record the starting position
			g.mousePressed = true
			g.selectionStart = pos
			g.lastMousePos = pos
			g.handleMouseClick(x, termRow, term)
		} else {
			// Mouse already pressed and now moved - this is a drag
			if pos != g.lastMousePos {
				sel := term.Selection()
				// Start selection on first movement (drag detection)
				if !sel.IsActive() {
					sel.OnMouseDown(g.selectionStart)
				}
				g.lastMousePos = pos
				sel.OnMouseDrag(pos)
				g.Refresh()
			}
		}
		return
	}

	// No buttons pressed - mouse released or just moving
	if g.mousePressed {
		// Mouse was pressed and now released
		g.mousePressed = false
		sel := term.Selection()
		if sel.IsActive() {
			text := sel.GetSelectedText(func(row int) *terminal.Line {
				return term.GetLine(row)
			}, g.config.General.ScrollbackLines)
			if text != "" {
				// Use OSC 52 for instant clipboard copy (works in xterm.js, VS Code, etc.)
				// Falls back to traditional clipboard if OSC 52 is not available
				if g.osc52 != nil {
					g.osc52.CopyBoth(text)
				} else {
					g.clipboard.Copy(text)
					g.clipboard.CopyPrimary(text)
				}
			}
		}
		g.Refresh()
	}
}

func (g *Gui) handleMouseClick(x, row int, term *terminal.Terminal) {
	now := time.Now()
	pos := terminal.Position{Row: row, Col: x}

	sel := term.Selection()
	width, _ := term.Size()

	// Detect double/triple click (within 400ms of last click, at same position)
	samePosition := (g.lastMousePos.Row == row && abs(g.lastMousePos.Col-x) <= 1)
	if now.Sub(g.lastClickTime) < 400*time.Millisecond && samePosition {
		g.clickCount++
	} else {
		g.clickCount = 1
	}
	g.lastClickTime = now

	switch g.clickCount {
	case 1:
		// Single click: only clear selection, no visible cursor/block
		sel.Clear()
		g.Refresh()
	case 2:
		// Double click: select word (or whitespace if on empty space)
		// Don't refresh yet - wait to see if triple-click follows
		sel.OnDoubleClick(pos, func(row int) *terminal.Line {
			return term.GetLine(row)
		})
		// Delayed refresh to allow triple-click to override
		go func() {
			time.Sleep(150 * time.Millisecond)
			if g.clickCount == 2 {
				g.Refresh()
			}
		}()
	case 3:
		// Triple click: select entire line (instant, no delay)
		sel.OnTripleClick(pos, width)
		g.clickCount = 0
		g.Refresh()
	}
}

// abs returns the absolute value of an integer
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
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
	// With bracketed paste enabled, the terminal emulator (VS Code/xterm.js) sends
	// the pasted text as regular key events between paste start/end markers.
	// tcell converts these markers to EventPaste events.
	// We don't need to do anything here - the text is already being sent via KeyEvents.
	debugLog("PasteEvent: start=%v end=%v", ev.Start(), ev.End())
}

func (g *Gui) executeAction(action string) {
	switch action {
	case "quit":
		g.Quit()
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
	case "reload_config":
		g.reloadConfig()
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

	// Create PTY with options including tab ID and term type
	p, err := pty.NewWithOptions(pty.Options{
		Shell:    g.config.General.Shell,
		CWD:      tab.CWD,
		TermType: g.config.General.TermType,
		TabID:    tab.ID,
	})
	if err != nil {
		delete(g.terminals, tab.ID)
		return fmt.Errorf("failed to create PTY: %w", err)
	}

	// Connect terminal response writer to PTY for CSI queries (e.g., fzf --height)
	term.SetResponseWriter(p)

	p.Resize(uint16(termHeight), uint16(width))
	tab.SetPTY(p)

	// Capture tab ID for the goroutine (tab pointer may change)
	tabID := tab.ID

	// Set up output handler - THIS IS CRITICAL for displaying content
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := p.Read(buf)
			if err != nil {
				// PTY closed (EOF or error) - close the tab
				g.handleTabExit(tabID)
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

// handleTabExit handles the cleanup when a tab's shell process exits.
func (g *Gui) handleTabExit(tabID string) {
	g.mu.Lock()
	// Clean up terminal
	delete(g.terminals, tabID)
	g.mu.Unlock()

	// Close the tab
	if err := g.tabManager.CloseByID(tabID); err == tabs.ErrNoTabs {
		// Last tab closed, quit
		g.Quit()
	}

	g.Refresh()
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

func (g *Gui) reloadConfig() {
	if g.configLoader == nil {
		g.statusBar.SetMessage("Config reload: no loader configured")
		g.Refresh()
		return
	}

	newConfig, err := g.configLoader.Reload()
	if err != nil {
		g.statusBar.SetMessage("Config error: " + err.Error())
		g.Refresh()
		return
	}

	// Update config
	g.config = newConfig

	// Re-apply keybindings
	g.registry.Clear()
	if err := loadKeybindingsFromConfig(g.registry, newConfig); err != nil {
		keybindings.LoadDefaultPreset(g.registry)
	}

	g.statusBar.SetMessage("Config reloaded")
	g.Refresh()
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

	// Draw scroll indicator if scrolled (in top-right corner)
	if term.ScrollOffset() > 0 {
		g.renderer.RenderScrollIndicator(term, x0, y0, x1, y1)
	}
}

func (g *Gui) drawStatusBar() {
	width, height := g.screen.Size()
	y := g.statusBar.GetY(height)
	g.statusBar.Render(width, y)
}

// loadKeybindingsFromConfig loads direct bindings from configuration into registry.
// Direct bindings are always active and checked before forwarding keys to PTY.
func loadKeybindingsFromConfig(registry *keybindings.Registry, cfg *config.Config) error {
	// Load all direct bindings from merged config (defaults + user overrides)
	for keyStr, action := range cfg.Keybindings.Direct {
		if keyStr == "" {
			continue
		}
		if err := registry.RegisterFromString(keyStr, keybindings.ModeGlobal, action, ""); err != nil {
			return fmt.Errorf("invalid direct binding %q: %w", keyStr, err)
		}
	}

	return nil
}

// defaultSessionDir returns the default session directory.
func defaultSessionDir() string {
	if xdgData := os.Getenv("XDG_DATA_HOME"); xdgData != "" {
		return xdgData + "/glide/sessions"
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ".glide/sessions"
	}

	return home + "/.local/share/glide/sessions"
}
