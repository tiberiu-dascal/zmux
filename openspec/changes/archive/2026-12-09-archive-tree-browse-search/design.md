## Context

The preview is built once per cursor position from a listing capped at 1000 entries (`previewEntryCap`) and rendered as flat lines. Preview focus (`p`) currently only scrolls. Extraction always unpacks the whole archive into a new folder next to it, after validating every entry path. Key bindings are single keys mapped to named actions, shown in the help overlay and editable in the settings menu.

## Goals / Non-Goals

**Goals:** browse any depth, search by name across the whole archive, extract one entry, no UI blocking, passwords still work.
**Non-Goals:** searching file contents; searching ordinary directories; regex/glob syntax (can be a later change); editing or deleting entries in an archive; an explorer that "enters" archives.

## Decisions

- **Tree lives in the preview pane (user's choice).** The explorer keeps showing disk. Pressing `p` on an archive switches the preview from the capped flat list to a tree and loads the full listing in the background; a loading indicator shows meanwhile. Leaving focus (`e`) keeps the state until the cursor moves to another item.
- **Build the tree from the flat listing.** Archive listings are flat paths, and some archives omit parent directory entries; missing parents are synthesised. Folders start collapsed, the root level is expanded.
- **Full listing for browse and search.** Browse uses the same upper bound as extraction validation, not the 1000-entry preview cap. A listing past that bound shows a truncation notice and search covers only what was loaded.
- **Search is a filter, not a find-next.** `/` opens an input; each keystroke recomputes matches (case-insensitive substring on the entry's base name). The tree then shows only matching entries and their ancestors, expanded. `Enter` closes the input and keeps the cursor on the first match with the filter active; `Esc` clears the filter. Substring-only matches the approved choice; computing it is cheap enough to run per keystroke on the loaded listing.
- **Keys.** New bindable actions: `search` (default `/`) and `expand`/`collapse` reuse `Enter`/`Parent` (`l`/`h`) while the tree is focused. `extract` (`x`) means "extract selected entry" when the tree is focused and "extract archive" otherwise. All appear in help and settings, and `Esc`/`Cancel` handling follows existing conventions.
- **Single-entry extraction.** Reuses the existing extraction target naming (`<archive>`, `<archive>_N`) and the existing unsafe-path validation. The selected path is passed to the backend after `--` or otherwise literally, never as a glob, so names with `*`, `[`, or a leading `-` are safe. A folder selection extracts its subtree. The result folder is removed on failure or cancel like full extraction.
- **Passwords.** The preview password already entered is kept in memory for the tree and reused for extraction of an entry; a wrong or missing one reuses the existing password prompt.

## Risks / Trade-offs

- Very large archives take time and memory to load fully. Mitigated by background loading, the existing bound, and cancelling when the cursor moves.
- Some tools handle path arguments differently (unzip treats arguments as patterns; unrar and 7z have their own switches). Each backend needs real-tool tests with awkward names.
- `x` meaning two things depending on focus could surprise users. The status bar hint and help text state which applies.
