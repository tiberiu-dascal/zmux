# archive-passwords Specification

## Purpose
Defines how zmux asks for, passes and uses passwords for protected archives when listing, extracting and creating.

## Requirements

### Requirement: Detect protected archives
The system SHALL recognise when a list or extract operation failed because the archive needs a password or the supplied password was wrong, and SHALL report it distinctly from other tool errors.

#### Scenario: Protected archive in the explorer
- **WHEN** the cursor is on a password-protected archive whose contents cannot be listed without a password
- **THEN** the preview shows that the archive is protected and names the key to enter a password

#### Scenario: Other failure
- **WHEN** a tool fails for a reason unrelated to passwords
- **THEN** the original error message is shown and no password prompt appears

### Requirement: Password prompt
The system SHALL show a masked password prompt when a protected archive is extracted or previewed on request, allow up to 3 attempts, and cancel the operation on `esc`.

#### Scenario: Correct password
- **WHEN** the user enters the correct password
- **THEN** the operation completes as it would for an unprotected archive

#### Scenario: Wrong password
- **WHEN** the user enters a wrong password
- **THEN** the prompt reappears with an "incorrect password" message and a remaining-attempts count, and after the third failure the operation ends with an error and leaves no partial output

#### Scenario: Cancel
- **WHEN** the user presses `esc` in the prompt
- **THEN** nothing is extracted and no folder is left behind

### Requirement: Password-protected creation
The system SHALL offer optional Password and Confirm fields in the create dialog for zip and 7z, SHALL hide them for formats that cannot be protected, and SHALL refuse to submit when the two values differ. 7z archives SHALL encrypt file names as well as contents by default. Zip archives SHALL use AES-256 and the dialog SHALL note that very old extractors may not open them.

#### Scenario: Protected 7z
- **WHEN** the user creates a 7z archive with a password
- **THEN** listing the result without the password fails as protected, and listing it with the password shows the file names

#### Scenario: Unsupported format
- **WHEN** the selected format is tar, tar.gz, tar.bz2, tar.xz or tar.zst
- **THEN** the password fields are not shown

#### Scenario: Mismatch
- **WHEN** Password and Confirm differ
- **THEN** the dialog stays open with a mismatch message and nothing is created

### Requirement: Safe password transport
The system SHALL pass a password to `7z` on standard input, never on its command line. When `7z` is not available it SHALL fall back to `unzip -P`, `zip -P` or `unrar -p<password>` and SHALL warn the user, before the operation starts, that the password is briefly visible to other local users.

#### Scenario: 7z available
- **WHEN** `7z` is installed and a password is used
- **THEN** the password does not appear in the tool's arguments

#### Scenario: Fallback
- **WHEN** only `unzip` is available and the user supplies a password for a zip file
- **THEN** a warning about command-line visibility is shown and the operation proceeds

### Requirement: Passwords stay in memory
The system SHALL keep a password only for the duration of the operation it was entered for, and SHALL NOT write it to the configuration file, backups, logs, status messages or error output, redacting it from any tool error text.

#### Scenario: Error output
- **WHEN** a tool fails and its output contains the password
- **THEN** the message shown to the user has the password replaced

#### Scenario: Config
- **WHEN** settings are saved after a password was used
- **THEN** the saved file contains no password
