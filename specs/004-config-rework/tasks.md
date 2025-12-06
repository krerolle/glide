# Tasks: Configuration System Rework

**Input**: Design documents from `/specs/004-config-rework/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Progress Summary

| Phase | Status | Notes |
|-------|--------|-------|
| 1. Cleanup | ✅ Complete | Removed unused config fields |
| 2. New Schema | ✅ Complete | Implemented new keybindings structure |
| 3. Keybinding Registration | ✅ Complete | Chord + direct bindings |
| 4. Integration | ✅ Complete | gui.go uses registry |
| 5. Polish | ✅ Complete | Documentation updated |
| 6. Remove Hardcoded | ✅ Complete | All bindings from config, mode removed |

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Config Cleanup 🧹

**Purpose**: Remove unused config fields, establish clean baseline

### Audit Current Usage
- [X] T101 Review `internal/config/config.go` for all fields
- [X] T102 Grep codebase for each config field usage
- [X] T103 Document which fields are actually used

### Remove Unused Fields
- [X] T104 Remove `GeneralConfig.SessionDir` field
- [X] T105 Remove `GeneralConfig.ColorMode` field
- [X] T106 Remove `SessionConfig` struct entirely
- [X] T107 Remove `ColorsConfig` struct entirely
- [X] T108 Remove `PresetsConfig` struct entirely
- [X] T109 Remove old `TabKeybindingsConfig` struct
- [X] T110 Remove `StatusBarConfig.ColorScheme` field

### Update Config Files
- [X] T111 Update `internal/config/defaults.go` (create if needed)
- [X] T112 Update `config.example.yaml` with only working options
- [X] T113 Add comments explaining each option

### Verification
- [X] T114 Run `make test` to verify nothing breaks
- [X] T115 Manual test: Glide starts with cleaned config

---

## Phase 2: New Keybindings Schema 📝

**Purpose**: Implement new keybindings configuration structure

### New Config Types
- [X] T201 Define new `KeybindingsConfig` struct with prefix, timeout_ms
- [X] T202 Add `Chord map[string]string` field for chord bindings
- [X] T203 Add `Direct map[string]string` field for direct bindings
- [X] T204 Update `Config` struct to use new `KeybindingsConfig`

### Validation
- [X] T205 Create `internal/config/validate.go`
- [X] T206 Implement `isValidAction()` with action allowlist
- [X] T207 Implement prefix validation (single lowercase letter)
- [~] T208 ~~Implement mode validation~~ - REMOVED (no mode concept)
- [X] T209 Implement chord key validation (single char)
- [X] T210 Implement direct key combo validation

### Defaults and Merging
- [X] T211 Define default keybindings in `defaults.go`
- [X] T212 Implement `MergeWithDefaults()` function
- [X] T213 Test: User config overrides specific bindings only

### Unit Tests
- [X] T214 [P] Test: Valid config passes validation
- [~] T215 ~~Test: Invalid mode rejected~~ - REMOVED (no mode concept)
- [X] T216 [P] Test: Invalid prefix rejected
- [X] T217 [P] Test: Unknown action rejected
- [X] T218 [P] Test: Merge preserves user overrides

---

## Phase 3: Keybinding Registration 🔑

**Purpose**: Allow dynamic keybinding registration from config

### ChordHandler Updates
- [X] T301 Bindings loaded from config at startup (no SetPrefix needed)
- [X] T302 Bindings registered via loop over config.Keybindings.Chord
- [X] T303 Timeout from config.Keybindings.TimeoutMs
- [X] T304 ChordHandler created with config values

### Key Parser
- [X] T305 ParsePrefixString in keybindings package handles "ctrl+x" format
- [X] T306 validateKeyCombo in validate.go parses key combos
- [X] T307 Support modifiers: ctrl, shift, alt
- [X] T308 Support special keys: left, right, up, down, home, end, pageup, pagedown
- [X] T309 Support letter/number keys

### DirectHandler (Mixed Mode)
- [X] T310 Create registry lookup in handleDirectKeybinding
- [X] T311 Load direct bindings from config into registry
- [X] T312 Check registry before hardcoded bindings
- [X] T313 Default direct bindings in mixed mode
- [X] T314 User bindings override defaults

### Unit Tests
- [~] T315-T320 Parser tests deferred - validation tests cover key validation

---

## Phase 4: GUI Integration 🔌

**Purpose**: Apply configuration in gui.go

### Config Application
- [X] T401 Update gui.go to use new keybindings schema
- [X] T402 Bindings registered from config.Keybindings.Chord in New()
- [X] T403 Prefix applied from config.Keybindings.Prefix
- [X] T404 Chord bindings registered via loop
- [X] T405 DirectHandler checks registry in mixed mode
- [X] T406 Direct bindings loaded from config + defaults

### Event Handling
- [X] T407 DirectHandler check before chord handler
- [X] T408 Keys forwarded to PTY if chord handler doesn't consume

### Hot-Reload
- [X] T409 Hot-reload via Ctrl+B,R works (applyConfig called)
- [X] T410 "Config reloaded" shown on success
- [X] T411 "Config error: <message>" shown on failure

### Manual Tests
- [X] T412 Test: Default config works (no config.yaml) ✅
- [X] T413 Test: Custom chord prefix (e.g., Ctrl+G) works
- [X] T414 Test: Custom chord binding works
- [~] T415 Test: Mixed mode direct bindings work - PARTIAL (registry works, hardcoded overrides)
- [X] T416 Test: Hot-reload applies new prefix
- [X] T417 Test: Invalid config shows error in status bar

---

## Phase 5: Polish ✨

**Purpose**: Error messages, documentation, edge cases

### Error Messages
- [X] T501 Include config file path in error messages (via loader.GetConfigPath())
- [X] T502 Include field context in ValidationError
- [~] T503 Suggest fix for common errors - deferred (nice to have)

### Documentation
- [X] T504 Update `config.example.yaml` with comprehensive comments
- [X] T505 Document all available actions
- [X] T506 Document key format for direct bindings (in config.example.yaml)
- [~] T507 Add migration notes for old config format - breaking change noted in commit

### Edge Cases
- [X] T508 Handle empty config file gracefully (MergeWithDefaults)
- [X] T509 Handle missing keybindings section (use defaults)
- [X] T510 Handle partial keybindings (merge with defaults)
- [~] T511 Warn if chord and direct bind same action differently - deferred

---

## Phase 6: Remove Hardcoded Keybindings 🔧

**Purpose**: Ensure ALL keybindings are config-driven, not hardcoded in gui.go

### Problem Statement

~~Currently, `handleDirectKeybinding()` has hardcoded bindings that ALWAYS execute,
ignoring the config file.~~ **FIXED**: All bindings now come from config.

### Remove Hardcoded Direct Bindings
- [X] T601 Remove hardcoded Shift+Left/Right from handleDirectKeybinding()
- [X] T602 Remove hardcoded Shift+PageUp/Down from handleDirectKeybinding()
- [X] T603 All direct bindings must come from registry lookup only

### Update Default Config
- [X] T604 Add shift+left/right to default Direct bindings in defaults.go
- [X] T605 Add shift+pageup/pagedown to default Direct bindings in defaults.go
- [X] T606 Ensure defaults are loaded into registry at startup

### Unified Key Handling
- [X] T607 handleDirectKeybinding() uses ONLY registry.Lookup()
- [X] T608 ~~Remove mode check~~ - Mode concept removed entirely
- [X] T609 Fallback behavior: if key not in registry, forward to PTY

### Update Config Loading
- [X] T610 loadKeybindingsFromConfig() ALWAYS loads direct bindings
- [X] T611 User direct bindings override default direct bindings (via MergeWithDefaults)
- [X] T612 Verify registry contains all expected bindings at startup

### Remove Mode from Code
- [X] T621 Remove `Mode` field from `KeybindingsConfig` struct
- [X] T622 Remove mode validation from `validate.go`
- [X] T623 Remove mode check from `handleDirectKeybinding()`
- [X] T624 Remove mode from `DefaultKeybindings()` in defaults.go
- [X] T625 Update `config.example.yaml` to remove mode option
- [X] T626 Update `glide config show` to not display mode

### Key Normalization Fix
- [X] T627 Normalize rune to lowercase in handleDirectKeybinding() before lookup
- [X] T628 Add unicode import to gui.go
- [X] T629 Verify alt+letter bindings work after normalization

### Tests
- [X] T613 Test: shift+left can be overridden to different action (via config)
- [ ] T614 Test: shift+left can be disabled by binding to empty action
- [X] T615 ~~Test: Custom direct binding works in chord mode~~ - N/A (no modes)
- [X] T616 Test: Default direct bindings work without config file (TestDefault)
- [X] T617 Test: User config overrides default shift+left binding (TestMergeWithDefaults)

### Manual Tests
- [ ] T618 Manual: Change shift+left to alt+left in config, verify it works
- [ ] T619 Manual: Disable shift+left entirely, verify it forwards to PTY
- [X] T620 Manual: Add custom binding alt+n: new_tab, verify it works ✅

---

## Carried Over from 003-terminal-beta

### Environment Setup
- [ ] T701 Add GLIDE_TAB=<tab-id> to PTY spawn environment
- [ ] T702 Manual test: echo $GLIDE_TAB shows tab ID
- [ ] T703 Manual test: Change term_type in config, verify with echo $TERM

### Future Enhancements (Post-Beta)
- [ ] T801 FUTURE: Multiple chord prefixes (Zellij-style)
- [ ] T802 INVESTIGATE: Mouse cursor highlight color (T237)

---

## Known Limitations

### T901 INVESTIGATE: Ctrl+key direct bindings don't work

**Problem**: Direct bindings using `ctrl+<letter>` (e.g., `ctrl+t`, `ctrl+w`) do not work.

**Root Cause**: The chord handler in `handleKeyEvent()` intercepts ALL `Ctrl+<letter>`
combinations to check if they match the chord prefix. Even if the key is not the prefix,
the chord handler processes it before direct bindings are checked.

**Current Behavior**:
1. Key event arrives (e.g., Ctrl+T)
2. `handleDirectKeybinding()` is called first but...
3. For Ctrl+letter, tcell may report differently than expected
4. Chord handler then processes and may forward to PTY

**Investigation Tasks**:
- [ ] T901a Trace key event flow for Ctrl+T vs Alt+T
- [ ] T901b Check if direct bindings are checked BEFORE chord handler
- [ ] T901c Determine if chord handler should only activate on exact prefix match
- [ ] T901d Consider: check direct registry FIRST, then chord handler

**Workaround**: Use `alt+<key>` or `shift+<key>` for direct bindings instead of `ctrl+<key>`.

**Impact**: Users cannot configure browser-style shortcuts like Ctrl+T (new tab) or Ctrl+W (close tab).

---

## Dependency Graph

```
Phase 1 (Cleanup) ──────────────────────┐
                                        │
Phase 2 (Schema) ───────────────────────┼──► Phase 4 (Integration) ──► Phase 6 (Remove Hardcoded)
                                        │           │
Phase 3 (Registration) ─────────────────┘           │
                                                    ▼
                                            Phase 5 (Polish)
```

---

## Priority Order

**Critical (P0)** - Must complete:
1. Phase 1: Cleanup ✅
2. Phase 2: New Schema ✅
3. Phase 3: Keybinding Registration ✅
4. Phase 4: Integration ✅
5. **Phase 6: Remove Hardcoded** ← CURRENT

**Important (P1)** - Should complete:
6. Phase 5: Polish ✅
7. T701-T703: Environment setup

**Future (P2)** - Post-beta:
8. T801-T802: Future enhancements

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Cleanup | 15 | Low | 1h |
| 2. New Schema | 18 | Medium | 2h |
| 3. Registration | 20 | Medium | 2h |
| 4. Integration | 17 | Medium | 1.5h |
| 5. Polish | 11 | Low | 1h |
| Carried Over | 7 | Low | 0.5h |
| **Total** | **88** | | **~8h** |
