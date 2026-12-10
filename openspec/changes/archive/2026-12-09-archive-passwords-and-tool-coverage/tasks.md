## 1. Process execution safety

- [x] 1.1 Extend `newCmd`/`runGroup` with an optional stdin reader; default stays closed stdin, and confirm every call site relies on it
- [x] 1.2 Add `ErrPasswordRequired` and `ErrBadPassword` and an `isPasswordError(tool, stderr)` classifier for 7z, unzip, unrar and bsdtar
- [x] 1.3 Redact the password from stored tool error output

## 2. Password support in the archive package

- [x] 2.1 Add password options to `List`, `Extract` and `CreateOpts`, and make `Resolve` prefer `7z` when a password is present and report when the chosen backend is an argv fallback
- [x] 2.2 Feed the password on stdin for 7z (twice when creating) and use `-P`/`-p` for the fallbacks
- [x] 2.3 Create: 7z with `-mhe=on`, zip via 7z with `-mem=AES256`, `zip -P` fallback; hide the fields for other formats via a `SupportsPassword(Format)` helper
- [x] 2.4 Confirm a failed or cancelled extract with a wrong password leaves no folder behind

## 3. UI

- [x] 3.1 Add a masked password prompt (3 attempts, remaining count, `esc` cancels) used by extract
- [x] 3.2 Preview shows a protected-archive hint and lists after a password is entered, for that preview only
- [x] 3.3 Add Password and Confirm fields to the create dialog for zip and 7z, with the mismatch error and the ZipCrypto/old-extractor note
- [x] 3.4 Show the fallback warning before an operation that would put the password on a command line
- [x] 3.5 Make sure no password reaches config, backups, status messages or logs

## 4. Real-tool verification

- [x] 4.1 Install zstd, bsdtar and unrar locally (`apt install zstd libarchive-tools unrar`) and note which unrar variant was installed
- [x] 4.2 Add skippable integration tests for tar.zst and .zst list/extract/create
- [x] 4.3 Add skippable integration tests that force bsdtar for list and extract of tar, zip and 7z
- [x] 4.4 Add skippable integration tests for rar list and extract (checked-in fixture if no creator is available)
- [x] 4.5 Add encrypted 7z and zip tests for right, wrong and no password, and for password-protected creation
- [x] 4.6 Fix any parsing or flag problems the real tools expose

## 5. Docs and verification

- [x] 5.1 README: password prompts, creating protected archives, the fallback warning, and which formats support passwords
- [x] 5.2 Make the two remaining UI tests that need `tar`/`zip` skip when the tool is missing
- [x] 5.3 Run `gofmt`, `go vet ./...` and `go test ./...`
- [x] 5.4 Manually run extract with a password, wrong password, cancel, and create protected 7z and zip in a herdr pane
