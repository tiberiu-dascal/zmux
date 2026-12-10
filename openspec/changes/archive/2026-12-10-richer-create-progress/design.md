## Context

Creation shells out to `zip`, `7z` or `tar`. Progress today samples the size of the private work folder every 500 ms (`opProgress`), and `SourceSize` pre-walks sources for store-only archives. See proposal.md.

## Goals / Non-Goals

**Goals:** entries added/total/remaining, current entry, percentage for all formats, theme colours.
**Non-Goals:** writing archives in Go; byte-accurate progress for compressed formats; changing extraction progress.

## Decisions

- **Parse tool output.** Add `CreateOpts.OnEntry func(path string)`. Create reads the tool's stdout and stderr line by line through a small line-splitting writer and calls it per entry. Flags: zip drops `-q` (lines `  adding: path (…)`); tar adds `-v` (GNU writes paths to stdout, bsdtar to stderr, so both streams are read); 7z adds `-bb1 -bso1` (lines `+ path`). Per-tool parsers are small pure functions with tests. Lines that do not match are ignored and still kept in the capped stderr buffer so error messages are unchanged.
- **Count what the tool reports.** One output line is one entry. zip and tar name folders as well as files and links; 7z `-bb1` names files only, so `Scan` returns files and folders separately and `Registry.ReportsFolders` says whether to include folders in the total. UI wording is "entries".
- **Pre-scan with the existing walk.** Generalise `SourceSize` into a scan returning bytes and entry count, following the same symlinked-folder rules as Create. It runs in the operation goroutine alongside creation for every format; the total appears when it finishes. Failure leaves the total unknown.
- **Percentage.** Store-only: bytes written / source bytes (as now). Compressed: entries added / total, capped at 100%.
- **Progress state.** `opProgress` gains `total entries`, `added`, `current` (mutex-guarded). The 500 ms tick still redraws, so the display needs no new messages.
- **Current entry display.** Middle-truncate with the existing `truncateCells` helpers, passed through `printable` so odd characters and controls are safe. A file name containing a newline may split into two lines; the parser ignores the fragment and the count is clamped to the total.
- **Colours.** Add progress styles in `newStyles` built from theme roles: bar fill = `accent`, bar empty and secondary figures = `muted`, added = `foreground`, folder entry = `directory`, other entry = `archive`, done = `marked`. `lines` returns styled strings; widths use `cellWidth`, which ignores escapes, so layout is unchanged. Text labels remain, so colour is never the only signal.

## Risks / Trade-offs

- Tool output formats vary by version → parsers are tolerant and covered by tests with sample output; unmatched output only loses the current-entry text, not the archive.
- Verbose output on a large tree is a lot of lines → read with a bounded buffer and discard after parsing; no accumulation.
- Compressed percentage is by entry count, so a few huge files make it uneven → documented as approximate; bytes written and speed are still shown.
- Pre-scan on very large trees delays the total → creation is not blocked and the dialog shows "Scanning…" for the total only.
