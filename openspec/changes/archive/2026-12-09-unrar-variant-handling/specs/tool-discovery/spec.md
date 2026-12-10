## ADDED Requirements

### Requirement: Unsupported tool variants are not used
The system SHALL NOT use a variant of an external tool that cannot list or extract an archive correctly, and SHALL treat that tool as unavailable so the next candidate, or the missing-tool message, applies. In particular the `unrar-free` implementation of `unrar` SHALL be treated as unavailable for rar.

#### Scenario: unrar-free is the only unrar
- **WHEN** the `unrar` on PATH is `unrar-free` and `7z` is installed
- **THEN** rar listing and extraction use `7z`

#### Scenario: unrar-free with no alternative
- **WHEN** the `unrar` on PATH is `unrar-free` and neither `7z` nor `bsdtar` is installed
- **THEN** rar is reported as unavailable with the install hint for `unrar`
