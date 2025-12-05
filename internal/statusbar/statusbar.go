package statusbar

import (
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/glide-term/glide/internal/tabs"
)

// Position indicates where the status bar is displayed.
type Position int

const (
	PositionBottom Position = iota
	PositionTop
)

// StatusBar represents the status bar UI element.
type StatusBar struct {
	position     Position
	sessionName  string
	sessionIcon  string
	tabManager   *tabs.Manager
	colors       Colors
	useNerdFonts bool
	screen       tcell.Screen
	message      string // Temporary message to display (e.g., chord prefix indicator)
}

// Config holds status bar configuration.
type Config struct {
	Position     Position
	SessionName  string
	UseNerdFonts bool
	Colors       Colors
}

// DefaultConfig returns default status bar configuration.
func DefaultConfig() Config {
	return Config{
		Position:     PositionBottom,
		SessionName:  "main",
		UseNerdFonts: true,
		Colors:       DefaultColors(),
	}
}

// New creates a new status bar.
func New(screen tcell.Screen, tabManager *tabs.Manager, cfg Config) *StatusBar {
	return &StatusBar{
		position:     cfg.Position,
		sessionName:  cfg.SessionName,
		sessionIcon:  GetSessionIcon(cfg.UseNerdFonts),
		tabManager:   tabManager,
		colors:       cfg.Colors,
		useNerdFonts: cfg.UseNerdFonts,
		screen:       screen,
	}
}

// SetSessionName updates the session name.
func (sb *StatusBar) SetSessionName(name string) {
	sb.sessionName = name
}

// Position returns the status bar position.
func (sb *StatusBar) Position() Position {
	return sb.position
}

// SetPosition changes the status bar position.
func (sb *StatusBar) SetPosition(pos Position) {
	sb.position = pos
}

// SetMessage sets a temporary message to display in the status bar.
func (sb *StatusBar) SetMessage(msg string) {
	sb.message = msg
}

// ClearMessage clears the temporary message.
func (sb *StatusBar) ClearMessage() {
	sb.message = ""
}

// Height returns the height of the status bar (always 1).
func (sb *StatusBar) Height() int {
	return 1
}

// GetY returns the Y coordinate where the status bar should be drawn.
func (sb *StatusBar) GetY(screenHeight int) int {
	if sb.position == PositionTop {
		return 0
	}
	return screenHeight - 1
}

// Render draws the status bar to the screen.
func (sb *StatusBar) Render(width int, y int) {
	// Fill background
	bgStyle := sb.colors.StyleFor("background")
	for x := 0; x < width; x++ {
		sb.screen.SetContent(x, y, ' ', nil, bgStyle)
	}

	x := 0

	// Draw session section
	sessionStyle := sb.colors.StyleFor("session")
	sessionText := " " + sb.sessionIcon + " " + sb.sessionName + " "
	x = sb.drawText(x, y, sessionText, sessionStyle)

	// Draw separator
	sepStyle := sb.colors.StyleFor("separator")
	sb.screen.SetContent(x, y, '│', nil, sepStyle)
	x++

	// Draw tabs
	activeIdx := sb.tabManager.ActiveIndex()
	for i, tab := range sb.tabManager.Tabs() {
		isActive := i == activeIdx

		var style tcell.Style
		if isActive {
			style = sb.colors.StyleFor("tab_active")
		} else {
			style = sb.colors.StyleFor("tab_inactive")
		}

		tabText := sb.formatTabText(tab, isActive)
		x = sb.drawText(x, y, tabText, style)

		// Draw separator between tabs
		if i < sb.tabManager.Count()-1 {
			sb.screen.SetContent(x, y, '│', nil, sepStyle)
			x++
		}
	}

	// Draw message at the right side if present
	if sb.message != "" {
		msgStyle := sb.colors.StyleFor("session").Bold(true)
		msgText := " " + sb.message + " "
		startX := width - len(msgText)
		if startX > x {
			sb.drawText(startX, y, msgText, msgStyle)
		}
	}
}

// formatTabText formats the tab display text.
func (sb *StatusBar) formatTabText(tab *tabs.Tab, isActive bool) string {
	var parts []string

	// Add active indicator
	if isActive {
		parts = append(parts, GetTabActiveIcon(sb.useNerdFonts))
	}

	// Get icon for process or folder
	icon := sb.getTabIcon(tab)
	parts = append(parts, icon)

	// Get display name
	name := tab.DisplayName()
	// Shorten if too long
	if len(name) > 20 {
		name = shortenPath(name)
	}
	parts = append(parts, name)

	return " " + strings.Join(parts, " ") + " "
}

// getTabIcon returns the appropriate icon for the tab.
func (sb *StatusBar) getTabIcon(tab *tabs.Tab) string {
	// If there's a process running, show its icon
	if tab.Process != "" && !isShellProcess(tab.Process) {
		return GetProcessIcon(tab.Process, sb.useNerdFonts)
	}

	// Otherwise show folder icon
	return GetFolderIcon(sb.useNerdFonts)
}

// drawText draws text at the given position and returns the new x position.
func (sb *StatusBar) drawText(x, y int, text string, style tcell.Style) int {
	for _, r := range text {
		// Get the width of the rune
		width := runeWidth(r)
		if width == 0 {
			continue
		}

		sb.screen.SetContent(x, y, r, nil, style)
		x += width

		// For wide characters, fill the next cell with a space
		// to prevent rendering artifacts
		if width == 2 {
			sb.screen.SetContent(x-1, y, ' ', nil, style)
		}
	}
	return x
}

// runeWidth returns the display width of a rune.
// Most Nerd Font icons are single-width, but we handle wide chars too.
func runeWidth(r rune) int {
	// ASCII characters are always width 1
	if r < 128 {
		return 1
	}

	// Check for common wide character ranges (CJK, etc.)
	// Nerd Font icons are typically in Private Use Area and width 1-2
	switch {
	case r >= 0x1100 && r <= 0x115F: // Hangul Jamo
		return 2
	case r >= 0x2E80 && r <= 0x9FFF: // CJK
		return 2
	case r >= 0xAC00 && r <= 0xD7A3: // Hangul Syllables
		return 2
	case r >= 0xF900 && r <= 0xFAFF: // CJK Compatibility
		return 2
	case r >= 0xFE10 && r <= 0xFE1F: // Vertical forms
		return 2
	case r >= 0xFE30 && r <= 0xFE6F: // CJK Compatibility Forms
		return 2
	case r >= 0xFF00 && r <= 0xFF60: // Fullwidth Forms
		return 2
	case r >= 0xFFE0 && r <= 0xFFE6: // Fullwidth symbols
		return 2
	case r >= 0x20000 && r <= 0x2FFFF: // CJK Extension B-F
		return 2
	case r >= 0x30000 && r <= 0x3FFFF: // CJK Extension G+
		return 2
	default:
		// Nerd Font Private Use Area icons - width 1
		return 1
	}
}

// shortenPath shortens a path for display.
func shortenPath(path string) string {
	// If already short, return as-is
	if len(path) <= 20 {
		return path
	}

	// Try to get just the last directory
	base := filepath.Base(path)
	if base != "." && base != "/" {
		return "~/" + base
	}

	// Truncate with ellipsis
	return "…" + path[len(path)-17:]
}

// isShellProcess returns true if the process is a shell.
func isShellProcess(process string) bool {
	base := filepath.Base(process)
	shells := []string{"bash", "zsh", "fish", "sh", "dash", "tcsh", "ksh"}
	for _, s := range shells {
		if base == s {
			return true
		}
	}
	return false
}
