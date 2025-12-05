# Plan: Terminal Beta - Technical Implementation

**Spec**: 003-terminal-beta
**Date**: 2025-12-06

## Current State Analysis

### Working Features (from Alpha)
- Chord-based keybindings with Ctrl+B prefix
- Tab creation/closure/navigation
- Shell exit detection (tabs auto-close)
- Clean application exit
- Mouse selection and clipboard (with paste delay issue)
- Scrollback with Ctrl+B,U/D
- Basic keyboard forwarding (Ctrl+A-Z, arrows, function keys)

### Known Issues to Fix
1. **Keyboard**: Alt+key combinations not forwarded (Alt+B/F, Alt+Backspace, etc.)
2. **Keyboard**: Ctrl+Arrow not forwarded
3. **Keyboard**: Home/End may have wrong sequences
4. **Alternate Buffer**: Not implemented - vim/less don't restore screen on exit
5. **Bug T578**: Ctrl+B,Ctrl+H (move_tab_left) doesn't work
6. **Performance**: Paste has 1s+ delay in VS Code terminal

### Key Technical Gaps
1. `forwardKeyToPTY()` in gui.go doesn't handle Alt modifier
2. `forwardKeyToPTY()` doesn't handle Ctrl+Arrow sequences
3. No alternate screen buffer implementation in terminal.go
4. Parser doesn't handle CSI ?1049h/l sequences
5. Clipboard operations use synchronous powershell/clip.exe calls

---

## Architecture Changes

### Package Structure (modifications)
```
internal/
├── gui/
│   └── gui.go          # Fix keyboard forwarding, add config reload
├── terminal/
│   ├── terminal.go     # Add alternate buffer support
│   ├── parser.go       # Handle alternate buffer escape sequences
│   └── buffer.go       # Separate main/alt buffer management
├── clipboard/
│   └── clipboard.go    # Optimize paste performance
├── config/
│   └── config.go       # Add reload functionality
└── keybindings/
    └── chord.go        # Fix move_tab_left binding
```

### New Test Files
```
tests/
├── integration/
│   ├── vim_test.go     # vim open/edit/exit test
│   ├── less_test.go    # less scroll/exit test
│   └── fzf_test.go     # fzf selection test
└── keyboard/
    └── sequences_test.go # Key sequence encoding tests
```

---

## Technical Stack

### Dependencies (existing)
- `github.com/creack/pty` - PTY operations
- `github.com/gdamore/tcell/v2` - Terminal UI
- `gopkg.in/yaml.v3` - Configuration

### No New Dependencies Required
- Hot-reload via keybinding (no fsnotify needed)
- Integration tests use standard Go testing

---

## Implementation Phases

### Phase 1: Full Keyboard Transparency (Critical)

**Goal**: All readline/shell shortcuts work correctly

#### 1.1 Alt+Key Support
Files: `internal/gui/gui.go`

Current issue: Alt+key events are not converted to ESC + key sequences.

Changes:
1. In `forwardKeyToPTY()`, detect `tcell.ModAlt` modifier
2. For Alt+letter: send `ESC` (0x1b) followed by the letter
3. For Alt+Backspace: send `ESC` + DEL (0x1b 0x7f)
4. For Alt+special keys: send `ESC` + appropriate sequence

Code pattern:
```go
// Handle Alt modifier - prepend ESC
if mod&tcell.ModAlt != 0 {
    tab.Write([]byte{0x1b}) // ESC prefix for Alt
}
```

#### 1.2 Ctrl+Arrow Support
Files: `internal/gui/gui.go`

Current issue: Ctrl+Left/Right not handled.

Changes:
1. Add cases for `tcell.KeyLeft` and `tcell.KeyRight` with `tcell.ModCtrl`
2. Send xterm sequences: `ESC [1;5D` (Ctrl+Left), `ESC [1;5C` (Ctrl+Right)

Standard xterm modifier encoding:
- Modifier 2 = Shift
- Modifier 3 = Alt
- Modifier 5 = Ctrl
- Modifier 6 = Ctrl+Shift

#### 1.3 Home/End Verification
Files: `internal/gui/gui.go`

Current sequences:
- Home: `ESC [H`
- End: `ESC [F`

Verify these work with zsh/bash. If not, try:
- Home: `ESC [1~` or `ESC OH`
- End: `ESC [4~` or `ESC OF`

#### 1.4 Unit Tests for Key Sequences
Files: `internal/gui/gui_test.go` or `tests/keyboard/sequences_test.go`

Test cases:
- Alt+B → `\x1bb`
- Alt+F → `\x1bf`
- Alt+Backspace → `\x1b\x7f`
- Ctrl+Left → `\x1b[1;5D`
- Ctrl+Right → `\x1b[1;5C`
- Home → correct sequence
- End → correct sequence

### Phase 2: Alternate Screen Buffer (Critical)

**Goal**: vim, less exit cleanly and restore previous content

#### 2.1 Buffer Structure
Files: `internal/terminal/terminal.go`

Add fields:
```go
type Terminal struct {
    // ... existing fields
    mainBuffer    *ScreenBuffer  // Primary scrollback buffer
    altBuffer     *ScreenBuffer  // Alternate screen (no scrollback)
    activeBuffer  *ScreenBuffer  // Points to main or alt
    inAltScreen   bool
    savedCursor   CursorState    // Saved cursor for main buffer
    savedCursorAlt CursorState   // Saved cursor for alt buffer
}
```

#### 2.2 Buffer Switching Methods
Files: `internal/terminal/terminal.go`

```go
func (t *Terminal) EnterAlternateScreen() {
    if t.inAltScreen {
        return
    }
    t.savedCursor = t.cursor
    t.inAltScreen = true
    t.activeBuffer = t.altBuffer
    t.altBuffer.Clear()
    t.cursor = CursorState{Row: 0, Col: 0}
}

func (t *Terminal) LeaveAlternateScreen() {
    if !t.inAltScreen {
        return
    }
    t.inAltScreen = false
    t.activeBuffer = t.mainBuffer
    t.cursor = t.savedCursor
}
```

#### 2.3 Parser Escape Sequences
Files: `internal/terminal/parser.go`

Handle these sequences:
- `CSI ?1049h` - Enter alternate screen (with cursor save)
- `CSI ?1049l` - Leave alternate screen (with cursor restore)
- `CSI ?47h` - Enter alternate screen (older)
- `CSI ?47l` - Leave alternate screen (older)
- `CSI ?1047h` - Enter alternate screen (variant)
- `CSI ?1047l` - Leave alternate screen (variant)

#### 2.4 Scrollback Disabled in Alt Mode
Files: `internal/terminal/terminal.go`

In `ScrollUp()` and `ScrollDown()`:
```go
if t.inAltScreen {
    return // No scrollback in alternate mode
}
```

#### 2.5 Renderer Update
Files: `internal/terminal/renderer.go`

Ensure renderer uses `t.activeBuffer` instead of assuming main buffer.

### Phase 3: Instant Paste (Critical)

**Goal**: Paste feels instant, no perceptible delay

#### 3.1 Diagnose Current Issue
Files: `internal/clipboard/clipboard.go`, `internal/gui/gui.go`

Current flow:
1. Right-click detected
2. `clipboard.Paste()` called (synchronous)
3. On WSL: calls `powershell.exe Get-Clipboard` or reads from clip.exe
4. Text written to PTY

Suspected bottleneck: PowerShell startup time (~500ms-1s)

#### 3.2 Optimize WSL Clipboard
Options to investigate:

**Option A**: Use `/dev/clipboard` if available (WSL2)
```go
// Try direct file access first
if data, err := os.ReadFile("/dev/clipboard"); err == nil {
    return string(data), nil
}
```

**Option B**: Use `win32yank.exe` (faster than PowerShell)
- Install: `curl -sLo ~/bin/win32yank.exe https://github.com/equalsraf/win32yank/releases/latest/download/win32yank-x64.exe`
- Much faster than PowerShell

**Option C**: Cache clipboard content with periodic refresh
- Background goroutine polls clipboard every 100ms
- Paste reads from cache (instant)
- Trade-off: slightly stale data possible

**Option D**: Use xclip/xsel if X11 available
- `xclip -selection clipboard -o`
- Usually faster than PowerShell

#### 3.3 Async Clipboard with Feedback
If optimization not sufficient:
1. Show immediate visual feedback ("Pasting...")
2. Perform paste in background
3. Clear feedback when done

#### 3.4 Bracketed Paste Mode
Files: `internal/terminal/parser.go`, `internal/gui/gui.go`

If program requests bracketed paste (`CSI ?2004h`):
1. Track bracketed paste mode state
2. Wrap pasted content: `ESC [200~` + content + `ESC [201~`
3. This helps editors handle paste correctly

### Phase 4: Bug Fixes

#### 4.1 Fix T578: move_tab_left (Ctrl+B,Ctrl+H)
Files: `internal/keybindings/chord.go`, `internal/gui/gui.go`

Debug steps:
1. Add logging to see if Ctrl+H is received after Ctrl+B
2. Check if 'h' binding exists in ChordHandler
3. Verify action "move_tab_left" is handled in executeAction()

Likely issue: Ctrl+H sends backspace (0x08) not 'h' with Ctrl modifier.

Fix: In chord handler, recognize both:
- `tcell.KeyBackspace` with pending state → move_tab_left
- `rune 'h'` with Ctrl modifier → move_tab_left

#### 4.2 Remove T582 from tracking (false positive)
Files: `specs/002-terminal-polish/tasks.md`

Update tasks.md to mark T582 as "Not a bug".

### Phase 5: Hot-Reload Configuration

**Goal**: Ctrl+B,R reloads config without restart

#### 5.1 Reload Function
Files: `internal/config/config.go`

```go
func (c *Config) Reload(path string) error {
    newConfig, err := Load(path)
    if err != nil {
        return err
    }
    // Apply new values
    *c = *newConfig
    return nil
}
```

#### 5.2 Keybinding
Files: `internal/gui/gui.go`

Add to chord bindings:
```go
chordHandler.Bind('r', "reload_config", "Reload configuration")
```

In `executeAction()`:
```go
case "reload_config":
    if err := g.config.Reload(g.configPath); err != nil {
        g.statusBar.SetMessage("Config error: " + err.Error())
    } else {
        g.applyConfig()
        g.statusBar.SetMessage("Config reloaded")
    }
```

#### 5.3 Apply Config Changes
Files: `internal/gui/gui.go`

```go
func (g *Gui) applyConfig() {
    // Update chord handler prefix if changed
    // Update terminal settings
    // Rebuild keybindings
}
```

### Phase 6: Complete Environment Setup

#### 6.1 GLIDE_TAB Environment Variable
Files: `internal/pty/pty.go`

When spawning PTY:
```go
env = append(env, fmt.Sprintf("GLIDE_TAB=%s", tabID))
```

#### 6.2 Configurable TERM Type
Files: `internal/config/config.go`, `internal/pty/pty.go`

Config option:
```yaml
terminal:
  term_type: xterm-256color  # default
```

Apply in PTY spawn:
```go
termType := cfg.Terminal.TermType
if termType == "" {
    termType = "xterm-256color"
}
env = append(env, "TERM="+termType)
```

### Phase 7: Integration Tests

#### 7.1 Test Infrastructure
Files: `tests/integration/helpers_test.go`

```go
type GlideTestHarness struct {
    glide    *exec.Cmd
    pty      *os.File
    // Methods to send input, read output, wait for patterns
}
```

#### 7.2 vim Test
Files: `tests/integration/vim_test.go`

```go
func TestVimOpenAndExit(t *testing.T) {
    h := NewGlideTestHarness(t)
    defer h.Close()

    // Capture initial screen
    initialScreen := h.CaptureScreen()

    // Open vim
    h.SendCommand("vim\n")
    h.WaitForPattern("VIM - Vi IMproved")

    // Exit vim
    h.Send(":q\n")
    h.WaitForPrompt()

    // Verify screen restored
    finalScreen := h.CaptureScreen()
    // Screen should NOT contain vim content
    assert.NotContains(t, finalScreen, "VIM - Vi IMproved")
}
```

#### 7.3 less Test
Files: `tests/integration/less_test.go`

```go
func TestLessOpenAndExit(t *testing.T) {
    h := NewGlideTestHarness(t)
    defer h.Close()

    // Generate test content
    h.SendCommand("seq 1 100 | less\n")
    h.WaitForPattern(":")  // less prompt

    // Scroll
    h.Send("j")  // down
    h.Send("k")  // up

    // Exit
    h.Send("q")
    h.WaitForPrompt()

    // Verify screen restored (no less content)
}
```

#### 7.4 fzf Test
Files: `tests/integration/fzf_test.go`

```go
func TestFzfSelection(t *testing.T) {
    h := NewGlideTestHarness(t)
    defer h.Close()

    h.SendCommand("echo -e 'apple\\nbanana\\ncherry' | fzf\n")
    h.WaitForPattern(">")  // fzf prompt

    // Type filter
    h.Send("ban")
    h.WaitForPattern("banana")

    // Select
    h.Send("\n")
    h.WaitForPrompt()

    // Verify selection was output
    output := h.ReadOutput()
    assert.Contains(t, output, "banana")
}
```

---

## File Change Summary

| File | Changes |
|------|---------|
| `internal/gui/gui.go` | Alt+key, Ctrl+Arrow, config reload, fix Ctrl+H |
| `internal/terminal/terminal.go` | Alternate buffer, buffer switching |
| `internal/terminal/parser.go` | CSI ?1049h/l, ?47h/l, ?2004h/l sequences |
| `internal/terminal/renderer.go` | Use activeBuffer |
| `internal/clipboard/clipboard.go` | Optimize paste performance |
| `internal/config/config.go` | Reload function, terminal.term_type |
| `internal/pty/pty.go` | GLIDE_TAB env var, configurable TERM |
| `internal/keybindings/chord.go` | Fix Ctrl+H detection |
| `tests/integration/*.go` | New integration tests |
| `tests/keyboard/sequences_test.go` | New unit tests |

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Keyboard Transparency | 8 | Medium | 3h |
| 2. Alternate Screen Buffer | 10 | High | 4h |
| 3. Instant Paste | 5 | Medium | 2h |
| 4. Bug Fixes | 3 | Low | 1h |
| 5. Hot-Reload Config | 4 | Low | 1h |
| 6. Environment Setup | 3 | Low | 0.5h |
| 7. Integration Tests | 6 | Medium | 2h |
| **Total** | **39** | | **~13.5h** |

---

## Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| Alt+key not received by tcell | High | Test with debug logging, may need tcell config |
| Paste optimization insufficient | Medium | Implement multiple options, fallback to async |
| Integration tests flaky | Medium | Use robust wait patterns, generous timeouts |
| Alternate buffer edge cases | Medium | Test with multiple programs, handle partial sequences |
