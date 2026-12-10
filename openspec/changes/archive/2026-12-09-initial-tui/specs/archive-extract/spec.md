# Spec Delta

## Purpose

Defines extracting an archive with the appropriate tool into a uniquely named folder, safely.

## ADDED Requirements

### Requirement: Extract into a named folder
The system SHALL extract an archive into a new folder in the archive's directory, named after the archive with all archive extensions removed.

#### Scenario: Compound extension
- **WHEN** `a.tar.zst` is extracted and `a` does not exist
- **THEN** its contents are placed in `a/`

### Requirement: Unique folder names
The system SHALL, when the target folder exists, use `<name>_<N>` where N is one greater than the highest existing numeric suffix for that name, or 1 if none exists.

#### Scenario: First collision
- **WHEN** `a` exists and no `a_N` exists
- **THEN** extraction uses `a_1`

#### Scenario: Gaps
- **WHEN** `a`, `a_1`, and `a_3` exist
- **THEN** extraction uses `a_4`

### Requirement: Format-appropriate tool
The system SHALL extract using the first available tool for the detected format and refuse with a hint when none is available.

#### Scenario: Missing tool
- **WHEN** a rar archive is extracted and no rar-capable tool exists
- **THEN** nothing is extracted and the message names the needed tool

### Requirement: Contain extraction
The system SHALL ensure no extracted file lands outside the target folder and SHALL reject archives with absolute or parent-escaping entry paths, reporting why.

#### Scenario: Zip-slip entry
- **WHEN** an archive contains an entry `../../etc/x`
- **THEN** extraction is refused, nothing is written outside the target folder, and the status bar explains

### Requirement: Failure cleanup
The system SHALL remove the newly created folder if extraction fails.

#### Scenario: Corrupt archive
- **WHEN** the extraction tool fails
- **THEN** the created folder is removed and the error is shown
