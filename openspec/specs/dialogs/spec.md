# dialogs Specification

## Purpose
Defines the centred modal dialogs zmux uses for operation progress, results, errors and Yes/No confirmations, and how transient status messages behave.

## Requirements

### Requirement: Blocking progress dialog
The system SHALL show a centred dialog with an indeterminate spinner and a message naming the operation (for example "Creating archive") while a create, extract or delete runs, and SHALL ignore explorer and preview input until it ends, except the cancel and quit keys.

#### Scenario: Create in progress
- **WHEN** an archive is being created
- **THEN** the dialog shows the spinner and the other panes cannot be operated

#### Scenario: Cancel
- **WHEN** the user presses the cancel key during the operation
- **THEN** the operation is cancelled, the dialog closes and the status bar reports the cancellation

### Requirement: Result dialog
The system SHALL replace the progress dialog with a result dialog ("Archive created", "Extracted", "Deleted") and an OK button that stays until the user acknowledges it.

#### Scenario: Acknowledge
- **WHEN** the operation succeeds and the user presses `enter`, `esc` or `space`
- **THEN** the dialog closes and the explorer is usable again

### Requirement: Error dialog
The system SHALL show operation failures, unreadable folders and missing-tool errors in a dialog with an OK button that stays until acknowledged.

#### Scenario: Permission denied
- **WHEN** creating an archive fails for lack of permission
- **THEN** a dialog shows the tool's error until the user presses OK

### Requirement: Yes/No confirmation dialogs
The system SHALL ask for moving to trash, permanent deletion, archive overwrite and key reassignment with a dialog showing Yes and No buttons, focusing No by default, and SHALL accept `y`, `n`, `esc`, left/right (or `h`/`l`, `tab`) to move and `enter` to choose. The permanent-delete dialog SHALL state it cannot be undone and name a folder's contents.

#### Scenario: Default is safe
- **WHEN** the delete dialog opens and the user presses `enter`
- **THEN** nothing is deleted or trashed

#### Scenario: Confirm
- **WHEN** the user moves to Yes and presses `enter`
- **THEN** the action proceeds

### Requirement: Transient status messages
The system SHALL keep a status-bar message until the next key press, without flashing.

#### Scenario: Message cleared
- **WHEN** a status message is shown and the user presses a key
- **THEN** the message is removed
