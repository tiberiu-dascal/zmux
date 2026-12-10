## MODIFIED Requirements

### Requirement: Result feedback
The system SHALL report success or the tool's error in a dialog that the user acknowledges, and refresh the explorer so the new archive appears.

#### Scenario: Tool fails
- **WHEN** the creation tool exits non-zero
- **THEN** an error dialog shows the failure and no partial archive remains

## ADDED Requirements

### Requirement: Selection cleared after creation
The system SHALL clear the marked entries after an archive is created successfully, and SHALL keep them when creation fails or is cancelled.

#### Scenario: Created
- **WHEN** an archive is created from several marked entries
- **THEN** no entries remain marked

### Requirement: Symlinked source folders
The system SHALL archive a source that is a symlink to a folder with the folder's contents under the link's name, SHALL keep links found inside folders as links, and SHALL refuse a destination inside the link's target.

#### Scenario: Linked folder
- **WHEN** `~/REPOS`, a symlink to a folder, is archived
- **THEN** the archive contains `REPOS/` with the folder's files, not a bare link
