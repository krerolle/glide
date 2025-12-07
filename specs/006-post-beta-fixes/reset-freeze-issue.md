# Issue: `reset` Command Freezes Glide

**Discovered**: 2025-12-07 during beta testing
**Severity**: Medium (not blocking beta release)
**Status**: Open

## Problem Description

When user types `reset` command in glide, the application freezes and requires manual kill to recover.

## Reproduction Steps

1. Launch glide: `./glide`
2. Type: `reset`
3. Press Enter
4. **Observed**: Glide freezes, terminal becomes unresponsive
5. **Required**: Kill glide process manually (Ctrl+C in parent terminal or `kill`)

## Expected Behavior

The `reset` command should:
- Clear terminal screen and state
- Reset terminal attributes (colors, cursor, etc.)
- Return to normal prompt
- NOT freeze the application

## Root Cause Analysis (Pending)

Possible causes:
1. **Terminal State Corruption**: `reset` sends complex escape sequences that may put terminal emulator in invalid state
2. **PTY Blocking**: PTY read/write may be blocking on unexpected sequence
3. **Parser Deadlock**: ANSI parser may enter infinite loop on certain reset sequences
4. **Screen Buffer Lock**: Terminal screen buffer mutex may deadlock during reset

## Investigation Tasks

- [ ] Capture full escape sequence sent by `reset` command
- [ ] Test with `strace -e read,write ./glide` to see where it blocks
- [ ] Add debug logging to parser.go to identify stuck state
- [ ] Test with simpler reset: `echo -e '\033c'` (RIS - Reset to Initial State)
- [ ] Review terminal.go Clear() method for potential deadlocks

## Workaround

Users should avoid using `reset` command. Use alternatives:
- `clear` - Clear screen only (works fine)
- `Ctrl+L` - Clear screen via keybinding (if implemented)
- Restart glide session if terminal state corrupted

## Priority

**Medium** - Does not affect normal usage patterns. Most users don't need `reset` frequently. Can be addressed in post-beta patch.

## Related Files

- `internal/terminal/parser.go` - ANSI escape sequence parser
- `internal/terminal/terminal.go` - Terminal state management
- `internal/pty/pty.go` - PTY read/write handling
- `internal/gui/gui.go` - Main event loop

## Success Criteria

- [ ] `reset` command executes without freezing
- [ ] Terminal state properly reset after command
- [ ] No deadlocks or blocking behavior
- [ ] Add integration test: `tests/integration/reset_test.go`

## Notes

Discovered during comprehensive beta manual testing. All other terminal commands and applications (vim, less, htop, etc.) work flawlessly. This is an edge case that does not impact beta release quality.
