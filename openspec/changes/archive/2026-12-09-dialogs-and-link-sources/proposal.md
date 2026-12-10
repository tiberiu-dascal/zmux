## Why

Status-bar messages flashed and vanished before users could read them (for example a permission error when creating an archive), and long operations left the explorer usable while they ran. Archiving a symlink to a folder (such as `~/REPOS`) silently produced an archive holding only the bare link, and the multi-selection stayed active after an archive was created.

## What Changes

- Add centred modal dialogs: a progress dialog with a spinner while create, extract or delete runs (blocking the explorer and preview), followed by a result dialog with an OK button.
- Show failures (including unreadable folders and missing tools) in an error dialog that stays until acknowledged.
- Turn the delete, overwrite and key-reassignment confirmations into Yes/No button dialogs, with No focused by default.
- Remove the status-bar flash; a status message now lasts until the next key press.
- Archive a symlink to a folder as its contents, under the link's name, for tar, zip and 7z.
- Clear the multi-selection after an archive is created successfully.

## Capabilities

### New Capabilities
- `dialogs`: modal progress, result, error and Yes/No dialogs.

### Modified Capabilities
- `operation-control`: progress is shown in a blocking dialog instead of the status bar.
- `archive-create`: results are shown in dialogs; symlinked source folders are followed; marks are cleared on success.
- `explorer-layout`: an unreadable directory is reported in an error dialog.

## Impact

- `internal/ui`: new `notice.go`, `modeNotice`, `confirmBox`, flash removal, key routing.
- `internal/archive/create.go`: symlink handling per backend, destination-inside-link-target guard.
- README updated.
