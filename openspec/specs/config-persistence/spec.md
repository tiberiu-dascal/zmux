# config-persistence Specification

## Purpose
Defines how settings changed in the menu are written to `config.toml` safely and how existing configuration is preserved.

## Requirements

### Requirement: Save on change
The system SHALL write `config.toml` (at the same path the loader uses, creating the directory if needed) whenever a setting is confirmed in the settings menu.

#### Scenario: First save
- **WHEN** no config file exists and the user confirms a theme
- **THEN** `config.toml` is created containing that theme

### Requirement: Only customizations are written
The system SHALL write a key binding for an action only when it differs from the default, so future default changes still reach users who did not customize that action.

#### Scenario: Default key
- **WHEN** the user resets `quit` to defaults and saves
- **THEN** `config.toml` has no entry for `quit`

### Requirement: Preserve other settings
The system SHALL preserve settings it does not edit, including `[theme_overrides]` and bindings for actions the user did not change, and SHALL preserve the user's own bindings that were loaded from the file.

#### Scenario: Overrides survive
- **WHEN** `config.toml` has `[theme_overrides] accent = "#ff8800"` and the user changes the theme
- **THEN** the saved file still contains the accent override

### Requirement: Comments are not preserved, with a backup
The system SHALL regenerate the file on save, SHALL state that fact in the menu, and SHALL keep the previous file as `config.toml.bak` before the first rewrite of each session.

#### Scenario: Backup
- **WHEN** the user saves for the first time in a session and `config.toml` exists
- **THEN** its previous content is available in `config.toml.bak`

### Requirement: Atomic and failure-safe writes
The system SHALL write via a temporary file and rename so an interrupted write cannot corrupt the existing config, and SHALL, on failure (for example a read-only directory), keep the change active for the session and show an error saying it was not saved.

#### Scenario: Read-only config directory
- **WHEN** the config directory is not writable and the user confirms a theme
- **THEN** the theme is applied for the session and an error states the setting was not saved

### Requirement: Round-trip
The system SHALL load back exactly the settings it saved, producing no warnings.

#### Scenario: Reload
- **WHEN** settings are saved from the menu and zmux is restarted
- **THEN** the theme, background mode and key bindings are the same and no config warnings appear
