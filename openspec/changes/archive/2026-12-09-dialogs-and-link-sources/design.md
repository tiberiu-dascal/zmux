## Context

Operations ran in the background with a status-bar spinner and results as timed, flashing messages. Plain `tar`/`zip` treat a symlink argument as a link, not its folder.

## Goals / Non-Goals

**Goals:** messages that must be acknowledged; a blocking progress state; confirmations with visible buttons; symlinked source folders archived with their contents.
**Non-Goals:** progress percentages; dereferencing links found inside folders; bsdtar creation as a standalone backend.

## Decisions

- **One dialog mode.** A single `modeNotice` carries title, body, error and busy flags. While busy only cancel and quit keys act; afterwards `enter`, `esc` or `space` close it. If another dialog is open when a result arrives, the message falls back to the status bar.
- **Cancelled operations** close the dialog and leave a plain status message instead of a dialog.
- **Status messages** are no longer timed; they clear on the next key press. Removing the flash also removes its timer messages.
- **Yes/No dialogs** share one renderer and key handling (`y`/`n`, `h`/`l`/arrows/`tab`, `enter`); No is the default so a stray `enter` is safe.
- **Symlinked folders.** tar: archive the resolved target and rename it to the link's name with `--transform`; with bsdtar use `-H`. zip refuses `link/`, so the linked folder's entries are passed on stdin with `-@`. 7z accepts `link/`. Nested links stay links (no `-h`).
- **Guards.** A destination inside a source, or inside a symlinked source's target, is rejected so the archive cannot contain itself. A target name that clashes with another source for tar is an error.

## Risks / Trade-offs

- Dialogs add a keypress after every operation, accepted for visibility.
- The bsdtar `-H` path (macOS `tar`) is not covered by tests on this machine.
