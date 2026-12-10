# Proposal

## Why

Theme, background and key bindings can only be changed by hand-editing `config.toml`, which is hard to discover and easy to get wrong (bad key syntax, conflicts). A settings menu inside zmux makes configuration intuitive and gives immediate feedback.

## What Changes

- Add a full-screen settings menu opened with `,` (new `settings` action, remappable) with three sections: Theme, Appearance, Key bindings.
- Theme section lists the built-in themes and previews each live as the cursor moves; confirming applies and saves it, cancelling restores the previous theme.
- Appearance section toggles the transparent background.
- Key bindings section lists every action with its keys; the user can rebind an action by pressing the new key, add or remove an extra key, and reset an action to its default. Conflicts are surfaced and the user chooses which action keeps the key.
- Changes apply immediately without restart and are saved to `config.toml`.
- Saving regenerates `config.toml` from the effective settings; comments and formatting in the hand-edited file are not preserved. A backup of the previous file is kept as `config.toml.bak`.
- Editing individual theme colors is out of scope; `[theme_overrides]` in the file keeps working and is preserved on save.

## Capabilities

### New Capabilities
- `settings-menu`: the in-app menu for choosing theme, background mode and key bindings, including live preview, rebinding flow and conflict handling.
- `config-persistence`: saving settings changes to `config.toml` safely (atomic write, backup, preserved unknown-to-UI settings) and applying them live.

### Modified Capabilities

(none: the existing `keymap-config` and `themes` specs belong to the unarchived `initial-tui` change, so this change adds new capabilities only)

## Impact

- `internal/ui`: new settings mode, views and key capture; `Model` must accept a live-swapped keymap and theme.
- `internal/config`: add a writer (encode and atomic save) alongside the loader.
- `internal/keymap`: expose per-action defaults, conflict detection and a `settings` action bound to `,`.
- `internal/theme`: list of theme names for the menu.
- README: document the menu and the file-rewrite behavior.
- No new external dependencies expected (the existing TOML library can encode).
