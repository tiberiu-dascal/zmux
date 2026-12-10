# archive-create Specification

## Purpose
Defines creating an archive from selected files and folders through a prompt with a format drop-down.

## Requirements

### Requirement: Create prompt
The system SHALL open a modal prompt with a name field, a format drop-down, and a destination field, with the destination defaulting to the current directory and the name defaulting to the source's base name (or a generic name for several sources).

#### Scenario: Open prompt on a folder
- **WHEN** the user triggers create with the cursor on `projects/`
- **THEN** the prompt appears with name `projects`, a default format, and destination `./`

### Requirement: Format drop-down
The system SHALL offer zip, tar, tar.gz, tar.bz2, tar.xz, tar.zst and 7z in a drop-down, enable only formats whose tools are available, and show disabled formats greyed out with the reason.

#### Scenario: Missing tool
- **WHEN** no 7z tool is installed
- **THEN** 7z appears disabled with the missing-tool reason and cannot be selected

### Requirement: Extension follows format
The system SHALL update the name's archive extension when the selected format changes.

#### Scenario: Change format
- **WHEN** the name is `projects.tar.gz` and the user selects zip
- **THEN** the name becomes `projects.zip`

### Requirement: Create from selection
The system SHALL create the archive from all marked entries, or the entry under the cursor if none are marked, storing paths relative to their common parent.

#### Scenario: Several sources
- **WHEN** two marked entries are archived
- **THEN** the archive contains both at its top level

### Requirement: No silent overwrite
The system SHALL NOT overwrite an existing destination file without explicit confirmation.

#### Scenario: Target exists
- **WHEN** the chosen archive path already exists
- **THEN** the prompt asks for confirmation or a new name before proceeding

### Requirement: Result feedback
The system SHALL report success or the tool's error in a dialog that the user acknowledges, and refresh the explorer so the new archive appears.

#### Scenario: Tool fails
- **WHEN** the creation tool exits non-zero
- **THEN** an error dialog shows the failure and no partial archive remains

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

### Requirement: Store-only option
The system SHALL offer a Compress toggle for zip and 7z that writes entries without compression when off, and SHALL ignore it for other formats.

#### Scenario: Store zip
- **WHEN** the user turns Compress off and creates a zip
- **THEN** the archive is written without compression

### Requirement: Creation progress
The system SHALL show progress while an archive is written, for every format: the number of entries added out of the total, the number remaining, the entry currently being added, the amount written, speed and elapsed time, and a bar with a percentage. An entry is what the creating tool reports: a file, link or folder, except that 7z reports files and links only. For store-only archives the bar and percentage SHALL follow bytes written; for compressed archives they SHALL follow entries added and be understood as approximate. Until the total is known the dialog SHALL show that it is scanning, and if the total cannot be counted it SHALL omit the total, remaining count and percentage rather than fail the operation.

#### Scenario: Compressed archive
- **WHEN** a tar.gz of 8,930 entries is being created and 1,204 have been added
- **THEN** the dialog shows `1,204 / 8,930` added, `7,726` remaining, the current entry's path, and a percentage of about 13%

#### Scenario: Store-only archive
- **WHEN** a store-only zip is being created
- **THEN** the bar and percentage follow bytes written, and the entry counts and current entry are shown as well

#### Scenario: Long path
- **WHEN** the current entry's path is wider than the dialog
- **THEN** it is truncated in the middle so the file name stays visible

#### Scenario: Count unavailable
- **WHEN** the source tree cannot be fully counted
- **THEN** the archive is still created and the dialog shows the entries added and the current entry without a total
