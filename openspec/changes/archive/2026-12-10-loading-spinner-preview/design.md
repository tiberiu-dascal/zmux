## Context

`Model.spin` (a `bubbles/spinner`) is started by operations and its ticks are ignored when `m.op == nil` (model.go), so it cannot animate listings. Pending states are `preview.kind == pvLoading` ("Loading…", view.go) and `browse.loading` ("Loading full listing…", browse.go). See proposal.md.

## Goals / Non-Goals

**Goals:** animated indicator for both pending listings; no idle redraws once finished.
**Non-Goals:** progress percentages for listing; changing the operation dialog; the "Detecting…" line in the info block.

## Decisions

- **Separate spinner.** Add `lspin` (spinner.Dot, accent colour) to the model so listing animation cannot interfere with the operation spinner's tick chain. Both use the same style as `spin`.
- **Tick only while needed.** Start `lspin.Tick` when a preview or browse goes pending (where `pvLoading` is set after the debounce starts the work, and where `browse.loading` is set). In the `spinner.TickMsg` handler, route by `msg.ID` to the right spinner; the `lspin` branch re-arms only if `pv.kind == pvLoading` or `br.loading`, otherwise it drops the tick, ending the chain. A second start while a chain is live is harmless because the spinner ignores ticks with a stale tag, so chains never multiply.
- **Render.** Prefix the two loading lines with `lspin.View()` followed by a space; both keep their text so the state is readable without animation.
- **Debounce interplay.** The spinner starts when the listing actually starts (not when the cursor merely passes over an archive), so fast scrolling does not animate.

## Risks / Trade-offs

- Extra redraws while loading (about 10 per second) → limited to pending listings, and the existing view diffing keeps this cheap.
- Wide Unicode spinner frames → the Dot spinner is already used in the dialog and measures consistently under `cellWidth`.
