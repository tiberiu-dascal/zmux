## Why

The archive preview is a flat, capped list of paths. Users cannot see structure below the first level, cannot find one file in a large archive, and must extract the whole archive to get one file out.

## What Changes

- The preview pane shows archive contents as a collapsible tree. Focusing the preview (`p`) lets the user move through it, expand and collapse folders, and drill into any depth. The explorer stays on disk.
- A search key (`/`, configurable) opens a filter box: typing filters the whole archive by file name (case-insensitive substring), shows matches with their folders expanded, and lets the user jump to a match.
- The user can extract the selected file or folder from the tree, without extracting the rest of the archive.
- Search and extract cover the whole archive, not only the capped preview listing.
- Password-protected archives keep working: the password entered for the preview is reused.

## Capabilities

### New Capabilities

- `archive-browse`: tree browsing, name search, and entry selection inside the preview pane.

### Modified Capabilities

- `archive-extract`: adds extraction of a single selected entry.

## Impact

- `internal/ui` (preview state, tree model, keys, view), `internal/keymap` (new actions), `internal/archive` (partial extraction per backend, full listing), `README.md`, help overlay and settings menu (new actions appear there).
- No config format change beyond new bindable actions.
