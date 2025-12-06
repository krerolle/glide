# Spec: Configuration System Rework

## Overview

Rework Glide's configuration system to make keybindings fully configurable via YAML. Currently, keybindings are hardcoded in `gui.go` despite config structures existing in `config.go`. This spec defines a clean, minimal configuration system.

## Goals

1. **Functional keybindings config**: Chord prefix and bindings configurable from YAML
2. **Unified input handling**: Both chord and direct bindings always available
3. **Audit existing config**: Remove unused options, document what works
4. **Strict validation**: Reject invalid config with clear error messages
5. **Hot-reload support**: Apply config changes without restart

## Core Principles

### CRITICAL: Config File MUST Be Honored

**When `--config` is provided, the YAML file MUST be read and its values MUST override defaults.**

- The configuration file is the **single source of truth** for user preferences
- All config values from the file MUST take effect at runtime
- There must be NO disconnect between what `glide config show` displays and actual behavior

### CRITICAL: No Hardcoded Behavior

**All keybindings MUST be configurable from the YAML config file.**

- **Default values** may be hardcoded in Go code (in `defaults.go`)
- **Behavior** MUST always be driven by the config, never by hardcoded logic
- When `--config` is used, the YAML file MUST be read and allow overriding ALL defaults
- There should be NO keybindings in `gui.go` that cannot be changed via config

### CRITICAL: Key Normalization

**Key lookups MUST normalize case to match parsed config keys.**

- Parser stores runes as lowercase (`unicode.ToLower`)
- Runtime key events MUST be normalized before registry lookup
- This ensures `alt+n` in config matches `Alt+N` key press

**Wrong approach (case mismatch):**
```go
// BAD: ev.Rune() may be 'N' but config stores 'n'
regKey := keybindings.Key{Rune: ev.Rune(), ...}
```

**Correct approach (normalized):**
```go
// GOOD: Normalize to lowercase like parser does
r := unicode.ToLower(ev.Rune())
regKey := keybindings.Key{Rune: r, ...}
```

## Non-Goals (Post-Beta)

- Multiple chord prefixes (Zellij-style) - tracked as future enhancement
- Themes/color schemes beyond current implementation
- Plugin system for custom actions

## Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Keybinding format | Simple (`t: new_tab`) | Easy to read and write |
| Input handling | Always both chord + direct | Maximum flexibility, no mode switching |
| Defaults | Hardcoded in Go | No external file dependency |
| Hot-reload behavior | Merge with defaults | User only specifies overrides |
| Error handling | Strict - reject invalid config | Fail fast, clear feedback |
| Config scope | Keybindings + audit all sections | Clean up unused options |

## Configuration Schema

### New YAML Structure

```yaml
# Glide Configuration
# Location: ~/.config/glide/config.yaml

general:
  # Shell to spawn (default: $SHELL or /bin/sh)
  shell: /usr/bin/zsh

  # Lines to keep in scrollback buffer
  scrollback_lines: 10000

  # TERM environment variable (default: xterm-256color)
  term_type: xterm-256color

keybindings:
  # Chord prefix key (Ctrl + letter)
  # Examples: "b" (Ctrl+B), "g" (Ctrl+G), "a" (Ctrl+A like tmux)
  prefix: b

  # Chord timeout in milliseconds (how long to wait for second key)
  timeout_ms: 500

  # Chord bindings (prefix + key → action)
  chord:
    t: new_tab
    x: close_tab
    q: quit
    h: move_tab_left
    l: move_tab_right
    n: next_tab
    p: prev_tab
    u: scroll_page_up
    d: scroll_page_down
    r: reload_config

  # Direct bindings (always active, no prefix required)
  # Format: modifier+key: action
  # Use these for quick shortcuts that don't need the chord prefix
  direct:
    shift+left: prev_tab
    shift+right: next_tab
    shift+pageup: scroll_page_up
    shift+pagedown: scroll_page_down

status_bar:
  # Position: "top" or "bottom"
  position: bottom

  # Use Nerd Font icons (requires Nerd Font installed)
  use_nerd_fonts: false
```

## Default Keybindings Reference

### Chord Bindings (default prefix: Ctrl+B)

| Key | Action | Description |
|-----|--------|-------------|
| `t` | `new_tab` | Create a new tab |
| `x` | `close_tab` | Close current tab |
| `q` | `quit` | Quit Glide |
| `n` | `next_tab` | Switch to next tab |
| `p` | `prev_tab` | Switch to previous tab |
| `h` | `move_tab_left` | Move current tab left |
| `l` | `move_tab_right` | Move current tab right |
| `u` | `scroll_page_up` | Scroll up one page |
| `d` | `scroll_page_down` | Scroll down one page |
| `r` | `reload_config` | Reload configuration file |

### Direct Bindings (no prefix)

| Key | Action | Description |
|-----|--------|-------------|
| `shift+left` | `prev_tab` | Switch to previous tab |
| `shift+right` | `next_tab` | Switch to next tab |
| `shift+pageup` | `scroll_page_up` | Scroll up one page |
| `shift+pagedown` | `scroll_page_down` | Scroll down one page |

### Known Limitation: Ctrl+key Direct Bindings

**Direct bindings using `ctrl+<letter>` do NOT work** due to chord handler interference.

The chord handler intercepts all `Ctrl+<letter>` combinations to check if they match
the chord prefix (default: Ctrl+B). This prevents direct bindings like `ctrl+t` or
`ctrl+w` from working as expected.

**Workaround**: Use `alt+<key>` or `shift+<key>` for direct bindings instead.

**Future Enhancement**: Investigate chord handler modification to allow non-prefix
Ctrl combinations to pass through to direct binding handler.

### Available Actions

| Action | Description |
|--------|-------------|
| `new_tab` | Create a new tab |
| `close_tab` | Close current tab |
| `quit` | Quit Glide |
| `next_tab` | Switch to next tab |
| `prev_tab` | Switch to previous tab |
| `move_tab_left` | Move current tab left |
| `move_tab_right` | Move current tab right |
| `scroll_page_up` | Scroll up one page |
| `scroll_page_down` | Scroll down one page |
| `reload_config` | Reload configuration file |

### Key Format

**Chord keys**: Single lowercase letter (`t`, `x`, `q`, etc.)

**Direct keys** (mixed mode only):
- `ctrl+<key>` - Control modifier
- `shift+<key>` - Shift modifier
- `alt+<key>` - Alt modifier
- `ctrl+shift+<key>` - Multiple modifiers
- Special keys: `left`, `right`, `up`, `down`, `home`, `end`, `pageup`, `pagedown`

## Config Audit

### Currently Used (Keep)

| Section | Field | Status |
|---------|-------|--------|
| `general.shell` | ✅ Used | PTY spawn |
| `general.scrollback_lines` | ✅ Used | Terminal buffer |
| `general.term_type` | ✅ Used | TERM env var |
| `status_bar.position` | ✅ Used | Render position |
| `status_bar.use_nerd_fonts` | ✅ Used | Icon rendering |
| `keybindings.chord.prefix` | ⚠️ Parsed but not applied | Will be fixed |
| `keybindings.chord.timeout_ms` | ⚠️ Parsed but not applied | Will be fixed |

### Currently Unused (Remove)

| Section | Field | Reason |
|---------|-------|--------|
| `general.session_dir` | ❌ Not used | Session persistence not implemented |
| `general.color_mode` | ❌ Not used | Always uses terminal default |
| `status_bar.color_scheme` | ❌ Not used | No theme system |
| `session.auto_save` | ❌ Not used | Session persistence not implemented |
| `session.auto_restore` | ❌ Not used | Session persistence not implemented |
| `keybindings.tabs.*` | ❌ Not used | Replaced by new schema |
| `keybindings.global.*` | ❌ Not used | Replaced by new schema |
| `colors.*` | ❌ Not used | No color customization |
| `presets.*` | ❌ Not used | No preset system |

## Implementation

### Phase 1: Audit and Cleanup

1. Remove unused config fields from `config.go`
2. Update `config.example.yaml` with only working options
3. Update `Default()` function with minimal defaults

### Phase 2: Keybindings Implementation

1. Parse new keybindings schema
2. Implement `mode` selection (chord vs mixed)
3. Apply `prefix` to chord handler
4. Register chord bindings from config
5. Register direct bindings (mixed mode only)

### Phase 3: Validation

1. Validate action names against known actions
2. Validate key formats
3. Validate prefix is single letter
4. Return clear error messages

### Phase 4: Hot-Reload

1. On reload, re-parse config
2. Merge with defaults
3. Re-register all keybindings
4. Show success/error in status bar

## Migration

### Breaking Changes

- `keybindings.tabs.*` and `keybindings.global.*` sections removed
- `session.*` section removed
- `colors.*` section removed
- `presets.*` section removed

### Migration Path

Users with existing config:
1. Old configs will still load (unknown fields ignored)
2. Keybindings won't work until migrated to new format
3. `config.example.yaml` serves as migration reference

## Carried Over Tasks

From 003-terminal-beta:
- T601-T608: GLIDE_TAB environment variable
- T237: Mouse cursor highlight investigation (polish)

## Future Enhancements

### Multiple Chord Prefixes (Post-Beta)

Zellij-style multiple prefix keys for different action categories:

```yaml
keybindings:
  prefixes:
    pane:
      key: p  # Ctrl+P for pane actions
      bindings:
        h: focus_left
        l: focus_right
    tab:
      key: t  # Ctrl+T for tab actions
      bindings:
        n: new_tab
        x: close_tab
```

This is explicitly out of scope for beta but tracked for future implementation.
