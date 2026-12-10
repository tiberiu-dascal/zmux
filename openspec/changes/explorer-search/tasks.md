# Tasks

## 1. Explorer filter state

- [x] 1.1 Add `m.all` and the explorer search state (`input`, `searching`, `filter`); make `m.entries` the filtered view with `applyFilter` that keeps the cursor on the same entry when it is still listed
- [x] 1.2 Make `load` set `m.all`, clear the filter and close the input
- [x] 1.3 Make `rows()` reserve the extra search line while the input is open or a filter is active

## 2. Input handling

- [x] 2.1 Add `updateExplorerSearch` (enter keeps the filter, esc clears, up/down and ctrl+n/p move, other keys go to the input) and route to it from `Update` before the keymap
- [x] 2.2 Make the search action open explorer search when the explorer is focused; keep archive behaviour when the preview is focused; remove the explorer-to-archive search handoff (`wantSearch`)
- [x] 2.3 Make esc in the explorer clear an active filter

## 3. View

- [x] 3.1 Render the search line (query and match count) and a "No matches" message in the explorer
- [x] 3.2 Show search hints in the status bar while typing, and update the help text for `search`

## 4. Tests and docs

- [x] 4.1 UI tests: filter while typing, enter keeps and esc clears, no matches, up/down while typing, typed letters do not run actions, cursor stays on the same entry, filter cleared on folder change, marks survive filtering
- [x] 4.2 Update tests that expect `/` on an archive in the explorer to start archive search so they press `p` first
- [x] 4.3 Update the README key table and search section, including the behaviour change; run `make check` and `openspec validate explorer-search`
