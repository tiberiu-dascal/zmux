## Why

On Debian-family systems without the nonfree `unrar`, `unrar` resolves to `unrar-free`. Its listing mode differs: `unrar lb` exits 0 with a partial listing (it omitted `sub/b.txt` in testing), so zmux showed a wrong archive contents with no error. This was found while testing the previously untested tool variants.

## What Changes

- Detect when the `unrar` on PATH is `unrar-free` and treat it as unavailable for rar.
- Rar then falls back to `7z`, then `bsdtar`; if none exists, the user is told to install `unrar`.
- Add tests: the `unrar` rar integration case skips for unrar-free, and a test asserts unrar-free is not selected.

The fix is already implemented and tested; this change records it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tool-discovery`: adds a requirement about unsupported tool variants.

## Impact

- `internal/archive/format.go` (backend selection) and `internal/archive/integration_test.go`.
- No config, key binding, or UI changes.
