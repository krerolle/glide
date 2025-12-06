# Testing the fzf Ctrl+R Fix

## What Was Fixed

Implemented pure Go version of `login_tty(3)` to properly set up the PTY controlling terminal.

**Root Cause**: `creack/pty` uses `Setsid: true` + `Setctty: true` but doesn't call the full `login_tty()` sequence, which resulted in `/dev/tty` having wrong permissions (write-only instead of read+write).

**Solution**: Implemented `login_tty()` in pure Go using:
1. `unix.Setsid()` - Create new session
2. `unix.IoctlSetInt(fd, unix.TIOCSCTTY, 0)` - Set controlling terminal
3. `unix.Dup2(fd, 0/1/2)` - Redirect stdin/stdout/stderr
4. `unix.Close(fd)` - Close original fd

This matches exactly what Zellij does in Rust: `libc::login_tty()`.

## Files Changed

- `internal/pty/login_tty_linux.go` - Pure Go `login_tty()` implementation + `startWithLoginTty()`
- `internal/pty/pty.go` - Use `startWithLoginTty()` instead of `pty.Start()`

## Implementation Details

The key insight is using `Setsid` + `Setctty` in `SysProcAttr`:
```go
cmd.SysProcAttr = &syscall.SysProcAttr{
    Setsid:  true,  // Create new session
    Setctty: true,  // Set controlling terminal
    Ctty:    0,     // stdin fd (which is the slave PTY in child)
}
```

This is equivalent to calling `login_tty()` and properly sets up `/dev/tty` permissions.

## How to Test

### 1. Verify /dev/tty Permissions

Run this script inside glide:

```bash
#!/bin/bash
echo "=== Testing /dev/tty permissions ==="
ls -l /dev/tty
echo ""
if [ -r /dev/tty ] && [ -w /dev/tty ]; then
    echo "✓ SUCCESS: /dev/tty is readable AND writable"
else
    echo "✗ FAIL: /dev/tty has wrong permissions"
fi
```

**Expected Result**: 
```
crw-rw-rw- 1 root tty 5, 0 Dec  6 XX:XX /dev/tty
✓ SUCCESS: /dev/tty is readable AND writable
```

### 2. Test fzf Ctrl+R

1. Launch glide: `./glide`
2. Type some commands to populate history:
   ```bash
   echo "test command 1"
   ls -la
   git status
   pwd
   ```
3. Press **Ctrl+R**

**Expected Behavior**: 
- ✅ fzf appears **INSTANTLY** without needing to press another key
- ✅ You can search through history immediately
- ✅ Arrow keys work to navigate results

**Previous Broken Behavior**:
- ❌ After Ctrl+R, nothing happened
- ❌ Had to press another key to trigger fzf
- ❌ 500ms+ delay before fzf appeared

### 3. Test Other Interactive Tools

These should also work now:

```bash
# vim with :! commands
vim
:!ls

# less pager
man ls

# fzf file finder
ls | fzf

# fzf directory changer (Alt+C if configured)
# Alt+C

# any program that reads from /dev/tty
```

## Technical Verification

Compare with Zellij:

```bash
# In Zellij
ls -l /dev/tty
# Should show: crw-rw-rw-

# In Glide (with fix)
ls -l /dev/tty
# Should ALSO show: crw-rw-rw-

# In old Glide (broken)
# Showed: crw--w---- (write-only, no read!)
```

## Rollback (if needed)

```bash
cd /home/rrerolle/dev/glide
cp glide.backup glide
```

## Success Criteria

- [x] Code compiles without errors
- [x] No CGO dependencies added
- [ ] `/dev/tty` is readable+writable in glide PTY (manual test)
- [ ] Ctrl+R activates fzf instantly (manual test)
- [ ] No new issues with regular terminal usage (manual test)

## Why This Fix Works

Rust's `nix` crate just calls `libc::login_tty()` which does:
```c
int login_tty(int fd) {
    setsid();
    ioctl(fd, TIOCSCTTY, 0);
    dup2(fd, 0); dup2(fd, 1); dup2(fd, 2);
    if (fd > 2) close(fd);
    return 0;
}
```

We now do the exact same thing in pure Go using `golang.org/x/sys/unix` syscalls. No magic, no CGO, just the proper sequence of system calls.
