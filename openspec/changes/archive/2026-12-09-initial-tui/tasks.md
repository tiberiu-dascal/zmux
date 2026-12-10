# Tasks

## 1. Project scaffold

- [x] 1.1 Initialize the Go module, `cmd/zmux/main.go`, and the package layout from design.md; verify `go build ./...` succeeds
- [x] 1.2 Add bubbletea, bubbles, lipgloss, and a TOML library; verify `go mod tidy` and `CGO_ENABLED=0 go build` succeed

## 2. Tool discovery

- [x] 2.1 Implement PATH probing and the ordered per-format tool registry; verify unit tests with a fake PATH
- [x] 2.2 Implement `/etc/os-release` parsing and install hints; verify unit tests for Debian, Fedora, Arch, and unknown cases

## 3. Archive detection

- [x] 3.1 Implement magic-byte detection with extension fallback and tar-inside-compression handling; verify tests with generated fixtures for every supported format and a misnamed file
- [x] 3.2 Verify detection reads only a bounded prefix and rejects plain text, via unit test

## 4. Config, keymap, and themes

- [x] 4.1 Implement the action table, default vim bindings, and key parsing that rejects sequences; verify unit tests
- [x] 4.2 Implement TOML loading, override-replace semantics, conflict and error warnings; verify tests for valid, partial, unknown-action, and malformed configs
- [x] 4.3 Implement the four themes, semantic roles, overrides, and color-depth fallback; verify tests for unknown theme, bad color, and downgrade
- [x] 4.4 Document the config file format and key syntax in `README.md`; verify the sample config in the README loads without warnings in a test

## 5. Explorer and layout

- [x] 5.1 Implement the `Source` interface and local-FS source (sorted dirs first, errors surfaced); verify unit tests including an unreadable directory
- [x] 5.2 Implement the root model, three-pane layout with 80/20 right split, status bar, resize and too-small handling; verify with Bubble Tea model tests on sized windows
- [x] 5.3 Implement navigation, multi-mark, quit, and the info pane (including detected format and tool); verify model tests driving key messages
- [x] 5.4 Implement the help overlay generated from the effective keymap; verify it shows a remapped key in a test

## 6. Preview

- [x] 6.1 Implement list runners and output parsers for tar, unzip/zipinfo, 7z (`-slt`), and bsdtar/unrar where available, normalized to `Entry`; verify fixture-based parser tests
- [x] 6.2 Implement the debounced, cancellable, capped async preview pipeline with stale-result dropping; verify tests for rapid cursor moves, truncation, and tool failure
- [x] 6.3 Implement directory and text-file previews and the no-preview notice; verify model tests

## 7. Operations

- [x] 7.1 Implement the process-group runner with cancel (TERM then KILL) and the single-operation guard; verify tests that cancel a child that spawns children
- [x] 7.2 Implement extraction: unique-folder selection with max+1 rule, pre-list traversal validation, confined run, and cleanup on failure/cancel; verify tests for gaps, races, zip-slip archive, and corrupt archive
- [x] 7.3 Implement archive creation for zip, tar, tar.gz/bz2/xz/zst, and 7z via temp-name-then-rename; verify round-trip tests (create then list and extract) per format where the tool exists
- [x] 7.4 Implement the create prompt with name, format drop-down (disabled unavailable formats), destination, extension sync, and overwrite confirmation; verify model tests
- [x] 7.5 Wire spinner, cancel key, cleanup messaging, and quit-while-running; verify model tests and a manual run cancelling a large operation

## 8. Integration

- [x] 8.1 Run the full test suite and `go vet`; verify clean results
- [x] 8.2 Manually run `zmux` in a terminal and a Linux virtual console with a mix of archives; verify preview, create, extract, themes, and a remapped key work end to end
- [x] 8.3 Verify the binary builds statically with `CGO_ENABLED=0` and starts on a machine lacking optional tools
