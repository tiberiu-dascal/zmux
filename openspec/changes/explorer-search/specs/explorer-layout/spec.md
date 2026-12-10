# Spec Delta

## ADDED Requirements

### Requirement: Explorer search
The system SHALL, when the explorer is focused, let the search action (`/` by default) open a search input that filters the current folder's entries as the user types, using a case-insensitive substring match on entry names, and SHALL show a header line with the query and the number of matches.

#### Scenario: Filter while typing
- **WHEN** the explorer is focused and the user presses `/` and types `read`
- **THEN** only entries whose name contains `read` in any case are listed, and the header shows the query and match count

#### Scenario: Keep the filter and jump to the first match
- **WHEN** the user presses Enter in the search input
- **THEN** the input closes, the filter stays active, and the cursor is on the first listed entry

#### Scenario: Clear the filter
- **WHEN** the user presses Esc while typing or while a filter is active
- **THEN** the filter is cleared, the full folder listing returns, and the cursor stays on the same entry if it was listed

#### Scenario: No matches
- **WHEN** nothing in the folder matches the typed text
- **THEN** the explorer shows a "No matches" message, no error, and no entry actions apply to the cursor

#### Scenario: Move while typing
- **WHEN** the search input is open and the user presses up or down
- **THEN** the cursor moves through the filtered entries without leaving the input

#### Scenario: Keys are typed, not run
- **WHEN** the search input is open and the user types `q` or `x`
- **THEN** the characters go into the query and no action runs

### Requirement: Filter lifetime
The system SHALL clear the explorer filter when the folder changes or is reloaded, and SHALL keep marked entries marked while the filter hides them.

#### Scenario: Enter a folder while filtered
- **WHEN** a filter is active and the user enters a folder
- **THEN** the new folder is listed unfiltered

#### Scenario: Marks survive filtering
- **WHEN** two entries are marked and a filter hides one of them
- **THEN** the status bar still counts both as marked and create, append and delete act on both
