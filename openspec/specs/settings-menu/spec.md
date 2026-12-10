# settings-menu Specification

## Purpose
Defines zmux's in-app settings menu, through which users choose the theme, background mode and key bindings without editing files.

## Requirements

### Requirement: Open and close the menu
The system SHALL open a full-screen settings menu with the `settings` action (default `,`) and close it with `esc` or by repeating the `settings` key, returning to the explorer with its state (directory, cursor, marks) unchanged.

#### Scenario: Open and close
- **WHEN** the user presses `,` and then `esc`
- **THEN** the settings menu appears and then disappears, and the explorer is exactly as before

#### Scenario: Busy operation
- **WHEN** an archive operation is running and the user opens settings
- **THEN** the menu opens and the operation continues and reports its result on return

### Requirement: Sections and navigation
The system SHALL present the sections Theme, Appearance and Key bindings, navigable with the same movement keys as the explorer (`j`/`k`, arrows, `enter`), and SHALL show a hint line with the keys valid in the current context.

#### Scenario: Navigate sections
- **WHEN** the user moves to Theme and presses `enter`
- **THEN** the list of themes is shown

### Requirement: Theme selection with live preview
The system SHALL list the built-in themes, mark the active one, apply each highlighted theme to the whole UI immediately as the cursor moves, keep the choice on `enter`, and restore the previously active theme on `esc`.

#### Scenario: Preview then cancel
- **WHEN** the user highlights `gruvbox` and presses `esc`
- **THEN** the UI returns to the previously active theme and nothing is saved

#### Scenario: Confirm
- **WHEN** the user highlights `rose-pine` and presses `enter`
- **THEN** `rose-pine` becomes the active theme and is saved

### Requirement: Transparent background toggle
The system SHALL let the user toggle between the terminal's own (possibly transparent) background and the theme's background, applying it immediately and saving it.

#### Scenario: Toggle
- **WHEN** the user toggles the background setting
- **THEN** the UI redraws with the new mode and the setting is saved

### Requirement: Key binding list
The system SHALL list every action with its current keys, mark actions whose keys differ from the defaults, and show unbound actions as unbound.

#### Scenario: Customized action
- **WHEN** `extract` has been rebound to `E`
- **THEN** the list shows `E` for extract marked as customized

### Requirement: Rebind by pressing a key
The system SHALL rebind the selected action by entering a capture state in which the next single key press (with optional modifiers) becomes its binding, SHALL cancel the capture on `esc`, and SHALL reject keys that cannot be used.

#### Scenario: Rebind
- **WHEN** the user selects `delete`, presses `enter`, then presses `D`
- **THEN** `D` is the only key for `delete` and it works in the explorer immediately

#### Scenario: Cancel capture
- **WHEN** the user presses `esc` during capture
- **THEN** the binding is unchanged

#### Scenario: Reserved key
- **WHEN** the user presses `ctrl+c` during capture
- **THEN** it cancels the capture and cannot be assigned to another action

### Requirement: Add, remove and reset keys
The system SHALL let the user add an extra key to an action, remove one of its keys, and reset an action to its default keys, and SHALL refuse to remove the last key of the `settings` action so the menu stays reachable.

#### Scenario: Add key
- **WHEN** the user adds `ctrl+q` to `quit`
- **THEN** both the existing key and `ctrl+q` quit

#### Scenario: Reset
- **WHEN** the user resets `quit`
- **THEN** its keys are the defaults and it is no longer marked customized

#### Scenario: Last settings key
- **WHEN** the user tries to remove the only key of `settings`
- **THEN** the system refuses and explains why

### Requirement: Conflict handling
The system SHALL detect when a chosen key is already bound to another action, name that action, and let the user either assign the key anyway (removing it from the other action) or cancel.

#### Scenario: Conflict
- **WHEN** the user binds `x` to `delete` while `extract` uses `x`
- **THEN** the system warns that `x` is bound to `extract` and asks whether to reassign it

#### Scenario: Reassign leaves unbound action
- **WHEN** the user confirms reassigning and `extract` is left with no keys
- **THEN** `extract` is shown as unbound and a warning says so

### Requirement: Immediate effect
The system SHALL apply theme, background and key changes to the running UI without restart, including help overlay and status-bar hints.

#### Scenario: Hints follow remap
- **WHEN** `quit` is rebound to `Q`
- **THEN** the status-bar hints and help overlay show `Q`
