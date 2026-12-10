# Spec Delta

## Purpose
Defines adding files and folders to the root of an existing archive from the explorer, with safe replacement and progress feedback.

## ADDED Requirements

### Requirement: Append prompt
The system SHALL, on the append action in the explorer, open a modal prompt with a target-archive field, and SHALL default that field to the archive under the cursor when it is a supported target. The prompt SHALL list the entries to be added, taken from the marked entries or the entry under the cursor if none are marked.

#### Scenario: Cursor on an archive with files marked
- **WHEN** two files are marked, the cursor is on `backup.zip`, and the user triggers append
- **THEN** the prompt shows `backup.zip` as the target and lists the two files

#### Scenario: Nothing to add
- **WHEN** the cursor is on a parent entry and nothing is marked
- **THEN** no prompt opens and a message explains there is nothing to add

### Requirement: Supported target formats
The system SHALL accept zip, 7z, tar, tar.gz, tar.bz2, tar.xz and tar.zst archives as targets, and SHALL refuse rar, single-file compressed files and non-archives with a message naming the reason. The target SHALL NOT be one of the entries being added.

#### Scenario: Unsupported target
- **WHEN** the target is `data.rar`
- **THEN** the prompt reports that rar archives cannot be modified and does not start

#### Scenario: Target is a source
- **WHEN** `backup.zip` is marked and given as the target
- **THEN** the prompt reports that an archive cannot be added to itself

### Requirement: Added at the archive root
The system SHALL store each added entry at the archive's root under its base name, keeping folder contents beneath it.

#### Scenario: Add a folder
- **WHEN** `logs/` is appended to `backup.zip`
- **THEN** `backup.zip` contains `logs/` and its contents at the top level

### Requirement: Replace confirmation
The system SHALL compare the names being added against the target's root entries and, if any exist, ask the user to replace them or cancel before changing the archive. For tar archives, replacing SHALL append a newer entry that wins on extraction.

#### Scenario: Name already present
- **WHEN** `notes.txt` is appended to an archive that already has `notes.txt`
- **THEN** a confirmation names `notes.txt` and nothing changes until the user confirms

#### Scenario: Cancel
- **WHEN** the user declines the replacement
- **THEN** the archive is unchanged and no temporary files remain

### Requirement: Atomic update
The system SHALL modify a temporary copy of the archive and replace the original only after the tool succeeds, so a failure or cancellation leaves the original archive unchanged and removes the temporary files.

#### Scenario: Tool fails
- **WHEN** the tool exits non-zero part way through
- **THEN** an error dialog is shown and the original archive is byte-for-byte unchanged

### Requirement: Compressed tar rewrite
The system SHALL append to compressed tar archives by decompressing to a temporary tar, appending, and recompressing with the same compression, and SHALL warn that this rewrites the whole archive.

#### Scenario: Append to tar.gz
- **WHEN** a file is appended to `logs.tar.gz`
- **THEN** the result is a valid `.tar.gz` that contains the old entries and the new file

### Requirement: Password-protected archives
The system SHALL ask for the password when the target zip or 7z archive is encrypted, apply it to the added entries, and report a wrong password without modifying the archive.

#### Scenario: Encrypted zip
- **WHEN** a file is appended to an encrypted zip and the correct password is entered
- **THEN** the file is added and the archive stays encrypted

### Requirement: Progress and cancellation
The system SHALL show the archive operation progress (entries added, remaining and current entry) while appending and SHALL allow the operation to be cancelled.

#### Scenario: Cancel during append
- **WHEN** the user cancels a running append
- **THEN** the operation stops and the original archive is unchanged

### Requirement: Result and refresh
The system SHALL report success or the tool's error in a dialog, clear the marked entries after success (keeping them on failure or cancel), and refresh the explorer and any open preview of the target archive.

#### Scenario: Appended
- **WHEN** an append succeeds while the target is previewed
- **THEN** the preview lists the new entries and no entries remain marked
