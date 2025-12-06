# Changelog

All notable changes to Glide will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] - 2025-12-06 - Beta Release

### Added

- **Chord-based keybinding system** with configurable prefix key (default: Ctrl+B)
- **Config hot-reload** with transactional apply and validation rollback
- **fzf instant Ctrl+R** via PTY raw mode configuration (VMIN=1, VTIME=0)
- **Comprehensive config validation**: prefix conflicts, scrollback range, keybinding conflicts
- **Default configuration system**: works out-of-the-box without config file
- **Enhanced ANSI parser**: SU (Scroll Up), SD (Scroll Down), SO/SI (charset switching)
- **DEC Special character set** for proper htop box-drawing characters
- **Reverse Index (RI)** support for bidirectional less scrolling
- **Cursor key mode (DECCKM)** tracking for application vs normal mode
- **Debug logging** with GLIDE_DEBUG=1 environment variable
- **Usage documentation** (docs/usage.md) with troubleshooting and integration scenarios
- **Beta acceptance checklist** (specs/005-finalize-beta/beta-checklist.md)

### Fixed

- **Less upscroll** now works correctly (Reverse Index scroll region support)
- **Vim/less screen restoration** eliminates artifacts on exit
- **Alternate screen scrollback** properly disabled during vim/less/htop sessions
- **fzf Ctrl+R delay** eliminated (<10ms response time achieved)
- **Scroll region bounds** validation prevents crashes on malformed DECSTBM sequences
- **Config reload** preserves previous state on validation errors
- **Parser state machine** now handles control codes (0x0E, 0x0F) correctly

### Changed

- **Keybinding system** switched from direct bindings to chord-based prefix system
- **Config structure** simplified with defaults, validation, and hot-reload support
- **Scrollback behavior** now context-aware (disabled in alternate screen mode)
- **PTY configuration** uses raw mode for immediate input delivery
- **Test framework** consolidated with `//go:build tests` tag for all test files

### Performance

Measured in beta acceptance testing:

- Less scrolling: <100ms per scroll action (10 tests)
- Vim restore: <1s full screen restoration
- htop stability: Zero artifacts over 10+ minute sessions
- Config reload: <1s with validation and keybinding updates
- Ctrl+R response: <10ms to display fzf UI or native prompt

### Testing

- **24 unit tests added** for config validation, reload, and defaults
- **Integration tests** for less bidirectional scrolling, vim restore, htop rendering
- **Raw mode tests** for PTY VMIN/VTIME configuration
- **Beta checklist** with manual and automated validation gates

### Documentation

- README.md updated with chord keybindings and fzf integration
- docs/usage.md created with comprehensive troubleshooting guide
- config.example.yaml updated with all default values documented
- .github/copilot-instructions.md updated with beta workflow policies

### Known Issues

- Session persistence not yet implemented (planned for v0.3.0)
- Clipboard integration limited (planned for v0.3.0)
- Tab reordering not yet supported (planned for v0.3.0)

---

## [0.1.0] - 2025-11-XX - Alpha Release

### Added

- Initial terminal multiplexer implementation
- Tab-based interface with basic navigation
- Alternate screen buffer support
- Scrollback buffer with mouse wheel support
- Basic ANSI sequence parsing (CSI, SGR, cursor movement)
- PTY management with shell spawning
- TUI rendering with tcell/gocui

### Fixed

- Terminal rendering artifacts
- Cursor positioning in alternate screen mode
- Scroll region handling

### Known Issues

- Less cannot scroll up (Reverse Index missing)
- Vim exit leaves artifacts (screen restoration incomplete)
- htop box-drawing characters broken (DEC Special missing)
- fzf Ctrl+R has noticeable delay (PTY timeout issue)
- No configuration system (hardcoded keybindings)

---

## Legend

- **Added**: New features
- **Changed**: Changes in existing functionality
- **Deprecated**: Soon-to-be removed features
- **Removed**: Removed features
- **Fixed**: Bug fixes
- **Security**: Vulnerability fixes
- **Performance**: Performance improvements
- **Testing**: Test coverage improvements
- **Documentation**: Documentation updates
