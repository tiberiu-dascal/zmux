# Proposal

## Why

Large folders are slow to scan by eye and by cursor. The preview already lets the user press `/` and filter an archive tree by name as they type; the explorer has no equivalent, so finding a file in a big directory means holding `j`. The same search should work on the explorer.

## What Changes

- In the explorer, the search action (`/` by default) opens a search input that filters the current folder's entries as the user types, with the same behaviour as archive search: case-insensitive substring match on names, Enter keeps the filter and stays on the first match, Esc clears it, a "No matches" message when nothing matches, and a header line showing the query and match count.
- `/` with the explorer focused now always searches the explorer. It no longer jumps into the archive under the cursor; archive search needs the preview focused first (`p`, then `/`). **Behaviour change** for users who relied on `/` from the explorer to search an archive.
- Changing folder or reloading the folder clears the filter. Marked entries stay marked while hidden by the filter.
- Help and status-bar hints describe the search as applying to the focused pane.

Out of scope: recursive search into sub-folders, regex or fuzzy matching, searching file contents, and changing archive search.

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `explorer-layout`: new requirement for filtering the explorer by name.
- `archive-browse`: the search action applies to the preview only when it is focused; it no longer starts from the explorer.

## Impact

- `internal/ui/model.go`: filtered entry list, search state, key routing while typing, `load` clears the filter.
- `internal/ui/view.go`: explorer header line with the query, "No matches", status-bar hints, help text.
- `internal/ui/browse.go`: the `/` branch in the explorer no longer starts archive search (`wantSearch` path from the explorer is removed).
- `README.md`: key table and search section.
- No change to the keymap: the existing `search` action is reused.
