# Spec: Terminal Polish - From POC to Alpha

**Version**: 002  
**Status**: Draft  
**Date**: 2025-12-05  
**Depends on**: 001-terminal-multiplexer (POC)

## Overview

This specification defines the requirements to evolve Glide from a proof-of-concept to a usable alpha/beta terminal multiplexer. The focus is on robustness, proper lifecycle management, and production-quality terminal emulation.

## Goals

1. **Robust Terminal Lifecycle**: Proper handling of shell exit, process termination, and cleanup
2. **Clean Application Exit**: No screen artifacts when quitting Glide
3. **Complete Terminal Emulation**: Support for alternate screen buffer, proper TERM handling
4. **Signal Handling**: Proper propagation of signals to child processes
5. **Error Recovery**: Graceful handling of PTY errors and edge cases

## Non-Goals

- Advanced features (splits, floating windows)
- Remote sessions (SSH multiplexing)
- Plugins or scripting

---

## User Stories

### US1: Clean Tab Closure on Shell Exit

**As a** user  
**I want** tabs to close automatically when the shell exits  
**So that** I don't have dead tabs cluttering my workspace

**Acceptance Criteria**:
- When user types `exit` or presses `Ctrl+D`, the tab closes
- If it's the last tab, Glide exits cleanly
- No zombie processes remain
- Tab closure is immediate (< 100ms after shell exit)

### US2: Clean Application Exit

**As a** user  
**I want** Glide to restore my terminal to its original state when I quit  
**So that** I can continue using my terminal without issues

**Acceptance Criteria**:
- Screen is cleared and cursor restored to top-left
- Terminal modes (raw mode, mouse capture) are properly reset
- No garbage characters or visual artifacts
- Works with `Ctrl+W` on last tab, `Ctrl+C`, and `kill` signals

### US3: Alternate Screen Buffer Support

**As a** user  
**I want** programs like vim, htop, less to work correctly  
**So that** I can use my normal tools inside Glide

**Acceptance Criteria**:
- Programs using alternate screen buffer display correctly
- Switching between main and alternate buffer works
- Exiting such programs restores the previous content
- Mouse events are properly forwarded when in alternate mode

### US4: Proper TERM Environment

**As a** user  
**I want** terminal capabilities to be correctly advertised  
**So that** programs can use colors, cursor positioning, etc.

**Acceptance Criteria**:
- `TERM` is set to an appropriate value (e.g., `xterm-256color`)
- Color support is correctly detected by programs
- Terminfo capabilities match what Glide actually supports

### US5: Signal Handling

**As a** user  
**I want** signals like `Ctrl+C` to work correctly  
**So that** I can interrupt running programs

**Acceptance Criteria**:
- `Ctrl+C` sends SIGINT to the foreground process
- `Ctrl+Z` sends SIGTSTP (if not intercepted by Glide)
- `SIGWINCH` is sent on terminal resize
- Child processes are properly terminated on Glide exit

### US6: Robust PTY Handling

**As a** user  
**I want** Glide to handle PTY errors gracefully  
**So that** one broken tab doesn't crash the entire application

**Acceptance Criteria**:
- PTY read errors close the tab gracefully
- PTY write errors are logged but don't crash
- Rapid output doesn't freeze or crash Glide
- Large output (e.g., `cat /dev/urandom`) is handled

### US7: Window Resize Handling

**As a** user  
**I want** terminal content to reflow when I resize the window  
**So that** my terminal remains usable at any size

**Acceptance Criteria**:
- Resize updates all tabs' PTY dimensions
- Active programs receive SIGWINCH
- Content is properly reflowed (or at minimum, doesn't break)
- Status bar adjusts to new width

---

## Technical Requirements

### TR1: Process Lifecycle Management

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

### TR2: Screen Cleanup on Exit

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

### TR3: Alternate Screen Buffer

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

### TR4: Environment Setup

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

### TR5: Signal Propagation

```
Signals to handle in Glide:
- SIGWINCH → resize all PTYs, notify tabs
- SIGINT → forward to active tab's process group
- SIGTERM → clean shutdown
- SIGHUP → clean shutdown
- SIGCHLD → detect child exit

PTY signal handling:
- Use process groups (-pid) for signals
- Proper foreground process group management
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
- Bracketed paste mode interactions

---

## Success Metrics

1. **Stability**: No crashes in 24h continuous use
2. **Clean Exit**: 100% of exits leave terminal in usable state
3. **Responsiveness**: UI remains responsive with high output
4. **Compatibility**: vim, htop, less, git log work correctly

---

## Out of Scope for This Iteration

- Scrollback search
- Tab renaming UI
- Configuration hot-reload
- Detach/reattach (like tmux)
- Multi-window support
