# Proposal

## Why

Managing archives on Linux means remembering a different command and flag set per format (`tar`, `unzip`, `7z`, `unrar`, ...). zmux is a keyboard-driven TUI that detects an archive's type, previews its contents, and creates or extracts archives through the appropriate installed tool, on any Linux distribution.

## What Changes

- New Go (Bubble Tea) TUI, launched as `zmux` with no arguments, rooted at the current working directory.
- Three-pane layout: file explorer (left); on the right a preview pane (80% of height) over an item-info pane (20%); plus a status bar.
- Read-only archive content listing in the preview pane.
- Multi-select in the explorer; create an archive from the selection via a prompt with a format drop-down.
- Extract an archive into a new folder named after the archive, with a numeric suffix on collision.
- Archive type detection (magic bytes first, extension as fallback) and selection of an available external tool; no archive libraries are linked in.
- Long-running operations show a spinner and can be cancelled; cancelling removes partial output.
- Vim-style single-key default keybinds (no multi-key sequences), user-configurable via a TOML file.
- Built-in themes: Rose Pine, Catppuccin Mocha, Catppuccin Macchiato, Gruvbox; user-overridable colors.
- Out of scope (future): browsing inside an archive as a virtual filesystem, adding/removing entries in existing archives, passwords, selective extraction.

## Capabilities

### New Capabilities
- `explorer-layout`: three-pane layout, cwd start, navigation, multi-select, item info, status bar.
- `tool-discovery`: probing `$PATH` for archive tools and distro-aware install hints.
- `archive-detection`: identifying an archive's format and compression layers.
- `archive-preview`: asynchronous, capped, read-only listing of archive contents.
- `archive-create`: creating an archive from the selection via a prompt with format drop-down.
- `archive-extract`: extracting into a uniquely named folder, safely.
- `operation-control`: spinner, cancellation, and partial-output cleanup for long-running operations.
- `keymap-config`: default vim-style single-key bindings and TOML overrides.
- `themes`: built-in themes, semantic color roles, color-depth fallback, user overrides.

### Modified Capabilities

## Impact

- New Go module and `cmd/zmux` binary (greenfield; no existing code or specs).
- Dependencies: Bubble Tea ecosystem (bubbletea, bubbles, lipgloss), a TOML parser.
- Runtime dependencies are external tools only (e.g. `tar`, `gzip`, `xz`, `zstd`, `bzip2`, `unzip`, `zip`, `7z`/`7zz`, `unrar`, `bsdtar`); each is optional and its absence disables only the formats that need it.
- Config at `$XDG_CONFIG_HOME/zmux/config.toml` (default `~/.config/zmux/config.toml`).
