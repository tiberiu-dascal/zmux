# keymap-config Specification

## Purpose
Defines zmux's default vim-style single-key bindings and how users override them in a TOML configuration file.

## Requirements

### Requirement: Vim-style defaults
The system SHALL ship default single-key bindings: `j`/`k` down/up, `h`/`l` parent/enter, `g`/`G` first/last, `space` toggle mark, `a` create archive, `x` extract, `q` quit, `?` help, and `ctrl+d`/`ctrl+u` half-page.

#### Scenario: No config file
- **WHEN** no configuration file exists
- **THEN** the default bindings work

### Requirement: Single keys only
The system SHALL bind each action to single key presses (optionally with modifiers) and SHALL NOT support multi-key sequences.

#### Scenario: Sequence in config
- **WHEN** a binding is the sequence `gg`
- **THEN** the system reports an invalid key at startup naming the entry

### Requirement: TOML configuration
The system SHALL read overrides from `$XDG_CONFIG_HOME/zmux/config.toml`, falling back to `~/.config/zmux/config.toml`, mapping action names to a key or list of keys.

#### Scenario: Override one action
- **WHEN** the config sets `quit = ["q", "ctrl+q"]`
- **THEN** both keys quit and all other actions keep their defaults

### Requirement: Override semantics
The system SHALL replace (not merge) the key list of any action present in the config, and SHALL warn when two actions end up on the same key.

#### Scenario: Conflict
- **WHEN** two actions are bound to `x`
- **THEN** a warning identifies both actions

### Requirement: Invalid configuration handling
The system SHALL, on unknown actions, invalid keys, or TOML errors, report each problem with its line or name, and fall back to defaults for the affected entries instead of crashing.

#### Scenario: Unknown action
- **WHEN** the config contains `teleport = "t"`
- **THEN** a warning names the unknown action and the rest of the config still applies

### Requirement: Help overlay reflects bindings
The system SHALL show the currently effective bindings in a help overlay and in status-bar hints.

#### Scenario: Remapped key
- **WHEN** `extract` is remapped to `e` and the user opens help
- **THEN** help lists `e` for extract

### Requirement: Permanent delete action
The system SHALL provide a `delete_permanent` action, bound to `D` by default, separate from `delete` (`d`, trash).

#### Scenario: Default bindings
- **WHEN** no keymap override exists
- **THEN** `d` moves to trash and `D` deletes permanently after confirmation
