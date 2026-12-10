## MODIFIED Requirements

### Requirement: Progress spinner
The system SHALL show an indeterminate spinner in a blocking dialog while a create, extract or delete operation runs; the explorer and preview SHALL NOT be operable until it ends.

#### Scenario: Operation running
- **WHEN** an extract is in progress
- **THEN** the dialog spinner animates and the explorer cursor cannot be moved
