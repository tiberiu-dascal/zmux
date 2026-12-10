# Design

## Context

Greenfield Go project; no existing code. See proposal.md for motivation. Constraints: Linux only, any distribution; static binary (`CGO_ENABLED=0`); all archive work delegated to external tools found at runtime.

## Goals / Non-Goals

**Goals:**
- Responsive TUI: no external process ever blocks the render/input loop.
- Explorer built on a source interface so a future archive-as-filesystem source plugs in without rewrite.
- Adding a format or tool is a data change in a registry, not new control flow.

**Non-Goals:**
- Linking archive libraries.
- Browsing inside archives, editing existing archives, passwords, selective extraction (future).
- Non-Linux platforms.

## Decisions

**Go + Bubble Tea (bubbletea, bubbles, lipgloss).** Chosen by the user. Elm-style model/update fits async messages from preview and operations.

**Layout of packages:**
```
cmd/zmux          main
internal/ui       root model, panes, prompts, help
internal/fs       Source interface + local-FS implementation
internal/archive  detect, registry (format -> tools), list/create/extract runners
internal/tools    PATH probing, os-release hints
internal/config   TOML load, validation, defaults
internal/keymap   action names, key parsing, resolution
internal/theme    palettes, roles, color-depth downgrade
```

**Explorer over a `Source` interface** (list dir, stat, parent). Only the local FS implements it in v1. Alternative: hard-wire `os` calls; rejected because v2 virtual archive browsing would need a rewrite.

**Detection:** read a bounded prefix, match magic bytes (zip `PK`, gzip `1f8b`, bzip2 `BZh`, xz `fd377a58`, zstd `28b52ffd`, 7z `377abcaf271c`, rar `Rar!`); for compressed streams, probe the inner tar by `ustar` magic at offset 257 using the decompressor tool via a bounded pipe, falling back to the extension (`.tar.gz`, `.tgz`, ...) when no decompressor is available. Alternative: extension only; rejected, extensions lie.

**Tool registry with ordered candidates** per format and per operation (list/create/extract), e.g. rar extract: `unrar`, `7z`, `7zz`, `bsdtar`. First installed wins. Each tool entry owns its argv builder and its list-output parser, normalizing to `Entry{Path, Size, ModTime, Mode, IsDir}`.

**Listing parsers use the most machine-readable mode:** `7z l -slt`, `bsdtar -tvf`, `tar -tvf` (with `LC_ALL=C` forced), `unzip -Z`. Parsers are unit-tested against captured fixtures. Alternative: one universal tool (`bsdtar`); rejected because it is not installed everywhere.

**Preview pipeline:** cursor change -> debounce (~150 ms) -> start a context-cancellable goroutine -> stream entries up to a cap -> emit a message; a generation counter drops stale results. Cancelled previews kill the process.

**Operations:** run tools with `exec.CommandContext` in their own process group (`Setpgid`); cancel sends SIGTERM to the group, then SIGKILL after a grace period. Create writes to a temporary name in the destination directory, then renames to the final name on success, so an interrupted create never leaves a valid-looking archive. Extract creates the target folder first and removes it on failure or cancel.

**Unique extract folder:** strip known archive extensions to get the base; scan the directory for `base` and `base_<N>` and choose `max(N)+1` (or `_1`). Creation uses `mkdir` (not check-then-create) and retries on `EEXIST` to avoid races.

**Extraction safety:** list entries first and reject absolute or `..`-escaping paths before extracting; additionally run the tool with its working directory set to the target folder and without options that allow absolute paths. After extraction, symlink targets are not followed outside the folder by zmux. Alternative: trust the tools; rejected because behavior differs across tools and versions.

**Keymap:** actions are string identifiers (`move_down`, `extract`, ...); defaults are a table in code. Config is TOML at `$XDG_CONFIG_HOME/zmux/config.toml`:
```toml
theme = "catppuccin-mocha"

[keys]
quit = ["q", "ctrl+q"]
extract = "e"

[theme_overrides]
accent = "#ff8800"
```
A key entry replaces that action's defaults; the key syntax is `ctrl+x`, `alt+x`, `shift+x`, or a single character/named key (`enter`, `space`, `up`). Sequences are rejected at load. Config problems become warnings shown at startup; they never abort.

**Themes:** each theme is a palette mapped to semantic roles (bg, fg, border, selection, dir, archive, marked, error, accent, ...). lipgloss handles color-profile downgrading; the 16-color case uses a role-to-ANSI table so the Linux console stays readable.

**Spinner:** `bubbles/spinner` in the status bar; one operation at a time, tracked by a state flag in the root model.

## Risks / Trade-offs

- [Listing output differs by tool version/locale] -> Force `LC_ALL=C`, prefer machine-readable modes, fixture tests, and degrade to a path-only listing if a line fails to parse.
- [Huge archives slow the preview] -> Entry cap, streaming read, cancellation on cursor move.
- [External tools missing] -> Per-format disabling, info-pane notice, distro hints.
- [Traversal / symlink attacks via tool quirks] -> Pre-list validation and confined working directory; documented as best effort with a test corpus of malicious archives.
- [Cancel leaves partial data if the tool forks away] -> Process-group kill; cleanup runs after the process exits.
- [Detecting tar inside compression needs a decompressor] -> Extension fallback when unavailable.
- [Many tool-specific code paths] -> Registry keeps them data-driven; each tool has fixture tests.
