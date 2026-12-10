# Tasks

## 1. Config writer

- [x] 1.1 Add `config.Save` that encodes theme, `transparent_background`, `[keys]` (customized actions only) and `[theme_overrides]` in stable order, written atomically via temp file + rename, creating the directory; verify with a unit test that a saved config reloads to equal values with no warnings
- [x] 1.2 Add one-time-per-session `config.toml.bak` backup and error return for unwritable directories; verify with tests for backup content and a read-only directory
- [x] 1.3 Detect unknown entries when loading so the UI can warn before they are dropped; verify with a test that a file with an unknown setting reports it

## 2. Keymap support

- [x] 2.1 Add the `settings` action (default `,`), per-action default lookup, and an owner/conflict lookup helper; verify unit tests for defaults and conflicts
- [x] 2.2 Guarantee `settings` is reachable (fallback to `,` when unbound in the file); verify with a test that an override with no valid keys keeps the menu reachable
- [x] 2.3 Update README key table and the action list for `settings`; verify the README sample-config test still passes

## 3. Live settings in the UI model

- [x] 3.1 Make theme, opaque flag and keymap swappable on `Model` (`applySettings`) and keep the in-memory overrides as the source of truth; verify a model test that switching theme rebuilds styles and a remap changes hints/help
- [x] 3.2 Add `modeSettings` with open/close on `settings`/`esc`, section list and navigation, and a hint line; verify model tests for open, close, state unchanged, and a running operation continuing

## 4. Theme and Appearance sections

- [x] 4.1 Theme list with active marker, live preview on cursor move, apply+save on `enter`, restore on `esc`; verify tests for preview, cancel (nothing saved) and confirm (saved)
- [x] 4.2 Transparent background toggle that applies and saves; verify a test of the toggle and persisted value

## 5. Key bindings section

- [x] 5.1 Key binding list showing keys, customized and unbound markers; verify a view test
- [x] 5.2 Rebind by capture (esc/ctrl+c cancel, invalid keys rejected, captured key does not trigger its action); verify tests for rebind and cancel
- [x] 5.3 Add key, remove key, reset to default, and refuse removing the last `settings` key; verify tests for each
- [x] 5.4 Conflict prompt naming the owning action with reassign/cancel, and the unbound-action warning after reassign; verify tests for both outcomes

## 6. Persistence wiring and docs

- [x] 6.1 Save after each confirmed change; on failure keep the change for the session and show a "not saved" error; verify a test with a read-only config dir
- [x] 6.2 Show the "rewrites config.toml, comments are not kept" notice and unknown-setting warning in the menu; verify a view test
- [x] 6.3 Document the menu, saving behavior and backup in README; verify README sample config test passes

## 7. Verification

- [x] 7.1 Run `go vet ./... && go test ./...`; verify all pass
- [x] 7.2 Manual run in a terminal: open `,`, switch theme, toggle background, rebind a key, restart zmux and confirm settings persisted; verify observed behavior and `config.toml` content
