# Spec: Terminal Polish - From POC to Alpha

**Version**: 002
**Status**: Draft
**Date**: 2025-12-05
**Depends on**: 001-terminal-multiplexer (POC)

## Overview

This specification defines the requirements to evolve Glide from a proof-of-concept to a usable alpha terminal multiplexer. The core principle is **transparency**: Glide must be the least intrusive possible - the shell must work exactly as if running outside Glide.

## Target Environment

- **Host Terminal**: VS Code integrated terminal (xterm.js) on Windows 11
- **Scope**: Local usage only (no remote/SSH for alpha)

## Goals

1. **Transparency**: All shell shortcuts pass through unchanged - Glide intercepts nothing by default
2. **Chord-based Keybindings**: Glide commands use prefix (Ctrl+G by default) to avoid conflicts
3. **Robust Terminal Lifecycle**: Proper handling of shell exit, process termination, and cleanup
4. **Clean Application Exit**: No screen artifacts when quitting Glide
5. **Fix Critical Bugs**: Shell exit detection, mouse selection, scrollback
6. **Complete Terminal Emulation**: Alternate screen buffer for vim, less, git log/diff
7. **Clickable Links**: URL detection and opening in browser
8. **Hot-Reload Configuration**: Apply config changes without restart

## Target Applications

**Must work perfectly**:
- `vim` - Full-screen editor with alternate buffer
- `less` - Pager with scrolling
- `git log`, `git diff` - Pager integration

**Nice to have**:
- `htop` - System monitor

**Not targeted** (may work, not guaranteed):
- `tmux`, `screen` - Terminal multiplexers inside Glide

## Non-Goals (Excluded from Alpha)

- Splits/panes - Tab-only architecture
- Session persistence - No save/restore
- Custom themes - Default colors only
- Remote/SSH - Local only
- Plugins/extensions - No plugin system
- Scrollback search - No text search in history
- Advanced Unicode - No RTL, no complex emoji combining
- Bracketed paste mode - No special paste handling
- Notifications - No system bell/urgent hints

---

## User Stories

### US1: Transparent Shell Experience

**As a** user
**I want** my shell to work exactly as if I wasn't using Glide
**So that** all my muscle memory and shortcuts continue to work

**Acceptance Criteria**:
- All shell shortcuts pass through unchanged (Ctrl+C, Ctrl+L, Ctrl+R, etc.)
- Arrow keys, Tab completion work normally
- No Glide keybinding conflicts with shell/application bindings
- Glide uses chord-based prefix (Ctrl+G) for its own commands

### US2: Chord-based Keybindings

**As a** user
**I want** Glide keybindings to use a prefix key
**So that** they never conflict with my shell or applications

**Acceptance Criteria**:
- Prefix key is Ctrl+G (configurable in config file)
- `Ctrl+G, T` - New tab
- `Ctrl+G, K` - Close current tab
- `Ctrl+G, Q` - Quit Glide
- `Shift+Left/Right` - Navigate tabs (exception: direct binding, no prefix)
- Prefix timeout (~500ms) with visual feedback in status bar

### US3: Clean Tab Closure on Shell Exit

**As a** user
**I want** tabs to close automatically when the shell exits
**So that** I don't have dead tabs cluttering my workspace

**Acceptance Criteria**:
- When user types `exit` or presses `Ctrl+D`, the tab closes
- If it's the last tab, Glide exits cleanly
- No zombie processes remain
- Tab closure is immediate (< 100ms after shell exit)

**Current Bug**: Shell exit leaves tab open with empty prompt - must fix

### US4: Clean Application Exit

**As a** user
**I want** Glide to restore my terminal to its original state when I quit
**So that** I can continue using my terminal without issues

**Acceptance Criteria**:
- Screen is cleared and cursor restored to top-left
- Terminal modes (raw mode, mouse capture) are properly reset
- No garbage characters or visual artifacts
- Works with `Ctrl+G,Q`, last tab exit, and `kill` signals

### US5: Working Mouse Selection and Clipboard

**As a** user
**I want** to select text with the mouse and copy to clipboard
**So that** I can copy terminal output to other applications

**Acceptance Criteria**:
- Mouse drag selects text visually (highlighted)
- Selected text is copied to X11 PRIMARY selection
- Middle-click pastes from PRIMARY selection
- Selection works correctly (not random/broken)

**Current Bug**: Mouse selection completely broken/random - priority fix

### US6: Working Scrollback

**As a** user
**I want** to scroll back through terminal history
**So that** I can see previous output

**Acceptance Criteria**:
- Shift+PageUp/PageDown scrolls through history
- Mouse wheel scrolls (when not in alternate buffer)
- Visual indicator of scroll position

**Current Bug**: Scrollback not working - Shift+PageUp/Down fails, mouse scroll stuck at top

### US7: Alternate Screen Buffer Support

**As a** user
**I want** programs like vim, less, git log to work correctly
**So that** I can use my normal tools inside Glide

**Acceptance Criteria**:
- Programs using alternate screen buffer display correctly
- Switching between main and alternate buffer works
- Exiting such programs restores the previous content
- Scrollback is disabled in alternate mode

### US8: Clickable Links

**As a** user
**I want** URLs in terminal output to be clickable
**So that** I can quickly open links in my browser

**Acceptance Criteria**:
- URLs are visually distinguished (underline or color)
- Ctrl+Click opens URL in default browser
- Common URL patterns detected (http://, https://, file://)

### US9: Hot-Reload Configuration

**As a** user
**I want** configuration changes to apply without restarting Glide
**So that** I can tweak settings interactively

**Acceptance Criteria**:
- Config file changes detected via fsnotify or polling
- Applicable settings reload automatically (keybindings, prefix, colors)
- Visual confirmation of reload (status bar message)
- Invalid config shows error but doesn't crash

### US10: Proper TERM Environment

**As a** user
**I want** terminal capabilities to be correctly advertised
**So that** programs can use colors, cursor positioning, etc.

**Acceptance Criteria**:
- `TERM` is set to `xterm-256color` (configurable)
- `COLORTERM=truecolor` for true color support
- Terminfo capabilities match what Glide actually supports

### US11: Signal Handling

**As a** user
**I want** signals like `Ctrl+C` to work correctly
**So that** I can interrupt running programs

**Acceptance Criteria**:
- `Ctrl+C` sends SIGINT to the foreground process (passes through)
- `SIGWINCH` is sent on terminal resize
- Child processes are properly terminated on Glide exit

### US12: Robust PTY Handling

**As a** user
**I want** Glide to handle PTY errors gracefully
**So that** one broken tab doesn't crash the entire application

**Acceptance Criteria**:
- PTY read errors close the tab gracefully
- PTY write errors are logged but don't crash
- Rapid output doesn't freeze or crash Glide
- Large output (e.g., `cat /dev/urandom`) is handled

### US13: Window Resize Handling

**As a** user
**I want** terminal content to update when I resize the window
**So that** my terminal remains usable at any size

**Acceptance Criteria**:
- Resize updates all tabs' PTY dimensions
- Active programs receive SIGWINCH
- Status bar adjusts to new width

---

## Technical Requirements

### TR1: Chord-based Input Handling

```
State machine:
1. Normal state: All input forwarded to PTY unchanged
2. After Ctrl+G: Enter "prefix pending" state
   - Show indicator in status bar
   - Wait up to 500ms for second key
   - If T/K/Q: execute Glide command
   - If timeout or other key: forward Ctrl+G + key to PTY
3. Shift+Arrow: Handle directly (no prefix needed)
```

### TR2: Process Lifecycle Management

```
Tab Creation:
1. Fork PTY with proper environment (TERM, SHELL, etc.)
2. Set up read goroutine with proper error handling
3. Register cleanup handlers

Tab Destruction:
1. Send SIGHUP to child process group
2. Wait with timeout (500ms)
3. Force kill if needed (SIGKILL)
4. Close PTY file descriptors
5. Clean up terminal state
6. Remove from tab manager
```

### TR3: Screen Cleanup on Exit

```
Exit Sequence:
1. Stop event loop
2. Close all tabs (with process cleanup)
3. tcell.Screen.Fini() - this should:
   - Restore terminal modes
   - Disable mouse capture
   - Restore cursor visibility
   - Switch back from alternate screen if needed
4. Clear screen and reset cursor
5. Flush any pending output
```

### TR4: Alternate Screen Buffer

```
Escape sequences to handle:
- CSI ?1049h - Enable alternate screen buffer
- CSI ?1049l - Disable alternate screen buffer
- CSI ?47h/l - Alternate buffer (older)
- CSI ?1047h/l - Alternate buffer variant

State to maintain:
- Boolean flag for alternate mode
- Separate buffer for alternate screen
- Saved cursor position when switching
```

### TR5: Environment Setup

```
Required environment variables:
- TERM=xterm-256color (or configurable)
- COLORTERM=truecolor (if true color supported)
- GLIDE=1 (to detect running inside Glide)
- GLIDE_TAB=<tab-id> (current tab identifier)

PTY setup:
- Set proper window size (rows, cols)
- Set proper termios flags
```

### TR6: URL Detection and Handling

```
Detection:
- Regex pattern for http://, https://, file://
- Store URL bounds in cell metadata or separate overlay
- Re-detect on scroll/resize

Rendering:
- Underline URLs (or distinct color)
- Change cursor on hover (if possible)

Action:
- Ctrl+Click: Extract URL text, call xdg-open/open
```

### TR7: Configuration Hot-Reload

```
Implementation:
- Use fsnotify to watch config file
- On change: re-parse config
- Apply changes that can be hot-reloaded:
  - Keybindings (prefix key, mappings)
  - UI settings (colors if implemented)
  - Terminal settings (term type)
- Show status bar message: "Config reloaded" / "Config error: ..."

Not hot-reloadable (require restart):
- Nothing for alpha (all settings reloadable)
```

### TR8: Signal Propagation

```
Signals to handle in Glide:
- SIGWINCH → resize all PTYs, notify tabs
- SIGTERM → clean shutdown
- SIGHUP → clean shutdown

All other input (including Ctrl+C) forwarded to PTY.
```

---

## Edge Cases

### EC1: Rapid Tab Operations
- Creating/closing many tabs quickly
- Switching tabs while previous is still closing
- Creating tab while another is being destroyed

### EC2: High Output Volume
- `yes` command flooding output
- `cat /dev/urandom | hexdump`
- Large file with no newlines

### EC3: Hung Processes
- Process ignoring SIGTERM
- Process in uninterruptible sleep
- Zombie processes

### EC4: Terminal Quirks
- Programs that don't reset terminal state
- Programs that change terminal modes without restoring

### EC5: Config Errors
- Malformed YAML during hot-reload
- Invalid keybinding syntax
- Missing required fields

---

## Success Metrics

1. **Transparency**: All shell shortcuts work unchanged
2. **Stability**: No crashes in 24h continuous use
3. **Clean Exit**: 100% of exits leave terminal in usable state
4. **Responsiveness**: UI remains responsive with high output
5. **Compatibility**: vim, less, git log/diff work correctly
6. **Bug Fixes**: Shell exit, mouse selection, scrollback all working

---

## Out of Scope for This Iteration

- Splits/panes (tab-only architecture)
- Session persistence (save/restore)
- Custom themes (default colors only)
- Remote/SSH (local only)
- Plugins/extensions
- Scrollback search
- Advanced Unicode (RTL, complex emoji)
- Bracketed paste mode
- Notifications (bell, urgent)
- Tab renaming UI
- Detach/reattach (like tmux)
