# archive-detection Specification

## Purpose
Defines how zmux identifies an archive's format from its content and name, including layered compression, so the correct tool is chosen.

## Requirements

### Requirement: Detect by content first
The system SHALL identify an archive's format from its leading bytes and SHALL use the file extension only when the content is inconclusive.

#### Scenario: Misnamed file
- **WHEN** a file named `data.bin` starts with a zip signature
- **THEN** it is detected as zip

#### Scenario: Extension fallback
- **WHEN** content is inconclusive and the name ends in `.tar`
- **THEN** it is detected as tar

### Requirement: Supported formats
The system SHALL recognize zip, tar, tar compressed with gzip, bzip2, xz or zstd, standalone gzip/bzip2/xz/zstd files, 7z, and rar.

#### Scenario: Tarball
- **WHEN** a gzip stream contains a tar archive
- **THEN** the format is reported as tar.gz, not plain gzip

### Requirement: Unrecognized files
The system SHALL treat files it cannot identify as non-archives and SHALL NOT offer extraction for them.

#### Scenario: Plain text file
- **WHEN** the cursor is on a text file
- **THEN** no format is reported and the extract action is refused with a status message

### Requirement: Detection is read-only and bounded
The system SHALL read only a small bounded prefix of the file for detection and SHALL NOT modify it.

#### Scenario: Large file
- **WHEN** detecting a multi-gigabyte file
- **THEN** only a bounded prefix is read
