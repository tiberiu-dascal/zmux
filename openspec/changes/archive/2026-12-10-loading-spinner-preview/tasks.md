## 1. Spinner

- [x] 1.1 Add `lspin` (accent-coloured Dot spinner) to `Model` in `internal/ui/model.go`
- [x] 1.2 Route `spinner.TickMsg` by ID in `Update`; the listing branch re-arms only while a preview is `pvLoading` or `browse.loading`, and otherwise ends the chain
- [x] 1.3 Start `lspin.Tick` where a preview listing starts (`startPreview` in `internal/ui/preview.go`) and where the full listing starts (`internal/ui/browse.go`)

## 2. Rendering

- [x] 2.1 Prefix "Loading…" in `internal/ui/view.go` and "Loading full listing…" in `internal/ui/browse.go` with the spinner frame

## 3. Tests and verification

- [x] 3.1 Tests: a tick while loading re-arms and advances the frame; a tick after the preview finished (or the cursor moved) returns no command; the operation spinner still works; both loading lines show a spinner
- [x] 3.2 Run `make check`, then open a large archive and confirm the spinner moves and stops
