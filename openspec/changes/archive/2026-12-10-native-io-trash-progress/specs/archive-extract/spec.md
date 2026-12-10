## ADDED Requirements

### Requirement: In-process zip and tar extraction
The system SHALL extract unencrypted zip and all tar variants without an external extractor (compressed tar uses the external decompressor as a stream), checking each entry before writing it and stopping at the first unsafe entry.

#### Scenario: Unsafe entry mid-archive
- **WHEN** a tar contains a link escaping the target folder after valid entries
- **THEN** extraction stops, the new folder is removed and the reason is reported
