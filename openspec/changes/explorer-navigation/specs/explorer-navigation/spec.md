# Spec Delta

## ADDED Requirements

### Requirement: Hidden-file toggle
The system SHALL let the user hide and show entries whose name starts with `.` using the `toggle_hidden` action (`.` by default). Hidden entries SHALL be shown by default, and the choice SHALL last for the session and apply to every folder.

#### Scenario: Hide dotfiles
- **WHEN** the explorer lists `.git` and `src` and the user triggers `toggle_hidden`
- **THEN** only `src` is listed and the header shows that hidden files are hidden

#### Scenario: Cursor survives the toggle
- **WHEN** the cursor is on `src` and the user toggles hidden files
- **THEN** the cursor stays on `src`

#### Scenario: Cursor entry becomes hidden
- **WHEN** the cursor is on `.git` and the user hides hidden files
- **THEN** the cursor moves to the nearest listed entry

#### Scenario: Marked hidden entries
- **WHEN** a hidden entry is marked and then hidden by the toggle
- **THEN** it stays marked and is still included in the marked count and in actions on the marked set

### Requirement: Sort options
The system SHALL let the user cycle the sort key through name, size and modification time with the `sort` action (`s` by default) and reverse the order with the `sort_reverse` action (`S` by default). Folders SHALL stay grouped before files. Name sorting SHALL be case-insensitive, size and time sorting SHALL put larger and newer entries first, and ties SHALL fall back to name. The default SHALL be name ascending.

#### Scenario: Sort by size
- **WHEN** the user triggers `sort` once from the default
- **THEN** files are listed largest first, folders remain above files, and the header shows the sort key

#### Scenario: Reverse the order
- **WHEN** the user triggers `sort_reverse`
- **THEN** the order within folders and within files is reversed

#### Scenario: Cycle wraps
- **WHEN** the user triggers `sort` past modification time
- **THEN** the sort returns to name

#### Scenario: Sort persists across folders
- **WHEN** a sort is active and the user enters another folder
- **THEN** that folder is listed with the same sort

### Requirement: Go to path
The system SHALL open a path prompt with the `goto` action (`~` by default). The prompt SHALL expand a leading `~` to the home folder, resolve relative paths against the current folder, and clean the result. Enter SHALL navigate to the folder; if the path names a file, the explorer SHALL show its folder with the cursor on that file. Esc SHALL close the prompt without navigating.

#### Scenario: Absolute path
- **WHEN** the user types `/etc` and presses Enter
- **THEN** the explorer lists `/etc`

#### Scenario: Home and relative paths
- **WHEN** the user types `~/projects` or `../other`
- **THEN** the explorer lists the matching folder

#### Scenario: Path to a file
- **WHEN** the user types the path of `/home/u/a.zip`
- **THEN** the explorer lists `/home/u` with the cursor on `a.zip`

#### Scenario: Path does not exist or cannot be read
- **WHEN** the user types a path that does not exist or cannot be read
- **THEN** the prompt stays open with an error message and the explorer does not move

#### Scenario: Keys are typed, not run
- **WHEN** the prompt is open and the user types `q`
- **THEN** the character goes into the path and no action runs

### Requirement: Bookmarks
The system SHALL let the user bookmark the current folder with `bookmark_add` (`m` by default) and open a bookmark list with `bookmarks` (`'` by default). Selecting a bookmark with Enter SHALL navigate to it, and `d` in the list SHALL remove it. Bookmarks SHALL be unique, kept in the order added, and saved to the config file so they survive restarts.

#### Scenario: Add a bookmark
- **WHEN** the user triggers `bookmark_add` in `/home/u/src`
- **THEN** a message confirms it and `/home/u/src` appears in the bookmark list

#### Scenario: Duplicate bookmark
- **WHEN** the user bookmarks a folder that is already bookmarked
- **THEN** no duplicate is added and a message says it already exists

#### Scenario: Jump to a bookmark
- **WHEN** the user opens the list, moves to a bookmark and presses Enter
- **THEN** the explorer navigates to it

#### Scenario: Remove a bookmark
- **WHEN** the user presses `d` on a bookmark in the list
- **THEN** it is removed from the list and from the config file

#### Scenario: Bookmark no longer exists
- **WHEN** the user selects a bookmark whose folder has been deleted
- **THEN** an error dialog shows the error and the explorer does not move

#### Scenario: Empty list
- **WHEN** there are no bookmarks and the user opens the list
- **THEN** the list says there are no bookmarks and how to add one

### Requirement: Folder history
The system SHALL keep a history of the folders the explorer has shown in this session. The `back` action (`ctrl+o` by default) SHALL return to the previous folder with the cursor on the entry last selected there, and `forward` (`tab` by default) SHALL undo a `back`. Navigating to a new folder after going back SHALL discard the forward history.

#### Scenario: Go back
- **WHEN** the user enters `src` from `/home/u` and triggers `back`
- **THEN** the explorer lists `/home/u` with the cursor on `src`

#### Scenario: Go forward
- **WHEN** the user has gone back and triggers `forward`
- **THEN** the explorer lists `src` again

#### Scenario: Nothing to go back to
- **WHEN** there is no earlier folder and the user triggers `back`
- **THEN** nothing changes and no error is shown

#### Scenario: New navigation discards forward history
- **WHEN** the user goes back and then enters a different folder
- **THEN** `forward` does nothing
