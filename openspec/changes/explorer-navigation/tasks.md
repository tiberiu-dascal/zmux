# Tasks

## 1. Actions and config

- [x] 1.1 Add the actions `toggle_hidden`, `sort`, `sort_reverse`, `goto`, `bookmark_add`, `bookmarks`, `back`, `forward` to `keymap` with defaults and help order, and to the settings key list
- [x] 1.2 Verify how Bubble Tea reports `ctrl+i`; if it arrives as `tab`, change the `forward` default accordingly and note it in the README
- [x] 1.3 Add `Bookmarks []string` to `config.Config`: parse (list of strings, absolute only, de-duplicated, warnings otherwise), save only when non-empty, preserve across other saves

## 2. Listing options

- [x] 2.1 Add `fs.Sort(entries, key, reverse)` (folders first; name, size, time; name tie-break) with unit tests
- [x] 2.2 Keep the raw listing on the model and add `rebuild()` (hidden filter, sort, then explorer search filter if present) that keeps the cursor on the same entry or the nearest one
- [x] 2.3 Wire `toggle_hidden`, `sort` and `sort_reverse`, and show the header suffix when options differ from the default

## 3. Go to path and history

- [x] 3.1 Add the go-to-path prompt (`goto.go`) with `~` expansion, relative resolution, file-to-parent handling and inline errors; route keys to it while open
- [x] 3.2 Add the folder history stack with cursor memory, `back` and `forward`, capped at 100, and not pushed by reloads

## 4. Bookmarks

- [x] 4.1 Add `bookmark_add` with duplicate handling and an immediate config save
- [x] 4.2 Add the bookmark list overlay (`bookmarks.go`) with move, Enter to jump, `d` to remove, Esc to close, an empty-state message, and an error dialog for missing folders

## 5. Tests and docs

- [x] 5.1 UI tests: hidden toggle and cursor handling, marks on hidden entries, sort cycle and reverse, sort kept across folders, goto (absolute, `~`, relative, file, invalid), history back and forward, bookmarks add, duplicate, jump, remove, missing folder
- [x] 5.2 Config and keymap tests: bookmarks round-trip and warnings, new defaults, rebind and conflict handling
- [x] 5.3 Update the README key table and add a navigation section; run `make check` and `openspec validate explorer-navigation`
