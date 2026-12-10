# explorer-layout Specification

## Purpose
Defines the main screen of zmux: a three-pane layout with a file explorer, a preview, and an item-info pane, plus navigation and multi-selection.

## Requirements

### Requirement: Launch in the current directory
The system SHALL start with no arguments and use the shell's current working directory as the explorer's initial directory.

#### Scenario: Start without arguments
- **WHEN** the user runs `zmux` from `/home/u/projects`
- **THEN** the explorer lists the contents of `/home/u/projects`

### Requirement: Three-pane layout
The system SHALL render an explorer pane on the left, and on the right a preview pane occupying 80% of the right column height above an info pane occupying 20%, with a status bar along the bottom.

#### Scenario: Default layout
- **WHEN** the terminal is at least 80x24
- **THEN** the explorer, preview, info pane, and status bar are all visible with the specified proportions

#### Scenario: Terminal resized
- **WHEN** the terminal is resized
- **THEN** the layout is recomputed and re-rendered without restarting

#### Scenario: Terminal too small
- **WHEN** the terminal is smaller than the minimum supported size
- **THEN** the system shows a message asking for a larger terminal instead of a corrupted layout

### Requirement: Explorer navigation
The system SHALL let the user move the cursor, enter the selected directory, go to the parent directory, and jump to the first or last entry, listing directories before files.

#### Scenario: Enter a directory
- **WHEN** the cursor is on a directory and the user triggers the enter action
- **THEN** the explorer shows that directory's contents with the cursor on the first entry

#### Scenario: Go to parent
- **WHEN** the user triggers the parent action
- **THEN** the explorer shows the parent directory with the cursor on the directory just left

#### Scenario: Unreadable directory
- **WHEN** the user enters a directory they cannot read
- **THEN** the explorer stays in place and an error dialog shows the error

### Requirement: Item info pane
The system SHALL show metadata for the item under the cursor in the info pane, including name, size, permissions, modification time, and, for archives, the detected format and the tool that will be used.

#### Scenario: Regular file selected
- **WHEN** the cursor is on a regular file
- **THEN** the info pane shows its name, size, permissions, and modification time

#### Scenario: Archive selected
- **WHEN** the cursor is on a recognized archive
- **THEN** the info pane additionally shows the detected format and the tool or a missing-tool notice

### Requirement: Multi-selection
The system SHALL allow marking and unmarking multiple explorer entries, show marked entries distinctly, and use the marked set (or the entry under the cursor if none are marked) as the target of create actions.

#### Scenario: Mark entries
- **WHEN** the user toggles the mark action on two entries
- **THEN** both appear marked and the status bar shows the marked count

#### Scenario: No marks
- **WHEN** nothing is marked and the user triggers create
- **THEN** the entry under the cursor is the sole source

### Requirement: Quit
The system SHALL exit cleanly and restore the terminal state when the user triggers the quit action.

#### Scenario: Quit while idle
- **WHEN** no operation is running and the user triggers quit
- **THEN** the program exits and the terminal is restored
