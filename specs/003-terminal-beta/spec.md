# Spec: Terminal Beta - Full Shell Transparency

**Version**: 003
**Status**: Draft
**Date**: 2025-12-06
**Depends on**: 002-terminal-polish (Alpha)

## Overview

This specification defines the requirements to evolve Glide from Alpha to Beta. The core principle remains **transparency**: Glide must be completely invisible to the user - the shell must work exactly as if running outside Glide, with all standard shortcuts functioning correctly.

The Beta phase focuses on two main areas:
1. **Full keyboard transparency** - All shell shortcuts must work (HOME/END, Ctrl+A/E, Alt+B/F, etc.)
2. **Alternate Screen Buffer** - Programs like vim, less, git log must display and exit correctly

## Target Environment

- **Host Terminal**: VS Code integrated terminal (xterm.js) on Windows 11
- **Scope**: Local usage only (no remote/SSH for beta)

## Goals

1. **Full Keyboard Transparency**: Every standard shell/readline shortcut must pass through unchanged
2. **Alternate Screen Buffer**: vim, less, git log exit cleanly and restore previous content
3. **Bug Fixes from Alpha**: Fix remaining issues (move_tab_left, paste delay)
4. **Hot-Reload Configuration**: Apply config changes via keybinding without restart
5. **Complete Phase 6 & 7**: Environment setup, signal handling improvements

## Non-Goals (Excluded from Beta)

- Splits/panes - Tab-only architecture
- Session persistence - No save/restore
- Custom themes - Default colors only
- Remote/SSH - Local only
- Plugins/extensions - No plugin system
- Scrollback search - No text search in history (deferred)
- Clickable links - Working but not prioritized
- Advanced Unicode - No RTL, no complex emoji combining

---

## User Stories

### US1: Full Keyboard Transparency (CRITICAL)

**As a** user
**I want** all my shell shortcuts to work exactly as in a normal terminal
**So that** my muscle memory continues to work without any adaptation

**Acceptance Criteria**:

#### Readline/Shell Navigation (Must Work)
| Shortcut | Action | Status |
|----------|--------|--------|
| `Home` | Move to beginning of line | ❌ Broken |
| `End` | Move to end of line | ❌ Broken |
| `Ctrl+A` | Move to beginning of line | ✅ Works |
| `Ctrl+E` | Move to end of line | ✅ Works |
| `Ctrl+B` | Move back one character | ⚠️ Prefix conflict |
| `Ctrl+F` | Move forward one character | ✅ Works |
| `Alt+B` | Move back one word | ❌ Broken |
| `Alt+F` | Move forward one word | ❌ Broken |
| `Ctrl+Left` | Move back one word | ❌ Broken |
| `Ctrl+Right` | Move forward one word | ❌ Broken |

#### Readline/Shell Editing (Must Work)
| Shortcut | Action | Status |
|----------|--------|--------|
| `Ctrl+K` | Kill text from cursor to end of line | ✅ Works |
| `Ctrl+U` | Kill text from beginning to cursor | ✅ Works |
| `Ctrl+W` | Kill previous word | ✅ Works |
| `Alt+Backspace` | Kill previous word | ❌ Broken |
| `Alt+D` | Kill next word | ❌ Broken |
| `Ctrl+Y` | Yank (paste) killed text | ✅ Works |
| `Ctrl+T` | Transpose characters | ⚠️ New tab conflict |
| `Alt+T` | Transpose words | ❌ Broken |

#### Readline/Shell History (Must Work)
| Shortcut | Action | Status |
|----------|--------|--------|
| `Ctrl+R` | Reverse search history | ✅ Works |
| `Ctrl+S` | Forward search history | ✅ Works |
| `Ctrl+P` / `Up` | Previous command | ✅ Works |
| `Ctrl+N` / `Down` | Next command | ✅ Works |
| `Alt+.` | Insert last argument of previous command | ❌ Broken |
| `Alt+<number>` | Argument digit | ❌ Broken |

#### Readline/Shell Control (Must Work)
| Shortcut | Action | Status |
|----------|--------|--------|
| `Ctrl+C` | Interrupt (SIGINT) | ✅ Works |
| `Ctrl+D` | EOF / Exit | ✅ Works |
| `Ctrl+Z` | Suspend (SIGTSTP) | ✅ Works |
| `Ctrl+L` | Clear screen | ✅ Works |
| `Ctrl+\` | Quit (SIGQUIT) | ✅ Works |

#### Special Keys (Must Work)
| Key | Action | Status |
|-----|--------|--------|
| `Insert` | Toggle insert/overwrite mode | ❓ Unknown |
| `Delete` | Delete character under cursor | ✅ Works |
| `PageUp` | Scroll up (with Shift in Glide) | ✅ Works |
| `PageDown` | Scroll down (with Shift in Glide) | ✅ Works |
| `F1-F12` | Function keys | ✅ Works |

### US2: Alternate Screen Buffer

**As a** user
**I want** programs like vim, less, git log to work correctly
**So that** I can use my normal tools inside Glide

**Acceptance Criteria**:
- Programs using alternate screen buffer display correctly
- **Exiting vim/less restores previous terminal content** (currently broken)
- Scrollback is disabled in alternate mode
- Cursor position is saved/restored on buffer switch

**Current Bug**: When exiting vim or less, the alternate screen content remains visible instead of restoring the main buffer.

### US3: Fix Alpha Bugs

**As a** user
**I want** all identified Alpha bugs to be fixed
**So that** I have a polished experience

**Bugs to Fix**:
| ID | Description | Priority |
|----|-------------|----------|
| T578 | `Ctrl+B,Ctrl+H` (move_tab_left) doesn't work | Medium |
| T588-589 | Paste has 1s+ delay in VS Code terminal | High |

### US4: Hot-Reload Configuration

**As a** user
**I want** to reload configuration with a keybinding
**So that** I can test settings without restarting Glide

**Acceptance Criteria**:
- `Ctrl+B, R` reloads configuration from file
- All settings are reloaded (keybindings, prefix, terminal settings)
- Status bar shows "Config reloaded" confirmation
- Invalid config shows error but doesn't crash

### US5: Prefix Key Conflict Resolution

**As a** user
**I want** the Glide prefix key to not conflict with shell shortcuts
**So that** I can use both Glide and shell features

**Current Issue**: `Ctrl+B` is the default prefix, but it's also readline's "move back one character".

**Options** (to be decided):
1. Keep `Ctrl+B` as prefix, accept readline conflict (users can remap in config)
2. Change default prefix to a less common key (e.g., `Ctrl+Space`, `Ctrl+]`)
3. Use double-tap detection: single `Ctrl+B` → forward to shell, double `Ctrl+B` → prefix mode

**Recommendation**: Option 1 - Keep `Ctrl+B`, document the conflict, users can change in config.

---

## Technical Requirements

### Keyboard Handling Improvements

1. **Alt+Key Sequences**: Forward `ESC + key` to PTY for all Alt combinations
2. **Ctrl+Arrow**: Send proper escape sequences for Ctrl+Left/Right
3. **Home/End**: Verify escape sequences are correct for xterm
4. **Modifier Passthrough**: All modifiers (Ctrl, Alt, Shift) must be correctly encoded

### Alternate Screen Buffer

1. Handle `CSI ?1049h` - Enter alternate screen with save cursor
2. Handle `CSI ?1049l` - Leave alternate screen with restore cursor
3. Handle `CSI ?47h/l` - Older alternate buffer sequence
4. Handle `CSI ?1047h/l` - Variant alternate buffer
5. Maintain separate main and alternate buffers
6. Disable scrollback when in alternate mode

### Paste Performance (CRITICAL)

1. Investigate VS Code terminal paste latency - must feel instant
2. Consider bracketed paste mode (`CSI ?2004h/l`)
3. Test with native terminals to isolate VS Code vs Glide issue
4. Profile clipboard operations (clip.exe/powershell on WSL)
5. Optimize or bypass slow clipboard paths

---

## Priority Order

### Priority 1 - Critical (Blocking for Beta)
1. **Full Keyboard Transparency** - All shell shortcuts work (Alt+B/F, Home/End, Ctrl+Arrow, etc.)
2. **Alternate Screen Buffer** - vim/less exit cleanly and restore content
3. **Instant Paste** - No perceptible delay when pasting

### Priority 2 - Important
4. **Fix T578** - Ctrl+B,Ctrl+H (move_tab_left)
5. **Hot-Reload Config** - Ctrl+B,R to reload configuration

### Priority 3 - Completion
6. **Complete Phase 6** - Environment variables (GLIDE_TAB, terminal.term_type config)
7. **Integration Tests** - vim, less, fzf
8. **Unit Tests** - Keyboard sequences

### Deferred (Post-Beta)
- Signal handling optimization (resize delay)
- Clickable links (already working)
- Robust PTY handling
- Scrollback search
- Tab renaming

---

## Success Criteria

The Beta is complete when:

1. [ ] All readline shortcuts in the table above work correctly
2. [ ] vim opens and exits cleanly, restoring previous content
3. [ ] less opens and exits cleanly, restoring previous content
4. [ ] fzf continues to work correctly
5. [ ] git log with pager works correctly
6. [ ] `Ctrl+B,Ctrl+H` moves tab left
7. [ ] **Paste feels instant** (no perceptible delay)
8. [ ] `Ctrl+B, R` reloads configuration
9. [ ] All unit tests pass
10. [ ] Integration tests pass for vim, less, fzf

---

## Out of Scope for Beta

These features are explicitly deferred:

- **Scrollback search**: `Ctrl+B, /` to search history (future feature)
- **Tab renaming**: `Ctrl+B, N` to rename tabs (future feature)
- **Clickable links**: URLs clickable with Ctrl+Click (working, low priority)
- **Resize optimization**: Status bar resize delay (cosmetic, low priority)
- **Robust PTY handling**: Rate limiting, flood protection (stable enough)
