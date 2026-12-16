# Spec Delta

## ADDED Requirements

### Requirement: Bookmarks are persisted
The system SHALL store bookmarks in the config file as a `bookmarks` list of absolute paths, write the key only when at least one bookmark exists, save it with the same atomic write and backup rules as other settings, and preserve it when other settings change.

#### Scenario: Add then restart
- **WHEN** the user adds a bookmark and restarts zmux
- **THEN** the bookmark is in the list

#### Scenario: Changing the theme keeps bookmarks
- **WHEN** the user changes the theme in the settings menu
- **THEN** the saved config still contains the bookmarks

#### Scenario: Invalid value
- **WHEN** `bookmarks` is not a list of strings
- **THEN** a warning is shown, the value is ignored, and zmux starts normally

#### Scenario: Relative entries ignored
- **WHEN** `bookmarks` contains a path that is not absolute
- **THEN** that entry is skipped with a warning
