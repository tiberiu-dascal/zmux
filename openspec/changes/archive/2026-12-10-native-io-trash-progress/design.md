## Decisions

- Zip (unencrypted) and tar variants use Go's `archive/zip` and `archive/tar`; compressed tar pipes through the external decompressor. Encrypted zip, 7z and rar still use external tools.
- Trash follows the freedesktop spec by renaming into `$XDG_DATA_HOME/Trash` with a `.trashinfo`; on EXDEV it falls back to `gio trash` or `trash-put`.
- Progress samples the size of the archive tool's private work folder every 500 ms; the total is known only for store-only archives.
