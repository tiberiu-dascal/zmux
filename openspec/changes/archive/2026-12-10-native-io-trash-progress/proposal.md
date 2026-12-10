## Why

Several features were implemented after the V1 specs were written (commits `6155216`, `43152f6`) without a change record. This change documents them so the specs match the code.

## What Changes

- Zip and tar archives are listed and extracted in-process, with per-entry containment checks.
- Zip and 7z can be created store-only (no compression).
- Archive creation reports progress (bar, speed, ETA for store-only; bytes, speed, elapsed otherwise).
- `d` moves to the freedesktop trash; `D` deletes permanently.
- Archives of 200 MB or more are listed only on request.

## Capabilities

### Modified Capabilities
- `archive-create`: store-only option, progress.
- `archive-extract`: in-process zip/tar extraction.
- `archive-preview`: large archives not listed automatically.
- `dialogs`: trash vs permanent delete confirmations, creation progress.
- `operation-control`: moved-to-trash operation, progress details.
- `keymap-config`: `delete_permanent` action.

## Impact

`internal/archive`, `internal/fs/trash.go`, `internal/ui`. Already implemented; this change is archived immediately.
