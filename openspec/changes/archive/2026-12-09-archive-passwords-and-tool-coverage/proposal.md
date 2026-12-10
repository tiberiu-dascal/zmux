# Proposal

## Why

Password-protected archives currently fail with a vague tool error, and users cannot create protected archives at all. Separately, the zstd, bsdtar and unrar code paths have only been checked against hand-written output, so we do not know they work with the real tools or that no tool can ever block waiting for input.

## What Changes

- Detect "password required" and "wrong password" failures when listing and extracting, and show a masked password prompt (3 attempts, `esc` cancels) instead of a raw tool error.
- Add optional Password and Confirm fields to the create dialog for zip and 7z; other formats do not offer them. 7z uses header encryption by default (filenames hidden); zip uses AES-256.
- Prefer `7z` with the password on stdin; fall back to `unzip -P`, `zip -P` and `unrar -p<pw>` with a visible warning that the password is briefly visible to other local users.
- Keep passwords in memory only for the running operation: never in config, backups, logs, status messages or error text.
- Guarantee that no spawned tool can block on input: stdin is always closed or explicitly fed.
- Add skippable integration tests that run the real zstd, bsdtar, unrar and 7z/zip tools against generated fixtures (including encrypted ones).

## Capabilities

### New Capabilities
- `archive-passwords`: prompting for, supplying and creating with passwords for list, extract and create, including how passwords reach external tools.
- `tool-verification`: guarantees that external tools never block on input and are verified against real tool output where installed.

### Modified Capabilities

(none: the main specs are empty until `initial-tui` is archived, so the existing create, extract and preview requirements are not modified here)

## Impact

- Code: `internal/archive` (list, extract, create, run, format backends), `internal/ui` (password prompt, create dialog fields, preview of protected archives), `README.md`.
- Tests: new integration tests that skip when a tool is missing; fixtures are generated at test time.
- Dependencies: none added to the module; `7z` becomes preferred where present, nothing becomes required.
