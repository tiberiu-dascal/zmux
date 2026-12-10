# archive-extract Specification

## Purpose
Defines extracting an archive with the appropriate tool into a uniquely named folder, safely.

## Requirements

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

### Requirement: Extract a selected entry
The system SHALL extract only the selected file or folder from the archive tree, a folder together with everything below it, into a new folder next to the archive named by the same unique-name rules as a full extraction. Entry names SHALL be taken literally, so names containing wildcard characters or a leading dash extract exactly that entry. The same path-safety checks and failure cleanup as full extraction SHALL apply.

#### Scenario: Extract one file
- **WHEN** the user selects `docs/a.txt` in the archive tree and triggers extraction
- **THEN** a new folder next to the archive contains `docs/a.txt` and nothing else from the archive

#### Scenario: Extract a folder
- **WHEN** the user selects the folder `docs` and triggers extraction
- **THEN** the new folder contains `docs` with all its contents

#### Scenario: Awkward names
- **WHEN** the selected entry is named `[x]*.txt`
- **THEN** only that entry is extracted, not others matching it as a pattern

#### Scenario: Failure
- **WHEN** the extraction fails or is cancelled
- **THEN** the new folder is removed

### Requirement: In-process zip and tar extraction
The system SHALL extract unencrypted zip and all tar variants without an external extractor (compressed tar uses the external decompressor as a stream), checking each entry before writing it and stopping at the first unsafe entry.

#### Scenario: Unsafe entry mid-archive
- **WHEN** a tar contains a link escaping the target folder after valid entries
- **THEN** extraction stops, the new folder is removed and the reason is reported
