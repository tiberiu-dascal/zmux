# Tasks

## 1. Archive layer

- [x] 1.1 Add `AppendOpts` and `Registry.Append` in `internal/archive/append.go`: validate target format (zip, 7z, tar family), target not among sources, copy the archive to a `.zmux-` temp dir, rename over the original on success
- [x] 1.2 Implement zip and 7z append (reuse `Create` flag, linked-folder and password handling; share code rather than duplicate)
- [x] 1.3 Implement tar append: `tar -rvf` for plain tar; decompress, append, recompress for gz, bz2, xz and zst
- [x] 1.4 Add `RootConflicts` to list the target's root names and match source base names (password aware)
- [x] 1.5 Tests: append to zip, 7z, tar and tar.gz (skip when a tool is missing), replace semantics, encrypted zip, failure and cancel leave the original byte-identical, no temp files left

## 2. Keymap

- [x] 2.1 Add the `append` action, default `A`, in `internal/keymap/keymap.go`; list it in help and tests for defaults and overrides

## 3. UI

- [x] 3.1 Add `appendPrompt` (target path defaulting to the cursor archive, read-only entry list, optional password row) with inline validation
- [x] 3.2 Wire the flow: password if needed, conflict confirmation, `startAppend` op with progress dialog, cancel
- [x] 3.3 On success clear marks, reload the explorer and invalidate cached listing and preview of the target; on failure keep marks and show the error
- [x] 3.4 Show `append` in the status-bar hints (lowest priority) and the help overlay
- [x] 3.5 UI tests: prompt defaults, unsupported target, target-is-source, conflict confirm, success refresh

## 4. Docs

- [x] 4.1 Document the append action, supported formats, replace behaviour and the compressed-tar cost in the README key table and usage sections
- [x] 4.2 Run `make check` and `openspec validate append-to-archive`
