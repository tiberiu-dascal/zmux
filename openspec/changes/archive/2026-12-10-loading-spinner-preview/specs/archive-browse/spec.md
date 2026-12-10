## MODIFIED Requirements

### Requirement: Whole-archive loading
The system SHALL load the complete listing, up to the same bound used when validating an archive for extraction, in the background with an animated loading indicator beside the loading text, and SHALL show a truncation notice when the bound is exceeded. The animation SHALL stop when loading ends, fails or is cancelled.

#### Scenario: Large archive
- **WHEN** the user focuses the preview of an archive with more entries than the preview cap
- **THEN** the interface stays responsive and the tree can reach entries beyond the preview cap

#### Scenario: Loading feedback
- **WHEN** the full listing of a large archive is loading
- **THEN** "Loading full listing…" is shown with a spinner that keeps moving until the tree appears
