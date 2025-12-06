# Glide - AI Agent Instructions

## Project Overview

Glide is a modern terminal multiplexer written in Go, inspired by Lazygit UI patterns.

## AI Communication Guidelines

**IMPORTANT**: When asking clarifying questions to the user:
- Ask questions **one at a time**, waiting for a response before asking the next
- This allows for focused, detailed answers and avoids overwhelming the user
- Exception: Simple yes/no confirmations can be grouped if closely related

## Development Workflow

### Commit Policy

**IMPORTANT**: After completing each task or logical group of tasks, commit the changes to the repository with a conventional commit message.

- Use format: `type(scope): description`
- Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `chore`
- Example: `feat(config): implement YAML configuration loading`

### Task Completion

When completing tasks from `specs/001-terminal-multiplexer/tasks.md`:
1. Implement the task
2. Run tests if applicable (`make test`)
3. Commit with descriptive message
4. **NEVER mark task as `[X]` without user's explicit confirmation**

**CRITICAL RULE**: Manual validation tasks (marked with "Manual test:" prefix) can ONLY be marked complete by the user after they perform the test and confirm the result. The AI must NOT assume success based on code changes alone.

## Technical Stack

- **Language**: Go 1.21+
- **CLI Framework**: github.com/spf13/cobra
- **TUI Framework**: github.com/jesseduffield/gocui + github.com/gdamore/tcell/v2
- **PTY**: github.com/creack/pty
- **Config**: gopkg.in/yaml.v3
- **Testing**: github.com/stretchr/testify

## Code Conventions

- Follow Go idioms and best practices
- Use interfaces for testability
- Explicit error handling (no panics for recoverable errors)
- Dependencies injected, not imported globally
- Package names: short, lowercase, descriptive
- **Test files**: All `*_test.go` files must include `//go:build tests` as the first line
  - Run tests with: `go test -tags=tests ./...` or `make test`
  - This isolates test code from production builds

## Project Structure

```
cmd/glide/           # Entry point with Cobra CLI
internal/            # Private packages
  gui/               # Main GUI orchestration
  views/             # Individual views (pane, statusbar, help)
  contexts/          # Mode management (normal, copy, resize)
  layout/            # Binary tree layout
  keybindings/       # Key registry and actions
  config/            # Configuration loading
  pty/               # PTY wrapper
  clipboard/         # System clipboard
  scrollback/        # Ring buffer
  session/           # Session persistence
tests/               # Integration tests and benchmarks
docs/                # User documentation
```
