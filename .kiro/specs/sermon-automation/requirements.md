# Requirements Document

## Introduction

A Go CLI tool (`cogs-sermon-upload`) that automates the weekly sermon audio processing workflow for a church. The current manual process involves trimming raw audio from a USB drive, amplifying volume in GarageBand, and exporting to MP3. This tool consolidates all audio processing steps into a single command-line workflow, using speech recognition to automatically detect sermon boundaries, reducing the ~30 minute weekly task to a single invocation.

## Glossary

- **CLI**: The `cogs-sermon-upload` command-line application
- **Raw_Audio**: The unprocessed sermon audio file from the USB drive (WAV or similar lossless format)
- **Trimmed_Audio**: The raw audio after sermon boundaries have been detected and non-sermon content removed
- **Speech_Recognizer**: The component responsible for transcribing Raw_Audio to text using a speech-to-text engine for boundary detection
- **Sermon_Start_Phrase**: A spoken phrase indicating the beginning of the sermon, such as "Let's pray" or equivalent phrasing
- **Sermon_End_Phrase**: A spoken phrase indicating the end of the sermon, specifically "Let us confess our faith in the words of the Nicene creed" or equivalent phrasing, typically preceded by a brief period of silence
- **Normalized_Audio**: The trimmed audio after volume amplification/normalization has been applied
- **MP3_Export**: The final audio file encoded in MP3 format, ready for distribution
- **Sermon_Metadata**: A structured set of fields describing the sermon: date, title, preacher name, liturgical season, and scripture readings
- **Config_File**: A YAML configuration file storing default paths, speech recognition phrases, and audio processing settings
- **FFmpeg**: An external audio processing dependency used for trimming, amplification, and MP3 encoding

## Requirements

### Requirement 1: Audio File Input

**User Story:** As a church media volunteer, I want to specify the raw sermon audio file path, so that the CLI can process it without manual file copying.

#### Acceptance Criteria

1. WHEN a file path is provided as a CLI argument, THE CLI SHALL validate that the file exists and is a supported audio format (WAV, AIFF, FLAC, or MP3)
2. IF the provided file path does not exist, THEN THE CLI SHALL exit with a descriptive error message including the invalid path
3. IF the provided file is not a supported audio format, THEN THE CLI SHALL exit with an error message listing the supported formats

### Requirement 2: Speech-Based Sermon Boundary Detection and Trimming

**User Story:** As a church media volunteer, I want the CLI to automatically detect where the sermon begins and ends using speech recognition, so that I do not have to manually find and enter timestamps.

#### Acceptance Criteria

1. WHEN Raw_Audio is provided, THE Speech_Recognizer SHALL transcribe the audio to text for boundary detection
2. WHEN the Speech_Recognizer detects a Sermon_Start_Phrase (e.g., "Let's pray" or equivalent), THE CLI SHALL mark that point as the beginning of the Trimmed_Audio
3. WHEN the Speech_Recognizer detects a Sermon_End_Phrase (e.g., "Let us confess our faith in the words of the Nicene creed" or equivalent), THE CLI SHALL mark that point as the end of the Trimmed_Audio
4. IF the Speech_Recognizer does not detect a Sermon_Start_Phrase in the Raw_Audio, THEN THE CLI SHALL exit with an error message indicating that the sermon start could not be identified
5. IF the Raw_Audio ends before a Sermon_End_Phrase is detected, THEN THE CLI SHALL use the end of the Raw_Audio as the sermon end boundary and log a warning indicating that the ending phrase was not found
6. WHEN trimming is complete, THE CLI SHALL report the detected start time, detected end time, and duration of the Trimmed_Audio to the user
7. THE CLI SHALL log the matched start and end phrases along with their timestamps for user verification

### Requirement 2a: Speech Recognition Configuration

**User Story:** As a church media volunteer, I want to configure the speech recognition phrases used for boundary detection, so that the tool adapts if the liturgy changes.

#### Acceptance Criteria

1. THE Config_File SHALL store a list of Sermon_Start_Phrase patterns and a list of Sermon_End_Phrase patterns used for boundary detection
2. THE CLI SHALL provide default phrase patterns for Sermon_Start_Phrase ("Let's pray", "Let us pray") and Sermon_End_Phrase ("Let us confess our faith in the words of the Nicene creed") when no custom patterns are configured
3. WHERE custom phrase patterns are specified in the Config_File, THE CLI SHALL use those patterns instead of the defaults

### Requirement 3: Volume Normalization and Amplification

**User Story:** As a church media volunteer, I want the CLI to amplify and normalize the sermon audio volume, so that the output is consistently loud enough for listeners.

#### Acceptance Criteria

1. WHEN Trimmed_Audio is produced, THE CLI SHALL apply loudness normalization to a target of -16 LUFS (standard for podcasts)
2. WHERE a custom target loudness level is specified via a CLI flag, THE CLI SHALL normalize to that target instead of the default
3. WHEN normalization is complete, THE CLI SHALL report the measured loudness before and after processing

### Requirement 4: MP3 Export

**User Story:** As a church media volunteer, I want the processed audio exported as an MP3 file, so that it is compatible with all podcast platforms and the church website.

#### Acceptance Criteria

1. WHEN Normalized_Audio is produced, THE CLI SHALL encode the audio as an MP3 file at 128 kbps constant bitrate
2. WHERE a custom bitrate is specified via a CLI flag, THE CLI SHALL encode at that bitrate instead of the default
3. THE CLI SHALL write the MP3_Export to a configurable output directory, defaulting to the current working directory
4. THE CLI SHALL name the output file using the pattern `YYYY-MM-DD-sermon-title.mp3`, derived from the Sermon_Metadata
5. IF FFmpeg is not installed or not found in PATH, THEN THE CLI SHALL exit with an error message instructing the user to install FFmpeg

### Requirement 5: Sermon Metadata Collection

**User Story:** As a church media volunteer, I want to provide sermon details (date, title, preacher, liturgical season, readings), so that the output file is named correctly and metadata is recorded.

#### Acceptance Criteria

1. THE CLI SHALL accept Sermon_Metadata via CLI flags: `--date`, `--title`, `--preacher`, `--season`, and `--readings`
2. WHERE Sermon_Metadata fields are not provided via flags, THE CLI SHALL prompt the user interactively for each missing field
3. IF the `--date` flag value is not a valid date in YYYY-MM-DD format, THEN THE CLI SHALL exit with an error message indicating the expected format
4. THE CLI SHALL format a description string from the Sermon_Metadata containing: date, sermon title, preacher name, liturgical season, and readings
5. WHEN all metadata is collected, THE CLI SHALL display the formatted description for user confirmation before proceeding

### Requirement 6: Configuration Management

**User Story:** As a church media volunteer, I want to store default settings in a configuration file, so that I do not have to re-enter them each week.

#### Acceptance Criteria

1. THE CLI SHALL read configuration from a YAML file located at `~/.cogs-sermon-upload/config.yaml`
2. WHERE a `--config` flag is provided, THE CLI SHALL read configuration from the specified file path instead of the default
3. THE Config_File SHALL store: default output directory, default loudness target, default bitrate, Sermon_Start_Phrase patterns, and Sermon_End_Phrase patterns
4. IF the Config_File does not exist on first run, THEN THE CLI SHALL create a template Config_File with default values and exit with a message instructing the user to review settings
5. THE Config_File SHALL be created with `0600` permissions (user read/write only)

### Requirement 7: Workflow Orchestration

**User Story:** As a church media volunteer, I want to run the entire workflow with a single command, so that the full process from boundary detection to MP3 export completes without manual intervention between steps.

#### Acceptance Criteria

1. THE CLI SHALL execute the workflow steps in order: detect sermon boundaries via speech recognition, trim audio, normalize volume, export MP3
2. WHERE a `--skip` flag is provided with step names (e.g., `--skip detect,trim`), THE CLI SHALL skip the specified steps
3. WHEN each step completes, THE CLI SHALL print a status message indicating success and the step name
4. IF any step fails, THEN THE CLI SHALL stop execution, print the error, and indicate which steps completed and which remain
5. WHEN all steps complete, THE CLI SHALL print a summary listing the path to the MP3_Export

### Requirement 8: Dry Run Mode

**User Story:** As a church media volunteer, I want a dry run mode that shows what the CLI would do without making changes, so that I can verify the configuration and metadata before committing.

#### Acceptance Criteria

1. WHERE the `--dry-run` flag is provided, THE CLI SHALL execute all audio processing steps but prefix each output line with `[DRY RUN]` to clearly indicate the mode
2. WHILE in dry run mode, THE CLI SHALL print the actions that would be taken for each step
