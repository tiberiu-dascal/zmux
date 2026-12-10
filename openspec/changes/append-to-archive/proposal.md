# Proposal

## Why

Today an archive can only be created from scratch. To add a file to an existing archive the user must leave zmux, extract, re-create, or run the tool by hand. Adding files to an archive that already exists is a common need (backups, collected logs) and fits the explorer's mark-and-act model.

## What Changes

- Add an **append** action (default key `A`): with files or folders marked (or under the cursor), open a prompt to choose the target archive and add the selection to the archive's root.
- Support zip, 7z and tar (plain, gz, bz2, xz, zst). Compressed tars are rewritten through a temporary file, so they are slow for large archives.
- Ask before replacing entries whose names already exist at the archive root; the user may replace or cancel.
- Work on a temporary copy and rename it over the original only on success, so a failure or cancel leaves the archive untouched.
- Reuse the existing progress dialog (entries added, remaining, current file) and cancel handling.
- Support password-protected zip and 7z targets.
- Add the `append` action to the keymap, help overlay and status-bar hints, and document it in the README.

Out of scope: adding into a folder inside the archive, removing or renaming entries inside an archive, appending to rar or single-file compressed files (`.gz`, `.xz`, ...), and appending from inside an archive tree.

## Capabilities

### New Capabilities
- `archive-append`: adding marked files and folders to the root of an existing archive, including target selection, conflict handling, safety and progress.

### Modified Capabilities
- `keymap-config`: new `append` action with default key `A`, shown in help and status-bar hints.

## Impact

- `internal/archive`: new `Append` function next to `Create`, with tar-compression round trip and conflict listing; shares `parseEntryLine`, `Scan` and `runGroupLines`.
- `internal/ui`: new append prompt and confirm flow, op wiring in `ops.go`, status/help hints in `view.go`.
- `internal/keymap`: new action and default.
- `README.md`: usage and key table.
- Temporary disk space equal to the archive size is needed during an append.
