# FZF Integration Workaround

## Issue

Due to PTY limitations in glide, `fzf` cannot directly access `/dev/tty` for reading input, which causes `Ctrl+R` (history search) and `Ctrl+T` (file search) to not work as expected.

## Workaround

Add this to your `~/.zshrc` **after** the `eval "$(fzf --zsh)"` line:

```zsh
# Glide-specific fzf workaround
if [[ -n "$GLIDE" ]]; then
    # Override fzf-history-widget to pipe history to fzf via stdin
    fzf-history-widget() {
        local selected
        setopt localoptions noglobsubst noposixbuiltins pipefail no_aliases noglob

        # Pipe history directly to fzf via stdin (NOT /dev/tty)
        selected="$(fc -rl 1 | \
            awk '!seen[$0]++ { print }' | \
            fzf --height=40% --reverse --tac --no-sort --exact \
                --query="${LBUFFER}" \
                --expect=enter \
                --bind=ctrl-r:toggle-sort \
                --scheme=history)"

        local ret=$?
        if [ -n "$selected" ]; then
            # Extract the command (remove history number)
            local cmd=$(echo "$selected" | sed 's/^[[:space:]]*[0-9]*[[:space:]]*//')
            LBUFFER="$cmd"
        fi
        zle reset-prompt
        return $ret
    }

    # Override fzf-file-widget to pipe find output to fzf via stdin
    fzf-file-widget() {
        setopt localoptions pipefail no_aliases
        local selected

        selected="$(find . -type f 2>/dev/null | \
            fzf --height=40% --reverse --multi \
                --query="${LBUFFER}")"

        local ret=$?
        if [ -n "$selected" ]; then
            LBUFFER="${LBUFFER}${selected} "
        fi
        zle reset-prompt
        return $ret
    }

    # Override fzf-cd-widget to pipe directories to fzf via stdin
    fzf-cd-widget() {
        setopt localoptions pipefail no_aliases
        local selected

        selected="$(find . -type d 2>/dev/null | \
            fzf --height=40% --reverse \
                --query="${LBUFFER}")"

        local ret=$?
        if [ -n "$selected" ]; then
            cd "$selected"
        fi
        zle reset-prompt
        return $ret
    }

    # Re-bind to our patched versions
    zle -N fzf-history-widget
    zle -N fzf-file-widget
    zle -N fzf-cd-widget
    bindkey '^R' fzf-history-widget
    bindkey '^T' fzf-file-widget
    bindkey '\ec' fzf-cd-widget
fi
```

## Alternative: Use Manual History Search

Instead of relying on fzf integration, you can search history manually:

```bash
# Search history and copy to command line
history | fzf

# Or create an alias
alias fh='fc -rl 1 | fzf --tac --no-sort | sed "s/^ *[0-9]* *//"'
```

Then use `fh` to search history and the result will be printed (you can then copy/paste or use command substitution).

## Why This Happens

Interactive programs like `fzf` need to read from `/dev/tty` (the controlling terminal) to capture user input while their stdin/stdout are redirected. The Go PTY library used by glide (`creack/pty`) does not call the Unix `login_tty()` function that properly sets up the controlling terminal with read/write permissions.

Terminal multiplexers written in Rust (like Zellij) use the `nix` crate which properly calls `login_tty()`, making `/dev/tty` both readable and writable for child processes.

## Status

We are investigating solutions including:
- Switching to a different PTY library
- Implementing CGO wrappers for `login_tty()`
- Contributing fixes upstream to `creack/pty`

This issue affects all interactive programs that require `/dev/tty` access (fzf, some vim plugins, etc.).
