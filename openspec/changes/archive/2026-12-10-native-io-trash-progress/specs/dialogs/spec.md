## MODIFIED Requirements

### Requirement: Yes/No confirmation dialogs
The system SHALL ask for moving to trash, permanent deletion, archive overwrite and key reassignment with a dialog showing Yes and No buttons, focusing No by default, and SHALL accept `y`, `n`, `esc`, left/right (or `h`/`l`, `tab`) to move and `enter` to choose. The permanent-delete dialog SHALL state it cannot be undone and name a folder's contents.

#### Scenario: Default is safe
- **WHEN** the delete dialog opens and the user presses `enter`
- **THEN** nothing is deleted or trashed

#### Scenario: Confirm
- **WHEN** the user moves to Yes and presses `enter`
- **THEN** the action proceeds
