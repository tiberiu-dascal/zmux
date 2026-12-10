## 1. Entry counting and tool output

- [x] 1.1 Generalise `SourceSize` in `internal/archive/create.go` into a scan returning bytes and entry count, keeping the symlinked-folder rules; keep existing size tests passing
- [x] 1.2 Add a line-splitting writer in `internal/archive/run.go` that feeds each line to a callback without accumulating output
- [x] 1.3 Add `CreateOpts.OnEntry`; in `Create`, drop zip `-q`, add tar `-v` and 7z `-bb1 -bso1`, and route stdout and stderr lines through per-tool parsers to `OnEntry`
- [x] 1.4 Tests for the zip, tar (GNU and bsdtar) and 7z line parsers, including unmatched lines and names with spaces; an integration test that `OnEntry` sees every entry of a small tree for each available tool

## 2. Progress state

- [x] 2.1 Extend `opProgress` in `internal/ui/progress.go` with total entries, added and current entry (mutex-guarded), and wire `OnEntry` and the scan in `startCreate` in `internal/ui/ops.go` for all formats
- [x] 2.2 Compute percentage by entries for compressed archives and by bytes for store-only; clamp to 100% and omit total, remaining and percentage when the total is unknown

## 3. Display and theme

- [x] 3.1 Add progress styles to `newStyles` in `internal/ui/styles.go` from theme roles (accent, muted, foreground, directory, archive, marked)
- [x] 3.2 Render the dialog lines: bar and percentage, `added / total · remaining`, middle-truncated current entry passed through `printable`, then written, speed, ETA and elapsed; keep plain-text labels
- [x] 3.3 Update `progress_test.go` for the new lines, unknown-total and long-path cases; check the dialog stays within the screen width with wide characters

## 4. Verification and docs

- [x] 4.1 Run `make check`; manually create zip, tar.gz and 7z archives of a large tree and confirm counts, current entry and colours under at least two themes
- [x] 4.2 Update the README progress paragraph
