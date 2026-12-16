# Design

## Context

`fs.Local.List` reads a directory and returns entries sorted folders-first then by lower-cased name. The explorer model keeps `m.entries`, `m.cursor` and `m.offset`, and `load` replaces them. The in-flight `explorer-search` change makes `m.all` the full listing and `m.entries` the filtered view, rebuilt by `applyFilter`. Actions are named in `internal/keymap` and routed in `Update`; overlays such as the create prompt (`prompt.go`) own the keyboard while open. Config is TOML (`internal/config`) with top-level keys parsed leniently, unknown keys reported, and saves that write only customizations.

## Goals / Non-Goals

**Goals:**
- Fewer keypresses to reach a folder (goto, bookmarks, history).
- Control over what is listed and in what order (hidden, sort).
- No change to default behaviour.

**Non-Goals:**
- File operations, tree view, fuzzy or recursive search, mouse, nested archives, persisting hidden and sort.

## Decisions

- **View options live in the UI model.** `hidden bool`, `sortKey` and `sortRev` sit on the model. `fs.Local.List` stays unchanged and name-sorted, so `fs` tests and other callers keep working. A pure `fs.Sort(entries, key, reverse)` re-sorts a copy. Alternative (passing options into `List`) rejected: it widens the `Source` interface for something that is purely presentational.
- **Pipeline.** `load` stores the raw listing in `m.raw`. `rebuild()` applies hidden filtering, then sort, then the explorer search filter (producing `m.entries`). Toggle, sort and reverse call `rebuild()` and re-target the cursor to the entry that was current, else the nearest index. This depends on `explorer-search` landing first (`m.all`, `applyFilter`); if it does not, `rebuild()` simply skips the filter step.
- **Sort order.** Folders stay first regardless of key. Name: case-insensitive ascending. Size and time: descending (largest, newest first), because that is what the user usually wants when choosing that key. `sort_reverse` inverts within the groups. Ties fall back to name ascending so the order is stable. Folder size sorts by name since directory sizes are not meaningful.
- **Header.** The path line gets a suffix such as `  [size ↓ · no hidden]` only when something differs from the default.
- **Go to path.** A `textinput` prompt in `goto.go`, same overlay pattern as the create prompt. Resolution: expand `~` and `~/`, join relative paths with the current folder, `filepath.Clean`, then `os.Stat`. A directory navigates via `load`; a file navigates to its parent and places the cursor on it (after rebuild, so hidden or filtered entries are handled by clearing the filter). Errors are shown inline in the prompt. No tab completion in this change.
- **Bookmarks.** `config.Config.Bookmarks []string`. Parsing accepts a list of strings, skips non-absolute entries with a warning, and de-duplicates. `Save` writes `bookmarks` only when non-empty, alongside the existing fields, so the "only customizations" rule and the unknown-key handling stay intact. The overlay in `bookmarks.go` is a simple list (j/k, Enter, `d`, Esc) using the existing keymap for movement. Adding and removing save immediately and report save failures in the status line as the settings menu does.
- **History.** A `[]string` stack with an index on the model, pushed by `visit` (used by enter, parent, goto and bookmarks) when the folder changes (not by reload after an operation, and not by `back` and `forward` themselves). Each entry also records the last cursor name so `back` restores it. Capped at 100 entries. Bubble Tea reports `ctrl+i` as `tab`, so `forward` defaults to `tab` (Tab is otherwise unused in the explorer); this is noted in the README.
- **Marks** are keyed by path and unaffected by hiding, sorting or changing folder, as today.
- **Keys.** New actions are appended to `keymap.Actions`; defaults avoid every existing default (`.`, `s`, `S`, `~`, `m`, `'`, `ctrl+o`, `tab` are all free). Single-key rule is respected.

## Risks / Trade-offs

- Tab is the forward key because terminals cannot tell it from `ctrl+i`; a user who wants Tab for something else can rebind `forward`.
- Hidden state is not persisted, so users who always want dotfiles hidden press `.` each run. A persisted setting can follow if requested.
- The change touches the same model fields as `explorer-search`; merge order matters (see the pipeline decision).
- Bookmarks pointing at removed or unmounted folders stay in the list and fail with an error when used; the user removes them with `d`.
