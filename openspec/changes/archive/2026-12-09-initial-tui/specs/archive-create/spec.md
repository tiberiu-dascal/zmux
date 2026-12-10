# Spec Delta

## Purpose

Defines creating an archive from selected files and folders through a prompt with a format drop-down.

## ADDED Requirements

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
The system SHALL report success or the tool's error in the status bar and refresh the explorer so the new archive appears.

#### Scenario: Tool fails
- **WHEN** the creation tool exits non-zero
- **THEN** the status bar shows the failure and no partial archive remains
