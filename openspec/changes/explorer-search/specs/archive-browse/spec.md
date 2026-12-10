# Spec Delta

## MODIFIED Requirements

### Requirement: Search by file name
The system SHALL provide a search action, bound to `/` by default and configurable like other actions, that, when the preview is focused on an archive tree, filters the tree as the user types using a case-insensitive substring match on entry names, showing each match with its parent folders expanded. With the explorer focused the same action searches the explorer instead and SHALL NOT open the archive under the cursor.

#### Scenario: Filter while typing
- **WHEN** the user presses `/` and types `read`
- **THEN** only entries whose name contains `read` in any case are shown, with their ancestors

#### Scenario: Jump to a match
- **WHEN** the user presses Enter in the search input
- **THEN** the input closes, the filter stays active, and the cursor is on the first match

#### Scenario: Clear the search
- **WHEN** the user presses Esc while a filter is active
- **THEN** the filter is cleared and the full tree returns

#### Scenario: No matches
- **WHEN** nothing matches the typed text
- **THEN** the pane shows a "no matches" message and no error

#### Scenario: Explorer focused on an archive
- **WHEN** the explorer is focused with the cursor on an archive and the user presses `/`
- **THEN** the explorer search opens and the archive is not entered; pressing `p` and then `/` searches the archive
