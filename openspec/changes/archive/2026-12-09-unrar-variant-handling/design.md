## Context

zmux selects a backend per format from the tools on PATH. For rar the order is `unrar`, `7z`, `bsdtar`. `unrar-free` (Debian package `unrar-free`, 0.1.3) installs as `unrar` through update-alternatives when the nonfree package is absent. It lacks the `lb` listing command and the `-p<pw>` form, and reports success with incomplete output.

## Goals / Non-Goals

**Goals:** never show a wrong listing silently; keep working rar support through other tools.
**Non-Goals:** supporting unrar-free (a separate parser and flags for a limited tool); rar creation or rar passwords.

## Decisions

- **Reject rather than adapt.** Skipping unrar-free needs one check; adapting means a new list parser and extraction flags for a tool that cannot do passwords. 7z and bsdtar cover rar well. If only unrar-free is installed, the user gets the normal install hint for `unrar`.
- **Detect by banner.** Running the tool with no arguments prints `unrar-free` for the clone and `UNRAR ... freeware` for the real one. Chosen over version flags because both variants answer differently to them.
- **Cache per tool name** for the process, since backend selection runs often (availability checks on render).

## Risks / Trade-offs

- A distribution that renames the banner would defeat detection; the result is the previous behaviour, not a regression.
- Users with only unrar-free lose rar support until they install another tool, which is preferable to wrong listings.
