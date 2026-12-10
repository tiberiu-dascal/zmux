# archive-preview Specification

## Purpose
Defines the read-only preview of archive contents shown in the preview pane while the cursor rests on an archive.

## Requirements

### Requirement: Preview archive contents
The system SHALL list the entries of the archive under the cursor in the preview pane, showing each entry's path, with a directory indicator and size where available.

#### Scenario: Cursor lands on an archive
- **WHEN** the cursor moves onto a recognized archive with an available tool
- **THEN** the preview pane shows its entry listing

### Requirement: Asynchronous and non-blocking
The system SHALL produce previews without blocking input, show an animated loading indicator beside the loading text while a preview is pending, and discard or cancel a pending preview when the cursor moves away. The animation SHALL stop when the preview is shown, fails, or is discarded.

#### Scenario: Rapid scrolling
- **WHEN** the user moves the cursor quickly over several archives
- **THEN** the UI stays responsive and only the final item's preview is displayed

#### Scenario: Slow listing
- **WHEN** an archive takes seconds to list
- **THEN** the preview pane shows "Loading…" with a spinner that keeps moving until the listing appears

#### Scenario: Preview finished
- **WHEN** the listing arrives
- **THEN** the spinner is gone and no further animation redraws occur

### Requirement: Bounded output
The system SHALL cap the number of entries listed and indicate when the listing was truncated.

#### Scenario: Huge archive
- **WHEN** an archive contains more entries than the cap
- **THEN** the preview shows the first entries and a truncation notice with the cap

### Requirement: Failure reporting
The system SHALL show a clear message in the preview pane when listing fails, the tool is missing, or the archive is corrupt, and SHALL remain usable.

#### Scenario: Corrupt archive
- **WHEN** the listing tool exits with an error
- **THEN** the preview pane shows an error message and navigation continues to work

### Requirement: Other item previews
The system SHALL preview a directory as its children and a text file as its first lines, and show a "no preview" notice for other files.

#### Scenario: Directory selected
- **WHEN** the cursor is on a directory
- **THEN** the preview lists the directory's children

### Requirement: Large archives listed on request
The system SHALL NOT list an archive of 200 MB or more when the cursor lands on it, SHALL say so in the preview, and SHALL list it when the user presses `p` or `/`.

#### Scenario: Large archive
- **WHEN** the cursor lands on a 1 GB tar.gz
- **THEN** the preview shows a note instead of reading it, and `p` loads the listing
