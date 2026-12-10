## MODIFIED Requirements

### Requirement: Explorer navigation
The system SHALL let the user move the cursor, enter the selected directory, go to the parent directory, and jump to the first or last entry, listing directories before files.

#### Scenario: Enter a directory
- **WHEN** the cursor is on a directory and the user triggers the enter action
- **THEN** the explorer shows that directory's contents with the cursor on the first entry

#### Scenario: Go to parent
- **WHEN** the user triggers the parent action
- **THEN** the explorer shows the parent directory with the cursor on the directory just left

#### Scenario: Unreadable directory
- **WHEN** the user enters a directory they cannot read
- **THEN** the explorer stays in place and an error dialog shows the error
