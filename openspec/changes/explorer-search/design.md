# Design

## Context

Archive search lives in `internal/ui/browse.go`: a `textinput`, a `tree.filter`, `updateSearch` handling Enter, Esc, up and down, and a header line that `treeHeader` accounts for in scrolling. `model.go` routes keys to it while `m.br.searching && m.pvFocus`, and its `keymap.Search` branch currently starts archive search from either pane (setting `wantSearch` and focusing the preview). The explorer renders `m.entries` with `m.cursor` and `m.offset`; `load` replaces `m.entries` and resets the cursor; `current()`, marks and the actions all use `m.entries[m.cursor]`. `rows()` already reserves one header line (the path) for the explorer.

## Goals / Non-Goals

**Goals:**
- Same feel as archive search: type to filter, Enter keeps the filter, Esc clears, "No matches", header with the query.

**Non-Goals:**
- Recursive search, fuzzy or regex matching, content search, changes to archive search.

## Decisions

- **Filtered list.** Keep the full folder listing in `m.all` and make `m.entries` the filtered view (rebuilt by `applyFilter`, preserving order: folders first). All existing code keeps using `m.entries`, so cursor, marks and actions need no change. Alternative (an index slice) rejected because it touches every `m.entries` use (13 places).
- **State.** `exSearch{input textinput.Model, searching bool, filter string}` on the model, mirroring `browse`. Typing updates `filter` and calls `applyFilter`, then re-targets the cursor to the entry that was current if still listed, otherwise index 0, and returns `cursorChanged()` so the preview follows.
- **Key routing.** Add a branch next to the archive one in `Update`: `m.ex.searching && !m.pvFocus` goes to `updateExplorerSearch` (Enter, Esc, up, down, ctrl+n/p, else the input), which wins over the keymap so typed letters never trigger actions.
- **Search action.** With the explorer focused, `keymap.Search` opens explorer search. With the preview focused it keeps today's archive behaviour (including the large-archive and "select an archive" messages). The `wantSearch` handoff from the explorer is removed; `maybeBrowse` no longer opens a search.
- **Esc.** In the explorer, Esc while typing or while a filter is active clears it. Esc with no filter behaves as today.
- **Header.** The explorer shows the path line, then a search line (`/ query` while typing, `/ query  N match(es)` afterwards) only when a filter or input is open. `rows()` subtracts that extra line, and the explorer render and `ensureVisible` use it.
- **Lifetime.** `load` sets `m.all`, clears the filter and closes the input, so changing folder or reloading after an operation shows the full listing. Marks are untouched (they are keyed by path); the "N marked" count and operations include hidden marked entries.
- **Entering a folder while filtered** goes through `load`, which clears the filter.
- **Empty result.** `current()` already returns false for an empty list, so entry actions are no-ops; the view shows "No matches".
- **Hints and help.** While searching, the status bar shows `enter jump · esc clear · ↑/↓ move` (as for archive search). Help text for `search` becomes "search the focused pane".
- **Case matching.** `strings.Contains(strings.ToLower(name), strings.ToLower(filter))`, the same as the tree.

## Risks / Trade-offs

- Behaviour change: `/` from the explorer no longer jumps into the archive. It is documented in the README and release notes; archive search is one extra key (`p`).
- Clearing the filter on reload means a delete or create while filtered shows the full list again.
- Hidden marked entries are still acted on; the marked count makes this visible but a user could miss it.
