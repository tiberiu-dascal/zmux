# Spec Delta

## ADDED Requirements

### Requirement: Append action
The system SHALL provide an `append` action, bound to `A` by default, shown in the help overlay and, when space allows, in the status-bar hints of the explorer.

#### Scenario: Default binding
- **WHEN** no keymap override exists
- **THEN** `A` opens the append prompt and `a` still opens the create prompt

#### Scenario: Remapped
- **WHEN** the config sets `append = "p"`
- **THEN** `p` opens the append prompt and help lists `p` for append
