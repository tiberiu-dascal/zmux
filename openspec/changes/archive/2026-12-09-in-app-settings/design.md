# Design

## Context

zmux is a Go/Bubble Tea app. Today `main.go` loads `config.toml` once, builds an immutable `keymap.Map` and `theme.Theme`, and passes them (plus an `Opaque` flag) to `ui.New`; styles are built once from the theme. The config package only reads. See proposal.md for motivation.

## Goals / Non-Goals

**Goals:**
- Settings menu is a mode of the existing root model, reusing its key handling and styles.
- Theme, background and keymap are swappable on a live model.
- Saving never corrupts or silently loses user settings.

**Non-Goals:**
- Editing individual theme colors (stays in the file).
- Comment-preserving TOML editing.
- Multi-key sequences (still unsupported).

## Decisions

**A `modeSettings` in `ui.Model` with its own small state struct** (section, cursor, capture state, pending conflict, preview theme). Alternative: a separate Bubble Tea program/sub-model; rejected because it must change the parent's theme and keymap live and share the status bar.

**Live swap via `Model.applySettings(theme, opaque, keys)`** which rebuilds `styles` and replaces the keymap. Theme preview calls it with the highlighted theme and restores the saved one on cancel.

**Settings values live in a `config.Config`-like struct owned by the model** (theme name, opaque flag, `Keys` overrides map, theme overrides). Effective keymap is always `keymap.New(overrides)`, so the menu edits overrides, not the effective map, and writing back is trivial.

**Only diffs from defaults are stored in overrides.** Rebinding an action to its defaults removes its override. Reset deletes the override.

**Key capture uses `msg.String()` normalized by `keymap.Normalize`**; `esc` and `ctrl+c` cancel capture and are never assignable. Because the keymap lookup is bypassed during capture, a captured key cannot trigger its action.

**Conflicts:** `keymap.New` currently lets the user's override win and drops the key from the other action with a warning. The menu detects conflicts before applying (a `keymap.Conflicts`/owner lookup helper) and asks, so the result matches what the user confirmed.

**`settings` action protected:** menu refuses removing its last key; the loader also falls back to `,` if `settings` ends up unbound, so a hand-edited file cannot lock the menu out.

**Writer in `internal/config`: `Save(path, cfg)`** encoding with the existing TOML library (BurntSushi supports encoding) in a stable order: `theme`, `transparent_background`, `[keys]`, `[theme_overrides]`. Atomic write: temp file in the same directory, fsync, rename. Backup: copy existing file to `config.toml.bak` once per session before the first write. Alternative considered: a separate `settings.toml` layered over the hand-edited file; rejected by the user in favor of rewriting `config.toml`.

**Saved on each confirmed change** (theme enter, background toggle, key assignment/removal/reset), not on menu exit, so a crash loses nothing. Theme preview is not saved until `enter`.

**Unknown keys/sections are not preserved beyond what `Config` models.** The loader already warns on unknown settings; they would be dropped on save. The menu states that comments and unknown entries are lost, and the backup covers recovery.

## Risks / Trade-offs

- [User hand-edits lose comments on first save] → explicit notice in the menu, README, and `config.toml.bak`.
- [Unknown/future settings dropped on rewrite] → warn when the loaded file had unknown settings; backup retained.
- [Locking oneself out by unbinding the menu] → refuse removing the last `settings` key; loader fallback.
- [Config warnings stale after edits] → recompute warnings from the new overrides and show them in help.
- [Live theme preview flicker/perf] → styles are cheap to rebuild; no I/O during preview.

## Migration Plan

No data migration. Existing `config.toml` files load as before; the first save rewrites the file (with backup). Rollback: restore `config.toml.bak` or revert the release.
