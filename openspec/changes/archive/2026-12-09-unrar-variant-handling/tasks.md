## 1. Detection

- [x] 1.1 Treat `unrar-free` as unavailable in rar backend selection, detecting it from the tool's banner and caching the result
- [x] 1.2 Add a test that unrar-free is not selected, and skip the `unrar` rar integration case when the tool is unrar-free

## 2. Verification

- [x] 2.1 Run the rar tests with unrar-free active (`update-alternatives`) and confirm 7z and bsdtar cases pass and the suite is green
