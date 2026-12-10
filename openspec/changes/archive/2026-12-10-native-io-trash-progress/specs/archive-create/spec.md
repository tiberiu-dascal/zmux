## ADDED Requirements

### Requirement: Store-only option
The system SHALL offer a Compress toggle for zip and 7z that writes entries without compression when off, and SHALL ignore it for other formats.

#### Scenario: Store zip
- **WHEN** the user turns Compress off and creates a zip
- **THEN** the archive is written without compression

### Requirement: Creation progress
The system SHALL show progress while an archive is written: for store-only archives a bar with percentage, bytes written, speed and ETA (after scanning source sizes); for compressed archives bytes written, speed and elapsed time, with no percentage.

#### Scenario: Compressed archive
- **WHEN** a tar.gz is being created
- **THEN** the dialog shows bytes written, speed and elapsed time only
