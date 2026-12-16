# Proposal

## Why

The explorer only lists a folder by name (folders first) and moves one level at a time with `h` and `l`. Reaching a distant folder means many keypresses, there is no way to hide dotfiles or find the biggest or newest file, and a folder visited often has to be navigated to again from scratch.

## What Changes

- **Hidden-file toggle.** A new `toggle_hidden` action (`.` by default) hides or shows entries whose name starts with a dot. Hidden files are shown by default, as today.
- **Sort options.** A new `sort` action (`s` by default) cycles the sort key through name, size and modification time, and a new `sort_reverse` action (`S` by default) flips the order. Folders stay grouped before files. The default stays name ascending. The header shows the active sort when it is not the default.
- **Go to path.** A new `goto` action (`~` by default) opens a path prompt. It accepts absolute paths, `~`, and paths relative to the current folder, and Enter navigates there. A path to a file opens its folder with the cursor on that file. An invalid path shows an error and stays in place.
- **Bookmarks.** A new `bookmark_add` action (`m` by default) saves the current folder, and a new `bookmarks` action (`'` by default) opens a list to jump to, or remove (`d`), a bookmark. Bookmarks are saved in the config file.
- **Back and forward.** New `back` and `forward` actions (`ctrl+o` and `tab` by default, since terminals send `ctrl+i` as `tab`) walk the history of folders visited in this session.
- Settings menu and help list the new actions. Status-bar hints are unchanged except for the prompt and list views.

Out of scope: file operations (copy, move, rename, mkdir), tree view, fuzzy or recursive search, mouse support, nested archives, and persisting the hidden and sort choices between runs.

## Capabilities

### New Capabilities
- `explorer-navigation`: hidden-file toggle, sorting, go to path, bookmarks, and folder history.

### Modified Capabilities
- `keymap-config`: the new actions and their default keys.
- `config-persistence`: bookmarks are stored in the config file and round-trip with other settings.

## Impact

- `internal/fs/fs.go`: `List` stays name-sorted; a new `Sort(entries, key, reverse)` helper and a hidden filter.
- `internal/keymap/keymap.go`: new actions, defaults and help order.
- `internal/config/config.go`: a `Bookmarks []string` field, parsed and saved only when non-empty.
- `internal/ui/model.go`, `view.go`: view options (hidden, sort), history stack, header text, help text.
- `internal/ui/goto.go` (new): path prompt with `~` expansion. `internal/ui/bookmarks.go` (new): bookmark list overlay.
- `internal/ui/settings.go`: the new actions appear in the key list.
- `README.md`: key table and a navigation section.
- Interaction with explorer search: hidden and sort changes re-apply the active filter and keep the cursor on the same entry when it is still listed.
