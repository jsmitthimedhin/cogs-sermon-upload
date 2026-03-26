# Requirements Document

## Introduction

A Go CLI tool (`cogs-sermon-upload`) that automates the weekly sermon processing workflow for a church. The current manual process involves trimming raw audio from a USB drive, amplifying volume in GarageBand, exporting to MP3, uploading to Spotify for Podcasters, uploading to the church Tithely website, and posting links on Facebook. This tool consolidates all steps into a single command-line workflow, using speech recognition to automatically detect sermon boundaries, reducing the ~30 minute weekly task to a single invocation.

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
- **Spotify_Uploader**: The component responsible for uploading episodes to Spotify for Podcasters via its API
- **Tithely_Uploader**: The component responsible for uploading sermon audio to the church Tithely website
- **Facebook_Publisher**: The component responsible for creating a post on the church Facebook page and commenting with links
- **Config_File**: A YAML or TOML configuration file storing API credentials, default paths, and church-specific settings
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

**User Story:** As a church media volunteer, I want to provide sermon details (date, title, preacher, liturgical season, readings), so that all uploads have consistent and complete descriptions.

#### Acceptance Criteria

1. THE CLI SHALL accept Sermon_Metadata via CLI flags: `--date`, `--title`, `--preacher`, `--season`, and `--readings`
2. WHERE Sermon_Metadata fields are not provided via flags, THE CLI SHALL prompt the user interactively for each missing field
3. IF the `--date` flag value is not a valid date in YYYY-MM-DD format, THEN THE CLI SHALL exit with an error message indicating the expected format
4. THE CLI SHALL format a description string from the Sermon_Metadata containing: date, sermon title, preacher name, liturgical season, and readings
5. WHEN all metadata is collected, THE CLI SHALL display the formatted description for user confirmation before proceeding with uploads

### Requirement 6: Spotify for Podcasters Upload

**User Story:** As a church media volunteer, I want the CLI to upload the MP3 and metadata to Spotify for Podcasters, so that the sermon is published as a podcast episode automatically.

#### Acceptance Criteria

1. WHEN the MP3_Export and Sermon_Metadata are ready, THE Spotify_Uploader SHALL upload the episode to the configured Spotify for Podcasters account
2. THE Spotify_Uploader SHALL set the episode title, description, and publication date from the Sermon_Metadata
3. IF the Spotify API returns an authentication error, THEN THE Spotify_Uploader SHALL exit with an error message instructing the user to refresh credentials in the Config_File
4. IF the Spotify API returns a rate limit or server error, THEN THE Spotify_Uploader SHALL retry the upload up to 3 times with exponential backoff
5. WHEN the upload succeeds, THE Spotify_Uploader SHALL output the episode URL to the user

### Requirement 7: Tithely Website Upload

**User Story:** As a church media volunteer, I want the CLI to upload the sermon to the church Tithely website, so that the sermon is available on the church site without manual browser interaction.

#### Acceptance Criteria

1. WHEN the MP3_Export and Sermon_Metadata are ready, THE Tithely_Uploader SHALL upload the sermon audio to the configured Tithely church site
2. THE Tithely_Uploader SHALL set the sermon title, description, and date from the Sermon_Metadata
3. IF the Tithely API returns an authentication error, THEN THE Tithely_Uploader SHALL exit with an error message instructing the user to update credentials in the Config_File
4. IF the Tithely API returns a server error, THEN THE Tithely_Uploader SHALL retry the upload up to 3 times with exponential backoff
5. WHEN the upload succeeds, THE Tithely_Uploader SHALL output the sermon page URL to the user

### Requirement 8: Facebook Page Post

**User Story:** As a church media volunteer, I want the CLI to create a Facebook post on the church page and comment with the Spotify and Tithely links, so that the congregation is notified with a single action.

#### Acceptance Criteria

1. WHEN both the Spotify episode URL and Tithely sermon URL are available, THE Facebook_Publisher SHALL create a post on the configured church Facebook page with the sermon title and description
2. WHEN the Facebook post is created, THE Facebook_Publisher SHALL add a comment containing the Spotify episode URL and the Tithely sermon URL
3. IF the Facebook API returns an authentication error, THEN THE Facebook_Publisher SHALL exit with an error message instructing the user to refresh the page access token in the Config_File
4. IF the Facebook API returns a rate limit or server error, THEN THE Facebook_Publisher SHALL retry the request up to 3 times with exponential backoff
5. WHEN the post and comment are created, THE Facebook_Publisher SHALL output the Facebook post URL to the user

### Requirement 9: Configuration Management

**User Story:** As a church media volunteer, I want to store API credentials and default settings in a configuration file, so that I do not have to re-enter them each week.

#### Acceptance Criteria

1. THE CLI SHALL read configuration from a YAML file located at `~/.cogs-sermon-upload/config.yaml`
2. WHERE a `--config` flag is provided, THE CLI SHALL read configuration from the specified file path instead of the default
3. THE Config_File SHALL store: Spotify API credentials, Tithely API credentials, Facebook page access token, Facebook page ID, default output directory, default loudness target, Sermon_Start_Phrase patterns, and Sermon_End_Phrase patterns
4. IF the Config_File does not exist on first run, THEN THE CLI SHALL create a template Config_File with placeholder values and exit with a message instructing the user to fill in credentials
5. THE CLI SHALL validate that all required credentials are present in the Config_File before attempting any uploads
6. THE CLI SHALL NOT log or print API credentials, tokens, or secrets to stdout or stderr at any verbosity level

### Requirement 10: Workflow Orchestration

**User Story:** As a church media volunteer, I want to run the entire workflow with a single command, so that the full process from audio trimming to social media posting completes without manual intervention between steps.

#### Acceptance Criteria

1. THE CLI SHALL execute the workflow steps in order: detect sermon boundaries via speech recognition, trim audio, normalize volume, export MP3, upload to Spotify, upload to Tithely, post to Facebook
2. WHERE a `--skip` flag is provided with step names (e.g., `--skip spotify,facebook`), THE CLI SHALL skip the specified steps
3. WHEN each step completes, THE CLI SHALL print a status message indicating success and the step name
4. IF any step fails, THEN THE CLI SHALL stop execution, print the error, and indicate which steps completed and which remain
5. WHEN all steps complete, THE CLI SHALL print a summary listing all output URLs and the path to the MP3_Export

### Requirement 11: Dry Run Mode

**User Story:** As a church media volunteer, I want a dry run mode that shows what the CLI would do without making changes, so that I can verify the configuration and metadata before committing.

#### Acceptance Criteria

1. WHERE the `--dry-run` flag is provided, THE CLI SHALL execute audio processing steps (trim, normalize, export) but skip all upload and posting steps
2. WHILE in dry run mode, THE CLI SHALL print the actions that would be taken for each skipped step, including the target URLs and metadata that would be sent
3. WHILE in dry run mode, THE CLI SHALL prefix each output line with `[DRY RUN]` to clearly indicate no external changes are being made
