# Spec Delta

## Purpose

Defines how zmux finds the external archive tools available on the machine and helps the user when one is missing, so it works on any Linux distribution.

## ADDED Requirements

### Requirement: Probe tools on PATH
The system SHALL determine which supported archive tools are available by searching `$PATH` at startup, and SHALL NOT require any particular tool to be installed in order to start.

#### Scenario: Tool present
- **WHEN** `tar` is on `$PATH`
- **THEN** tar-based formats are marked as supported

#### Scenario: No tools installed
- **WHEN** none of the supported tools are on `$PATH`
- **THEN** zmux still starts and reports each format as unavailable

### Requirement: Ordered tool preference
The system SHALL maintain an ordered list of candidate tools per format and SHALL use the first available one for each operation.

#### Scenario: Fallback tool
- **WHEN** `unrar` is absent but `7z` is present
- **THEN** rar extraction uses `7z`

### Requirement: Missing-tool hints
The system SHALL, when no tool is available for a format, state which tool is needed and, when the distribution can be identified from `/etc/os-release`, suggest the matching package-manager install command.

#### Scenario: Debian-family hint
- **WHEN** rar extraction is requested, no tool is available, and the distribution is Debian-based
- **THEN** the message names the needed tool and suggests an `apt` install command

#### Scenario: Unknown distribution
- **WHEN** the distribution cannot be identified
- **THEN** the message names the needed tool without a package command
