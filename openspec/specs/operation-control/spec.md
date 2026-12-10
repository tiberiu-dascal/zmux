# operation-control Specification

## Purpose
Defines how zmux presents and controls long-running create and extract operations, including cancellation and cleanup.

## Requirements

### Requirement: Progress spinner
The system SHALL show an indeterminate spinner in a blocking dialog while a create, extract or delete operation runs; the explorer and preview SHALL NOT be operable until it ends.

#### Scenario: Operation running
- **WHEN** an extract is in progress
- **THEN** the dialog spinner animates and the explorer cursor cannot be moved

### Requirement: Single operation at a time
The system SHALL refuse to start a second create or extract while one is running and SHALL say so.

#### Scenario: Second operation
- **WHEN** the user triggers extract during a running create
- **THEN** the status bar reports an operation is already in progress

### Requirement: Cancellation
The system SHALL cancel the running operation on the cancel key, terminating the tool and all of its child processes.

#### Scenario: Cancel
- **WHEN** the user presses `ctrl+c` during an operation
- **THEN** the tool process group is terminated and the operation ends

### Requirement: Partial output removal
The system SHALL remove partial output (a half-written archive or a newly created extraction folder) after cancellation and report that it did so.

#### Scenario: Cancel during create
- **WHEN** archive creation is cancelled
- **THEN** the incomplete archive file is deleted and the status bar says the operation was cancelled and cleaned up

### Requirement: Quit while running
The system SHALL cancel and clean up a running operation before exiting if the user quits during it.

#### Scenario: Quit during extract
- **WHEN** the user quits while extracting
- **THEN** the operation is cancelled, partial output removed, and the program exits
