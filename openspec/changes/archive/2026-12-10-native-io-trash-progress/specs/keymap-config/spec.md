## ADDED Requirements

### Requirement: Permanent delete action
The system SHALL provide a `delete_permanent` action, bound to `D` by default, separate from `delete` (`d`, trash).

#### Scenario: Default bindings
- **WHEN** no keymap override exists
- **THEN** `d` moves to trash and `D` deletes permanently after confirmation
