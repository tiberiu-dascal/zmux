# archive-browse Specification

## Purpose
Defines browsing the full folder structure of an archive and searching it by file name from the preview pane.

## Requirements

### Requirement: Tree browsing
The system SHALL let the user focus the preview of an archive and navigate its contents as a tree of any depth, expanding and collapsing folders with the same keys used for entering and leaving folders in the explorer, while the explorer continues to show the disk.

#### Scenario: Open a nested folder
- **WHEN** the preview is focused on an archive containing `a/b/c.txt` and the user expands `a` then `b`
- **THEN** `c.txt` is shown under `a/b`

#### Scenario: Missing folder entries
- **WHEN** an archive lists `a/b/c.txt` without separate entries for `a` or `a/b`
- **THEN** `a` and `a/b` still appear as folders in the tree

### Requirement: Whole-archive loading
The system SHALL load the complete listing, up to the same bound used when validating an archive for extraction, in the background with an animated loading indicator beside the loading text, and SHALL show a truncation notice when the bound is exceeded. The animation SHALL stop when loading ends, fails or is cancelled.

#### Scenario: Large archive
- **WHEN** the user focuses the preview of an archive with more entries than the preview cap
- **THEN** the interface stays responsive and the tree can reach entries beyond the preview cap

#### Scenario: Loading feedback
- **WHEN** the full listing of a large archive is loading
- **THEN** "Loading full listing…" is shown with a spinner that keeps moving until the tree appears

### Requirement: Search by file name
The system SHALL provide a search action, bound to `/` by default and configurable like other actions, that filters the archive tree as the user types using a case-insensitive substring match on entry names, showing each match with its parent folders expanded.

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

### Requirement: Password-protected archives
The system SHALL reuse a password already accepted for the preview when browsing, searching, and extracting entries of the same archive, and SHALL show the existing password prompt when one is needed.

#### Scenario: Browse a protected 7z
- **WHEN** the user has unlocked the preview of a protected archive and focuses it
- **THEN** the tree and search work without asking again
