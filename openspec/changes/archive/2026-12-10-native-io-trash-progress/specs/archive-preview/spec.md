## ADDED Requirements

### Requirement: Large archives listed on request
The system SHALL NOT list an archive of 200 MB or more when the cursor lands on it, SHALL say so in the preview, and SHALL list it when the user presses `p` or `/`.

#### Scenario: Large archive
- **WHEN** the cursor lands on a 1 GB tar.gz
- **THEN** the preview shows a note instead of reading it, and `p` loads the listing
