## 1. Archive package

- [x] 1.1 Add `ExtractEntries` (with password variant) that extracts a literal entry path or folder subtree per backend (tar, bsdtar, unzip, 7z, unrar), into a unique folder, with unsafe-path validation and failure cleanup
- [x] 1.2 Add a full-listing call for browsing using the extraction validation bound, reporting truncation
- [x] 1.3 Tests with real tools: single file, folder subtree, names with `*`, `[`, spaces and leading `-`, wrong password, for each available backend (skip when a tool is missing)

## 2. Tree model

- [x] 2.1 Build a tree from a flat listing, synthesising missing parent folders; sort folders first
- [x] 2.2 Implement expand/collapse, cursor movement and scrolling over the visible rows
- [x] 2.3 Implement the name filter (case-insensitive substring) with ancestors expanded, and a no-match state
- [x] 2.4 Unit tests for tree building, filtering and navigation

## 3. UI integration

- [x] 3.1 Focusing the preview of an archive loads the full listing asynchronously with a loading indicator, discarded when the cursor moves; reuse the stored preview password
- [x] 3.2 Add the `search` action (default `/`) to keymap defaults, help overlay and settings menu; route keys for tree navigation, search input, Enter and Esc
- [x] 3.3 Make `x` extract the selected entry while the tree is focused, reusing operation progress, cancel and the password prompt; update the status bar hints
- [x] 3.4 Render the tree, search input and match state with theme styles
- [x] 3.5 UI tests: browse nested folders, search and jump, clear, extract an entry, protected archive reuse

## 4. Docs and verification

- [x] 4.1 Document browsing, search and entry extraction in the README and key table
- [x] 4.2 Run gofmt, go vet and go test ./...
- [x] 4.3 Manual run in a herdr pane: browse a nested archive, search, extract a file, protected 7z
