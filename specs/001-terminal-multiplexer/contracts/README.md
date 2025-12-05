# Internal API Contracts

This directory contains the internal API contracts for the Glide terminal multiplexer.
Since this is a standalone CLI application without external APIs, these contracts define
the internal component interfaces.

## Files

- `gui.go` - GUI component interfaces
- `pane.go` - Pane management interfaces
- `clipboard.go` - Clipboard integration interface
- `config.go` - Configuration loading interface
- `session.go` - Session persistence interface
