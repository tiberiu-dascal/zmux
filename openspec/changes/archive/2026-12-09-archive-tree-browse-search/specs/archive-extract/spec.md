## ADDED Requirements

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
