# themes Specification

## Purpose
Defines zmux's built-in color themes and how users select and customize them.

## Requirements

### Requirement: Built-in themes
The system SHALL include the themes `rose-pine`, `catppuccin-mocha`, `catppuccin-macchiato`, and `gruvbox`.

#### Scenario: Select a theme
- **WHEN** the config sets `theme = "catppuccin-mocha"`
- **THEN** the UI uses that theme's colors

### Requirement: Default theme
The system SHALL use a built-in default theme when none is configured.

#### Scenario: No theme configured
- **WHEN** the config has no theme setting
- **THEN** the UI renders with the default theme

### Requirement: Semantic color roles
The system SHALL color UI elements through named roles (including background, foreground, border, selection, directory, archive, marked, error, and accent), each theme defining all of them.

#### Scenario: Selection color
- **WHEN** the cursor is on an entry
- **THEN** it is drawn with the active theme's selection role

### Requirement: User color overrides
The system SHALL let users override individual roles in the config with hex colors, leaving unspecified roles on the selected theme.

#### Scenario: Override accent
- **WHEN** the config sets `accent = "#ff8800"` under the theme overrides
- **THEN** the accent role uses that color and other roles are unchanged

### Requirement: Invalid theme input
The system SHALL fall back to the default theme and warn for an unknown theme name, and ignore with a warning any override that is not a valid color.

#### Scenario: Unknown theme
- **WHEN** the config sets `theme = "nope"`
- **THEN** the default theme is used and a warning is shown

### Requirement: Color depth fallback
The system SHALL degrade colors to the nearest 256-color or 16-color values when the terminal lacks truecolor support, and remain usable on a Linux virtual console.

#### Scenario: 256-color terminal
- **WHEN** `COLORTERM` is not `truecolor` and the terminal supports 256 colors
- **THEN** theme colors are mapped to the nearest 256-color values
