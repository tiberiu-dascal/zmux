## ADDED Requirements

### Requirement: Trash delete
The system SHALL move entries to the freedesktop trash (`$XDG_DATA_HOME/Trash`, default `~/.local/share/Trash`) on `d`, using `gio trash` or `trash-put` for files on another filesystem, and SHALL report an error and remove nothing when neither exists.

#### Scenario: Cross-device file without tool
- **WHEN** a file on another filesystem is trashed and no helper is installed
- **THEN** an error dialog is shown and the file remains
