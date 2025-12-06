# Glide

A modern terminal multiplexer written in Go, designed for simplicity and full terminal compatibility.

## Features

- **Chord-Based Keybindings**: Prefix key system (default `Ctrl+B`) avoids conflicts with shell commands
- **Terminal Application Support**: vim, less, htop work flawlessly with proper alternate screen handling
- **Instant History Search**: Full fzf integration with zero-delay Ctrl+R (PTY raw mode)
- **Hot-Reload Configuration**: Update keybindings and settings without restart
- **Smooth Scrollback**: 10k-1M line buffer with automatic alternate screen detection
- **Transparent Workflow**: Your shell and applications work exactly as in native terminal

## Installation

```bash
go install github.com/glide-term/glide/cmd/glide@latest
```

Or build from source:

```bash
git clone https://github.com/glide-term/glide.git
cd glide
make build
```

## Requirements

- Go 1.21+
- A terminal with true color support (xterm-256color)
- [fzf](https://github.com/junegunn/fzf) recommended for enhanced Ctrl+R history search

## Quick Start

```bash
# Start glide with default configuration
glide

# Configuration file automatically created at ~/.config/glide/config.yaml
```

## Keybindings

All Glide commands use a **prefix key** (default `Ctrl+B`) followed by a command key:

### Tab Management

| Keys | Action |
|------|--------|
| `Ctrl+B` then `c` | New tab |
| `Ctrl+B` then `x` | Close current tab |
| `Ctrl+B` then `n` | Next tab |
| `Ctrl+B` then `p` | Previous tab |

### System

| Keys | Action |
|------|--------|
| `Ctrl+B` then `r` | Reload configuration (hot-reload) |
| `Ctrl+B` then `q` | Quit Glide |
| `Ctrl+B` then `?` | Show help |

### Scrolling

| Key | Action |
|-----|--------|
| `Shift+PageUp` | Scroll page up |
| `Shift+PageDown` | Scroll page down |
| Mouse wheel | Scroll up/down |

**Note**: Scrollback automatically disabled when using vim/less/htop (alternate screen mode).

### Shell Integration

| Key | Action |
|-----|--------|
| `Ctrl+R` | History search (native or fzf) - **instant response** |
| `Ctrl+C` | Interrupt current process |
| `Ctrl+D` | EOF / exit shell |
| `Ctrl+L` | Clear screen |

All standard shell keybindings work without interference from Glide.

## Terminal Application Compatibility

Glide has been extensively tested with common terminal applications:

### ✅ vim/nvim
- Full screen editing with syntax highlighting
- Alternate screen buffer with proper restoration
- Clean exit with no artifacts

### ✅ less
- Bidirectional scrolling (arrows, PageUp/PageDn, u/d)
- Search functionality (/, ?)
- Large file handling (5000+ lines tested)

### ✅ htop
- Box-drawing characters rendered correctly
- Process list updates without artifacts
- Long-running sessions stable (10+ minutes tested)

### ✅ fzf Integration
- Ctrl+R triggers instant fuzzy history search (<10ms)
- Real-time filtering as you type
- Full preview and multi-select support

See [docs/usage.md](docs/usage.md) for detailed compatibility information.

## Configuration

Configuration file: `~/.config/glide/config.yaml`

## Configuration

Configuration file: `~/.config/glide/config.yaml`

Glide works out-of-the-box with sensible defaults. Create a config file to customize:

```yaml
# Prefix key for all Glide commands (default: Ctrl+B)
prefix: "Ctrl+B"

# Timeout for chord sequences in milliseconds (default: 500)
timeout_ms: 500

# Scrollback buffer size in lines (default: 10000, max: 1000000)
scrollback_lines: 10000

# Keybindings for actions after prefix
keybindings:
  new_tab: "c"
  next_tab: "n"
  prev_tab: "p"
  close_tab: "x"
  reload_config: "r"
  quit: "q"
  help: "?"
```

### Hot-Reload

Changes to `config.yaml` can be applied without restarting:

1. Edit your configuration file
2. Press `Ctrl+B` then `r` (or your configured reload binding)
3. Status bar shows success or validation errors
4. Invalid changes are rejected, previous config retained

**Validation**:
- Prefix must be a valid key (e.g., "Ctrl+B", "Alt+G")
- Keybindings must not conflict with prefix
- Scrollback lines must be 1,000 to 1,000,000

See `config.example.yaml` for full configuration options.

## Beta Release (v0.2.0)

This beta release focuses on terminal transparency and reliability:

### Fixed Issues

- ✅ Bidirectional scrolling in less (Reverse Index support)
- ✅ vim/less screen restoration artifacts eliminated
- ✅ htop box-drawing characters (DEC Special character set)
- ✅ fzf Ctrl+R instant response (PTY raw mode configuration)
- ✅ Config validation and hot-reload stability

### Performance

From acceptance testing:
- less scrolling: <100ms per action
- vim restore: <1s full screen restoration  
- htop: zero artifacts over 10+ minute sessions
- Ctrl+R: <10ms fzf UI display
- Config reload: <1s with validation

See `specs/005-finalize-beta/beta-checklist.md` for detailed results.

## Documentation

- [Usage Guide](docs/usage.md) - Detailed application compatibility and troubleshooting
- [Configuration Example](config.example.yaml) - Full config reference
- [Specification](specs/005-finalize-beta/spec.md) - Beta feature specifications

## Development

```bash
# Run tests
make test

# Build binary
make build

# Enable debug logging
GLIDE_DEBUG=1 glide
```

Debug logs written to `/tmp/glide-debug.log`.

## Contributing

Contributions welcome! Please:
1. Check existing issues before starting work
2. Follow Go idioms and project conventions (see `.github/copilot-instructions.md`)
3. Add tests for new features (`//go:build tests` tag required)
4. Commit with conventional commit messages (`feat:`, `fix:`, etc.)

## License

MIT License
