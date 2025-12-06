# Glide Usage Guide

## Terminal Application Compatibility

Glide provides full compatibility with common terminal applications through proper ANSI sequence handling and PTY configuration.

### Tested Applications

#### vim
- Full screen editing with alternate screen buffer
- Syntax highlighting and colors preserved
- Bidirectional scrolling within vim
- Clean restoration of main screen on exit (`q` or `:q`)
- No residual artifacts after closing

#### less
- Bidirectional scrolling (arrows, PageUp/PageDn, u/d/b)
- Search functionality (`/` for forward, `?` for backward)
- Large file handling (tested with 5000+ line files)
- Smooth scroll region support via Reverse Index (RI)
- Clean exit and screen restoration

#### htop
- Box-drawing characters rendered correctly (DEC Special character set)
- Process list updates without artifacts
- Sorting and filtering work as expected
- Long-running sessions stable (tested 10+ minutes)

### Keyboard Shortcuts

#### History Search (Ctrl+R)

Glide supports instant history search with both native shell and **fzf**:

**With fzf** (recommended):
```bash
# Install fzf and add to ~/.zshrc or ~/.bashrc
eval "$(fzf --zsh)"   # for zsh
eval "$(fzf --bash)"  # for bash
```

- Press `Ctrl+R` → fzf UI displays instantly (<10ms)
- Type search query → results filter in real-time
- Use arrow keys to navigate results
- Press `Enter` to execute selected command

**Without fzf** (native shell):
- Press `Ctrl+R` → `(reverse-i-search):` prompt appears
- Type search query → matches cycle backward through history
- Press `Ctrl+R` again to cycle through matches
- Press `Enter` to execute or `Ctrl+C` to cancel

**Technical Details**:
Glide configures the PTY in raw mode (VMIN=1, VTIME=0) for immediate input delivery, eliminating inter-character timeout delays that would otherwise affect fzf's responsiveness.

#### Default Keybindings

All Glide commands use a prefix key (default `Ctrl+B`) to avoid conflicts with shell keybindings:

- `Ctrl+B` then `c` - Create new tab
- `Ctrl+B` then `n` - Next tab
- `Ctrl+B` then `p` - Previous tab
- `Ctrl+B` then `x` - Close current tab
- `Ctrl+B` then `r` - Reload configuration
- `Ctrl+B` then `q` - Quit Glide
- `Ctrl+B` then `?` - Show help

**Note**: The prefix key can be customized in `config.yaml` (see Configuration section).

### Scrollback

- Use `Shift+PageUp` / `Shift+PageDown` to scroll back through terminal output
- Scrollback buffer size configurable (default 10,000 lines, max 1,000,000)
- Scrollback automatically disabled in alternate screen mode (vim/less/htop)

## Configuration

### Default Configuration

Glide works out-of-the-box with sensible defaults:
```yaml
prefix: "Ctrl+B"
timeout_ms: 500
scrollback_lines: 10000
```

### Custom Configuration

Create `~/.config/glide/config.yaml` to override defaults:

```yaml
# Prefix key for all Glide commands
prefix: "Ctrl+G"

# Timeout for chord sequences (milliseconds)
timeout_ms: 800

# Scrollback buffer size (lines)
scrollback_lines: 50000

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

Configuration changes can be applied without restarting Glide:

1. Edit `config.yaml` with your changes
2. Press `Ctrl+B` then `r` (or your configured reload binding)
3. Status bar shows success or validation errors
4. Invalid changes are rejected, previous config retained

**Validation Rules**:
- Prefix must be a valid tcell key string (e.g., "Ctrl+B", "Alt+A")
- Keybindings must not conflict with prefix key
- Scrollback lines must be between 1,000 and 1,000,000
- Invalid YAML syntax will be rejected

## Troubleshooting

### Application-Specific Issues

**vim colors incorrect**:
- Ensure `TERM=xterm-256color` (set automatically by Glide)
- Check vim colorscheme compatibility with 256-color terminals

**less cannot scroll up**:
- Verify you're using a version supporting Reverse Index (RI)
- Update to `less` version 530+ if available

**htop box-drawing characters broken**:
- This was a known issue resolved in beta release
- Update to Glide v0.2.0+ with DEC Special character support

**fzf Ctrl+R has delay**:
- This was a known issue resolved in beta release
- Update to Glide v0.2.0+ with PTY raw mode configuration

### Performance Issues

**Scrolling feels slow**:
- Reduce scrollback buffer size in config.yaml
- Check system load (htop in a separate Glide tab)
- Verify GLIDE_DEBUG=0 (debug logging adds overhead)

**Memory usage high**:
- Reduce scrollback_lines in config.yaml
- Close unused tabs
- Consider increasing system swap if running many concurrent shells

### Debug Logging

Enable debug logging to troubleshoot issues:

```bash
GLIDE_DEBUG=1 glide
```

Debug log written to `/tmp/glide-debug.log`. Contains:
- Key event processing
- ANSI sequence parsing
- PTY read/write operations
- Config validation errors

**Warning**: Debug logging significantly impacts performance. Only enable for troubleshooting.

## Integration Scenarios

### Use Case: Development Workflow

1. **Tab 1**: Main editor (vim/nvim)
2. **Tab 2**: Test watcher (`cargo watch -x test`)
3. **Tab 3**: Build output (`make watch`)
4. **Tab 4**: Process monitor (htop)

Switch between tabs with `Ctrl+B n` / `Ctrl+B p` without disrupting each session's state.

### Use Case: System Administration

1. **Tab 1**: SSH to production server
2. **Tab 2**: Log tail (`tail -f /var/log/app.log | less`)
3. **Tab 3**: Local testing environment
4. **Tab 4**: Documentation (man pages, `less README.md`)

Hot-reload configuration to adjust keybindings without disconnecting SSH sessions.

### Use Case: Shell History Power User

With fzf integration:
1. Press `Ctrl+R` for instant fuzzy history search
2. Type partial command fragments (e.g., "docker ps" matches all docker ps variations)
3. Preview full command before executing
4. History synced across all Glide tabs in same session

## Performance Benchmarks

From Beta acceptance testing:

- **less scrolling**: <100ms per scroll action (10 tests)
- **vim restore**: <1s for full screen restoration (exit to main buffer)
- **htop stability**: Zero rendering artifacts over 10-minute session
- **config reload**: <1s with validation and keybinding registry update
- **Ctrl+R response**: <10ms to display fzf UI or native prompt

See `specs/005-finalize-beta/beta-checklist.md` for detailed results.

## Reporting Issues

If you encounter issues:

1. Enable debug logging (`GLIDE_DEBUG=1`)
2. Reproduce the issue
3. Capture `/tmp/glide-debug.log`
4. Open GitHub issue with:
   - Glide version (`glide --version`)
   - OS and terminal emulator
   - Reproduction steps
   - Debug log excerpt
   - Expected vs actual behavior

Known issues tracked in GitHub Issues: https://github.com/glide-term/glide/issues
