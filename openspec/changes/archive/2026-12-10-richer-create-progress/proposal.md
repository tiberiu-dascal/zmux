## Why

The create progress dialog shows only bytes written, speed and elapsed time, which says little about how far along an archive is or what it is doing. Users want to see how many entries are done, how many remain, and which one is being added, in colours that follow the selected theme.

## What Changes

- Count the entries to archive before (or while) the tool runs, so a total is known for every format, compressed or not.
- Read the archiving tool's own per-entry output (zip `adding:`, tar `-v`, 7z `-bb1`) to learn which entry is being added and how many are done.
- Show in the progress dialog: entries added / total, entries remaining, and the current entry (middle-truncated to fit), plus the existing bar, speed, ETA and elapsed time.
- Show a percentage for compressed archives, based on entries added (approximate); store-only archives keep the byte-based percentage.
- Colour the progress dialog with the active theme's roles instead of plain text.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `archive-create`: progress now reports entry counts, the current entry and a percentage for compressed archives.
- `operation-control`: the progress display uses theme colours.

## Impact

`internal/archive/create.go` (stream tool output, count callback, entry counting), `internal/archive/run.go` (line-reading writer), `internal/ui/progress.go` and `notice.go` (display), `internal/ui/styles.go` (progress styles). No new dependencies. Native creation is out of scope.
