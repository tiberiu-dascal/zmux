## ADDED Requirements

### Requirement: Themed progress colours
The system SHALL draw the create progress display with the selected theme's colours: the filled part of the bar and the percentage in the accent colour, the empty part and secondary figures (speed, ETA, elapsed, remaining) muted, the added count in the foreground colour, the current entry in the folder colour when it is a folder and the archive colour otherwise, and "done" in the marked colour. Information SHALL NOT depend on colour alone.

#### Scenario: Theme change
- **WHEN** the user switches theme and creates an archive
- **THEN** the progress display uses the new theme's colours

#### Scenario: No colour support
- **WHEN** the terminal has no colour
- **THEN** every figure and label is still readable as plain text
