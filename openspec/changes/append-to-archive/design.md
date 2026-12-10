# Design

## Context

`archive.Create` builds into a private temp dir and renames, using zip, 7z or tar. `Scan`, `parseEntryLine`, `OnEntry` and the themed progress dialog already report entries. The UI has a create prompt, a confirm dialog, password handling and an op runner (`beginOp`, cancel). Tar archives can be appended only when uncompressed; zip and 7z tools update in place.

## Goals / Non-Goals

**Goals:**
- Add marked files and folders to an archive root safely and with the existing progress UI.
- Cover every format zmux can create.

**Non-Goals:**
- Target folder inside the archive, removing or renaming entries, rar and bare compressed files, appending from inside an archive tree.

## Decisions

- **Work on a copy.** Copy the archive into a private `.zmux-` temp dir beside it, run the tool on the copy, then `os.Rename` over the original. Costs temporary disk space equal to the archive size but guarantees atomicity and clean cancel. Alternative (update in place) rejected: a cancel mid-write corrupts the archive.
- **`archive.Append(ctx, AppendOpts)`** next to `Create`, with `AppendOpts{Target, Sources, Password, OnOutput, OnEntry}`. Format comes from the target's name. Sources are stored by name relative to their common parent (the explorer's current directory), so they land at the root.
  - zip: `zip -r -y <copy> -- names` (updates and replaces same-named entries); `-P` for passwords; reuse the linked-folder handling from `Create`.
  - 7z: `7z a` on the copy with the same flags as `Create`; encrypted headers need `-p`.
  - tar: plain: `tar -rvf` (GNU and bsdtar). Compressed: decompress with the format's compressor to a temp `.tar`, `tar -rvf`, recompress to a temp file with the same compressor. Replacement for tar is "append a newer entry"; the later entry wins on extraction, so no `--delete` (bsdtar has none).
- **Conflict check.** `Registry.List` of the target's root (with the password when needed) is compared with source base names; the UI shows a confirm dialog listing up to a few names. For tar, duplicates are described as "added again; newer wins".
- **UI.** New `appendPrompt` modelled on `createPrompt`, but a single target-path field (reuse `expandPath`, default to the cursor archive) plus an optional password row for zip and 7z; the entries are shown read-only. Validation errors (unsupported, target is a source, missing) show inline. The flow is: prompt → password if needed → conflict confirm → `startAppend` op with the progress dialog.
- **Progress.** Reuse `Scan` and `opProgress`; the label says "Adding to <archive>". Compressed tar progress reports the append phase only; the rewrite phases show an indeterminate "Recompressing…" line.
- **After success.** Clear marks, reload the explorer, and invalidate any cached listing and preview for the target path.
- **Key.** `append` action, default `A`; added to `Actions`, defaults, help and status hints (low priority, dropped first on narrow terminals).

## Risks / Trade-offs

- Compressed tar append is slow and needs twice the archive size in temp space; the prompt warns about it.
- Tar "replace" leaves duplicate names in listings; documented.
- Encrypted 7z with header encryption lists only with the password; a wrong password surfaces as the existing wrong-password error.
- Appending needs a writable archive directory for the temp copy; a read-only directory yields a clear error.
- Tools differ on progress output for append; entry counts may be approximate (as for create).
