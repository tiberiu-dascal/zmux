## MODIFIED Requirements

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
