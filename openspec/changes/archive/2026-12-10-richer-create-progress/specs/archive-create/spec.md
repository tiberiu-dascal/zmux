## MODIFIED Requirements

### Requirement: Creation progress
The system SHALL show progress while an archive is written, for every format: the number of entries added out of the total, the number remaining, the entry currently being added, the amount written, speed and elapsed time, and a bar with a percentage. An entry is what the creating tool reports: a file, link or folder, except that 7z reports files and links only. For store-only archives the bar and percentage SHALL follow bytes written; for compressed archives they SHALL follow entries added and be understood as approximate. Until the total is known the dialog SHALL show that it is scanning, and if the total cannot be counted it SHALL omit the total, remaining count and percentage rather than fail the operation.

#### Scenario: Compressed archive
- **WHEN** a tar.gz of 8,930 entries is being created and 1,204 have been added
- **THEN** the dialog shows `1,204 / 8,930` added, `7,726` remaining, the current entry's path, and a percentage of about 13%

#### Scenario: Store-only archive
- **WHEN** a store-only zip is being created
- **THEN** the bar and percentage follow bytes written, and the entry counts and current entry are shown as well

#### Scenario: Long path
- **WHEN** the current entry's path is wider than the dialog
- **THEN** it is truncated in the middle so the file name stays visible

#### Scenario: Count unavailable
- **WHEN** the source tree cannot be fully counted
- **THEN** the archive is still created and the dialog shows the entries added and the current entry without a total
