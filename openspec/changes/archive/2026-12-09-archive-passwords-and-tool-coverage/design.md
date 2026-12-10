## Context

Backends are chosen in `internal/archive/format.go` (`candidates`) and run through `newCmd`/`runGroup` in `run.go`. stdin is currently the default (`/dev/null`), so tools fail fast, but errors are opaque. Probing the installed tools showed:

- `7z` accepts the password on piped stdin; with no password and closed stdin it exits promptly ("Break signaled").
- `unzip` only takes `-P` and otherwise skips files with "unable to get password"; `zip -e` needs a tty, so only `zip -P` works non-interactively; `unrar` only takes `-p<pw>`.
- tar and bsdtar-based tar formats have no encryption.

## Goals / Non-Goals

**Goals:** clear protected-archive handling, optional password creation for zip/7z, no password leakage, real-tool test coverage.

**Non-Goals:** rar creation, key-file or public-key encryption, password managers, remembering passwords across operations, tar encryption.

## Decisions

1. **Password plumbing.** Add `Password string` to `CreateOpts` and a password argument to `List` and `Extract` (via an options struct). `newCmd` gains an optional stdin reader; the 7z kind feeds `password\n` (twice for creation, to answer the confirm prompt). Without a password stdin stays `/dev/null`.
2. **Transport order.** Candidate order is unchanged, but when a password is present zip and rar choose `7z` first. If the first available backend is a fallback (`unzip`, `zip`, `unrar`), the password goes on argv and the UI shows a one-time warning in the prompt/dialog before the operation starts. This is why `Resolve` returns whether the backend is a fallback for the operation.
3. **Detection.** Classify by stderr/exit code per tool in one place (`isPasswordError(tool, stderr)`): 7z "Wrong password" / "Can not open encrypted archive"; unzip "unable to get password" / "incorrect password"; unrar "Incorrect password" / "password is incorrect". Returns a sentinel `ErrPasswordRequired` or `ErrBadPassword` so the UI never parses text. Where a tool cannot distinguish missing from wrong, "password required" is returned when none was supplied and "bad password" when one was.
4. **Header encryption and AES.** 7z create uses `-mhe=on` with the password. Zip create via `7z` uses `-tzip -mem=AES256`; the `zip -P` fallback produces ZipCrypto, and the dialog says so in that case.
5. **Preview.** A protected archive's preview shows a "protected - press `enter`" style hint (using the `enter`-equivalent action, not a new key); entering a password lists it for the session of that preview only.
6. **Redaction.** `toolError` replaces every occurrence of the password in stderr with `***` before storing it.
7. **No leakage elsewhere.** The password lives in the prompt model and the operation closure only; it is cleared when the operation ends or is cancelled. Config save and backup code never see it.
8. **Failed extraction cleanup.** Existing behaviour (remove the target folder on error) already covers wrong-password failures; tests assert it.
9. **Tests.** A `testtools` helper skips by `exec.LookPath`. Fixtures are generated at test time with the real tools: tar.zst, rar (only if a rar creator exists, otherwise a small checked-in fixture is used), encrypted 7z/zip. bsdtar tests list and extract with `bsdtar` forced via a `Finder` that hides other tools.

## Risks / Trade-offs

- **argv exposure in fallbacks** → warned in the UI; documented in the README.
- **Tool message drift across versions/locales** → commands already run with `LC_ALL=C`; unknown failures fall through as ordinary errors.
- **unrar variants (rarlab vs unrar-free)** → verified by the integration tests; if the free variant lacks a needed flag, the 7z/bsdtar fallback handles rar.
- **Real-tool tests are environment dependent** → they skip, and CI is not assumed.
