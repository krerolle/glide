<!--
  ============================================================================
  SYNC IMPACT REPORT
  ============================================================================
  Version change: (none) → 1.0.0

  Modified principles: N/A (initial creation)

  Added sections:
    - Core Principles (5 principles)
    - Architecture Standards
    - Development Workflow
    - Governance

  Removed sections: N/A (initial creation)

  Templates requiring updates:
    ✅ .specify/templates/plan-template.md - Constitution Check section compatible
    ✅ .specify/templates/spec-template.md - Requirements structure compatible
    ✅ .specify/templates/tasks-template.md - Task phases compatible
    ✅ .specify/templates/checklist-template.md - No changes needed

  Follow-up TODOs: None
  ============================================================================
-->

# Glide Constitution

## Core Principles

### I. Component-Based Architecture

All features MUST be implemented as self-contained components following the Lazygit TUI framework patterns:

- Components MUST be independently testable and documented
- Each component MUST have a single, clear responsibility (view management, PTY handling, layout, etc.)
- Cross-component communication MUST use defined interfaces, not direct struct access
- The View/Context system MUST be used for all UI state management

**Rationale**: The Lazygit architecture has proven its effectiveness for complex terminal UIs. Maintaining this separation enables parallel development, easier testing, and cleaner maintenance.

### II. Go Best Practices

All code MUST follow idiomatic Go patterns and conventions:

- Error handling MUST use explicit error returns, not panics for recoverable conditions
- Concurrency MUST use goroutines with proper synchronization via channels or sync primitives
- Interfaces MUST be defined by the consumer, kept minimal, and accepted as parameters
- Dependencies MUST be injected, not imported globally
- Package names MUST be short, lowercase, and descriptive

**Rationale**: Go's simplicity is its strength. Idiomatic code reduces cognitive load for contributors and leverages the language's design philosophy.

### III. Terminal Compatibility First

All terminal interactions MUST prioritize broad compatibility across terminal emulators:

- PTY operations MUST use the creack/pty library for cross-platform support
- Rendering MUST use tcell/v2 for consistent terminal I/O
- Mouse handling MUST degrade gracefully when not supported
- Color output MUST respect terminal capabilities (true color vs 256 vs 16)
- All UI MUST remain functional with keyboard-only navigation

**Rationale**: A terminal multiplexer must work everywhere. Users expect reliability across SSH sessions, different OSes, and various terminal emulators.

### IV. Test-Driven Quality

All features MUST maintain test coverage following the Red-Green-Refactor cycle:

- Unit tests MUST cover component logic in isolation with mocked dependencies
- Integration tests MUST verify component interactions and PTY behavior
- Tests MUST be deterministic—no flaky tests allowed in CI
- Test files MUST use the `_test.go` suffix and reside alongside production code
- Benchmarks MUST exist for performance-critical paths (scrolling, rendering)

**Rationale**: TUI applications have complex state interactions. Tests provide confidence during refactoring and document expected behavior.

### V. User Experience Standards

All user-facing features MUST prioritize discoverability and consistency:

- Keybindings MUST be discoverable via help system and YAML-configurable
- Scrollback MUST be smooth with configurable scroll-off margins
- Copy/paste MUST integrate with system clipboard when available
- Configuration MUST use YAML format with sensible defaults
- All operations MUST provide visual feedback within 100ms

**Rationale**: The project's goal is to improve upon tmux/screen/zellij. UX quality is the primary differentiator.

## Architecture Standards

### Technology Stack

- **Language**: Go 1.21+ with modules enabled
- **TUI Framework**: jesseduffield/gocui fork with tcell/v2
- **PTY Management**: creack/pty
- **Configuration**: YAML via gopkg.in/yaml.v3
- **Testing**: Go's standard testing package with testify for assertions

### Code Organization

```text
cmd/glide/           # Main entry point
internal/
  gui/               # Main GUI orchestration
  views/             # Individual view/pane implementations
  contexts/          # Context management and state
  layout/            # Layout calculation and positioning
  keybindings/       # Keybinding registration and handling
  config/            # Configuration loading and validation
  pty/               # PTY wrapper and management
  clipboard/         # System clipboard integration
pkg/                 # Reusable public packages (if any)
docs/                # User documentation
```

### Performance Constraints

- Frame rendering MUST complete within 16ms (60fps capable)
- Scrollback buffer MUST support 100,000+ lines without degradation
- Memory usage MUST stay under 50MB for typical usage (10 panes)
- Startup time MUST be under 200ms

## Development Workflow

### Branch Strategy

- Feature branches MUST follow format: `###-feature-name` (e.g., `001-basic-multiplexer`)
- All changes MUST go through pull request review
- CI MUST pass before merge (tests, linting, formatting)

### Code Review Requirements

- All PRs MUST have at least one approving review
- Reviewers MUST verify Constitution compliance
- Performance-impacting changes MUST include benchmark results

### Commit Standards

- Commits MUST use conventional commit format: `type(scope): description`
- Types: feat, fix, docs, test, refactor, perf, chore
- Breaking changes MUST be clearly marked in commit body

## Governance

### Amendment Process

1. Propose changes via pull request to this constitution
2. Document rationale and impact assessment
3. Obtain project maintainer approval
4. Update affected templates and documentation
5. Increment version per semantic versioning rules

### Version Policy

- **MAJOR**: Removal or incompatible redefinition of principles
- **MINOR**: Addition of new principles or significant expansions
- **PATCH**: Clarifications, typo fixes, non-semantic changes

### Compliance Review

- All PRs MUST include Constitution compliance self-assessment
- Violations MUST be justified in PR description or addressed
- Recurring violations trigger principle review discussion

**Version**: 1.0.0 | **Ratified**: 2025-12-05 | **Last Amended**: 2025-12-05
