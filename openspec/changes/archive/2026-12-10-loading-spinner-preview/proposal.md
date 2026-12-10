## Why

While a large archive is being listed, the preview pane shows only the static text "Loading…" (preview) or "Loading full listing…" (the `p` tree). Listing a big compressed archive reads all of it and can take many seconds, so a static line looks frozen. A moving indicator shows the program is alive.

## What Changes

- Show an animated spinner next to the loading text in the preview pane, for both the preview listing ("Loading…") and the full tree listing ("Loading full listing…").
- Animate it only while a listing is pending, and stop animating (no wasted redraws) as soon as the listing arrives, fails, or is cancelled by moving the cursor.
- Draw the spinner in the theme's accent colour.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `archive-preview`: the pending-preview indicator is animated.
- `archive-browse`: the pending full-listing indicator is animated.

## Impact

`internal/ui/model.go` (spinner tick handling), `internal/ui/view.go` and `internal/ui/browse.go` (rendering). No new dependencies; reuses the `bubbles/spinner` already used for operations. The operation dialog spinner is unchanged.
