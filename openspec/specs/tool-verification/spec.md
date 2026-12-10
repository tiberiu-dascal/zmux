# tool-verification Specification

## Purpose
Defines guarantees about how zmux runs external archive tools and how those code paths are verified.

## Requirements

### Requirement: Tools never block on input
The system SHALL run every external tool so that it cannot wait for terminal input: standard input is closed unless the system is deliberately supplying a password.

#### Scenario: Unexpected prompt
- **WHEN** a tool would prompt for a password and none was supplied
- **THEN** it fails promptly and the user sees the protected-archive handling rather than a stalled operation

### Requirement: Verified against real tools
The project SHALL include integration tests that generate fixtures and run list, extract and create against the real zstd, bsdtar, unrar-capable and 7z/zip tools, skipping any test whose tool is not installed.

#### Scenario: Tool missing
- **WHEN** a tool is not installed on the machine running the tests
- **THEN** the corresponding tests are skipped, not failed

#### Scenario: Encrypted fixtures
- **WHEN** 7z and zip are installed
- **THEN** tests cover listing and extracting encrypted archives with the right, wrong and no password
