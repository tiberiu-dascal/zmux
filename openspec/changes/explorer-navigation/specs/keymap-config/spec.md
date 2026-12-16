# Spec Delta

## ADDED Requirements

### Requirement: Navigation actions
The system SHALL provide the actions `toggle_hidden`, `sort`, `sort_reverse`, `goto`, `bookmark_add`, `bookmarks`, `back` and `forward`, with the default keys `.`, `s`, `S`, `~`, `m`, `'`, `ctrl+o` and `tab` (terminals send `ctrl+i` as `tab`). Like every action they SHALL be rebindable in the config file and in the settings menu, listed in the help overlay, and subject to the same conflict handling.

#### Scenario: Defaults
- **WHEN** zmux starts with no configuration
- **THEN** `.` toggles hidden files and `'` opens the bookmark list

#### Scenario: Rebind
- **WHEN** the config sets `goto = "ctrl+g"`
- **THEN** `ctrl+g` opens the path prompt and `~` no longer does

#### Scenario: Help lists the actions
- **WHEN** the user opens help
- **THEN** the navigation actions appear with their current keys
