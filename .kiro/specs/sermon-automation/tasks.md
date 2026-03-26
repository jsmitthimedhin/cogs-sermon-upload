# Implementation Plan: Sermon Automation CLI

## Overview

Implement `cogs-sermon-upload` as a Go CLI tool using Cobra for flag parsing, Vosk for offline speech recognition, and FFmpeg for audio processing. The pipeline runs sequentially: detect boundaries → trim → normalize → export → upload to Spotify → upload to Tithely → post to Facebook.

## Tasks

- [x] 1. Initialize Go module and project structure
  - Run `go mod init` and create the directory layout from the design: `cmd/`, `config/`, `audio/`, `metadata/`, `upload/`, `pipeline/`
  - Add dependencies: `github.com/spf13/cobra`, `gopkg.in/yaml.v3`, `github.com/alphacep/vosk-api/go`, `pgregory.net/rapid`
  - Create `main.go` entry point that calls `cmd.Execute()`
  - _Requirements: 10.1_

- [x] 2. Implement configuration management
  - [x] 2.1 Implement `config/config.go` with `Config`, `SpotifyConfig`, `TithelyConfig`, `FacebookConfig`, `AudioConfig`, `OutputConfig` structs and YAML tags
    - Implement `LoadConfig(path string) (*Config, error)` to read and unmarshal the YAML file
    - Implement `CreateTemplate(path string) error` that writes a template config with placeholder values and `0600` permissions
    - Implement `ValidateCredentials(skipSteps []string) error` that checks all required credential fields are non-empty for non-skipped steps
    - On first run (config file not found), call `CreateTemplate` and exit with instructions
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6_

  - [ ]* 2.2 Write property test for config round-trip serialization
    - **Property 16: Config Round-Trip Serialization**
    - **Validates: Requirements 9.3, 2a.1**

  - [ ]* 2.3 Write property test for credential validation
    - **Property 17: Credential Validation Detects Missing Fields**
    - **Validates: Requirements 9.5**

  - [ ]* 2.4 Write unit tests for config
    - Test template file creation on first run (Requirement 9.4)
    - Test default config path resolution (Requirement 9.1)
    - Test custom config path via `--config` flag (Requirement 9.2)

- [x] 3. Implement sermon metadata collection and validation
  - [x] 3.1 Implement `metadata/metadata.go` with `SermonMetadata` struct
    - Implement `ValidateDate(date string) error` using `time.Parse` with `"2006-01-02"` layout
    - Implement `FormatDescription(m *SermonMetadata) string` including date, title, preacher, season, and readings
    - Implement `FormatFilename(m *SermonMetadata) string` producing `YYYY-MM-DD-<slugified-title>.mp3`
    - Implement `CollectMetadata(flags SermonMetadata) (*SermonMetadata, error)` that prompts interactively for any missing fields
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

  - [ ]* 3.2 Write property test for date validation
    - **Property 11: Date Validation Accepts Valid and Rejects Invalid Dates**
    - **Validates: Requirements 5.3**

  - [ ]* 3.3 Write property test for formatted description
    - **Property 12: Formatted Description Contains All Metadata Fields**
    - **Validates: Requirements 5.4**

  - [ ]* 3.4 Write property test for output filename pattern
    - **Property 10: Output Filename Matches Metadata Pattern**
    - **Validates: Requirements 4.4**

  - [ ]* 3.5 Write unit tests for metadata
    - Test interactive prompting for missing fields (Requirement 5.2)
    - Test metadata confirmation display (Requirement 5.5)

- [x] 4. Implement audio format validation and FFmpeg check
  - [x] 4.1 Implement audio format validation in `cmd/root.go`
    - Check file existence and extension (case-insensitive) against `.wav`, `.aiff`, `.flac`, `.mp3`
    - Exit with descriptive error for missing file or unsupported format
    - Implement `CheckFFmpeg() error` in `audio/export.go` using `exec.LookPath("ffmpeg")`
    - _Requirements: 1.1, 1.2, 1.3, 4.5_

  - [ ]* 4.2 Write property test for audio format validation
    - **Property 1: Audio Format Validation Accepts Supported and Rejects Unsupported Formats**
    - **Validates: Requirements 1.1, 1.3**

  - [ ]* 4.3 Write unit test for FFmpeg not found error
    - Test that missing FFmpeg produces the correct error message (Requirement 4.5)

- [x] 5. Implement speech recognition and boundary detection
  - [x] 5.1 Implement `audio/detect.go` with `BoundaryResult` struct and `DetectBoundaries` function
    - Use Vosk Go binding to transcribe audio with word-level timestamps
    - Scan transcript for first occurrence of any start phrase; return error if none found
    - Scan transcript after start for first occurrence of any end phrase; fall back to file end with warning if none found
    - Log matched phrases and timestamps
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7_

  - [ ]* 5.2 Write property test for boundary phrase detection
    - **Property 2: Boundary Detection Correctly Identifies Start and End Phrases**
    - **Validates: Requirements 2.2, 2.3**

  - [ ]* 5.3 Write property test for missing start phrase error
    - **Property 3: Missing Start Phrase Produces an Error**
    - **Validates: Requirements 2.4**

  - [ ]* 5.4 Write property test for end-of-file fallback
    - **Property 4: Missing End Phrase Falls Back to File End**
    - **Validates: Requirements 2.5**

  - [ ]* 5.5 Write property test for boundary report completeness
    - **Property 5: Boundary Report Contains All Required Fields**
    - **Validates: Requirements 2.6, 2.7**

  - [ ]* 5.6 Write property test for custom phrase override
    - **Property 6: Custom Config Phrases Override Defaults**
    - **Validates: Requirements 2a.3**

  - [ ]* 5.7 Write unit test for default phrase fallback
    - Test that built-in defaults are used when config has no custom phrases (Requirement 2a.2)

- [x] 6. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 7. Implement audio trimming, normalization, and MP3 export
  - [x] 7.1 Implement `audio/trim.go` — `TrimAudio(inputPath string, start, end time.Duration) (string, error)`
    - Build and execute FFmpeg `-ss`/`-to` command; write output to a temp file
    - _Requirements: 2.2, 2.3, 2.5_

  - [x] 7.2 Implement `audio/normalize.go` — `NormalizeAudio(inputPath string, targetLUFS float64) (string, float64, float64, error)`
    - Use FFmpeg `loudnorm` filter with two-pass approach; capture before/after LUFS from FFmpeg JSON output
    - _Requirements: 3.1, 3.2, 3.3_

  - [ ]* 7.3 Write property test for normalization LUFS target
    - **Property 7: Normalization Command Uses Correct LUFS Target**
    - **Validates: Requirements 3.1, 3.2**

  - [ ]* 7.4 Write property test for normalization report
    - **Property 8: Normalization Report Contains Before and After Loudness**
    - **Validates: Requirements 3.3**

  - [x] 7.5 Implement `audio/export.go` — `ExportMP3(inputPath string, bitrate int, outputDir string, metadata SermonMetadata) (string, error)`
    - Build FFmpeg command with `-b:a <bitrate>k`; write to `outputDir/<filename>` derived from `FormatFilename`
    - _Requirements: 4.1, 4.2, 4.3, 4.4_

  - [ ]* 7.6 Write property test for MP3 export command
    - **Property 9: MP3 Export Command Uses Correct Bitrate and Output Path**
    - **Validates: Requirements 4.1, 4.2, 4.3**

- [x] 8. Implement upload clients with retry logic
  - [x] 8.1 Implement `RetryWithBackoff` in a shared `upload/retry.go`
    - Retry up to 3 times on HTTP 429 or 5xx; use exponential backoff `baseDelay * 2^attempt` plus 0–500ms jitter
    - Do not retry on 401/403
    - _Requirements: 6.4, 7.4, 8.4_

  - [ ]* 8.2 Write property test for retry behavior
    - **Property 14: Upload Clients Retry on Transient Errors**
    - **Validates: Requirements 6.4, 7.4, 8.4**

  - [x] 8.3 Implement `upload/spotify.go` — `SpotifyUploader.Upload`
    - Authenticate using OAuth2 client credentials + refresh token; set episode title, description, publication date from metadata; return episode URL
    - _Requirements: 6.1, 6.2, 6.3, 6.5_

  - [ ]* 8.4 Write property test for Spotify upload payload
    - **Property 13: Upload Request Payloads Contain Correct Metadata (Spotify)**
    - **Validates: Requirements 6.2**

  - [ ]* 8.5 Write unit tests for Spotify uploader
    - Test auth error handling (Requirement 6.3)
    - Test successful upload returns URL (Requirement 6.5)

  - [x] 8.6 Implement `upload/tithely.go` — `TithelyUploader.Upload`
    - Authenticate with API key; set sermon title, description, date from metadata; return sermon page URL
    - _Requirements: 7.1, 7.2, 7.3, 7.5_

  - [ ]* 8.7 Write property test for Tithely upload payload
    - **Property 13: Upload Request Payloads Contain Correct Metadata (Tithely)**
    - **Validates: Requirements 7.2**

  - [ ]* 8.8 Write unit tests for Tithely uploader
    - Test auth error handling (Requirement 7.3)
    - Test successful upload returns URL (Requirement 7.5)

  - [x] 8.9 Implement `upload/facebook.go` — `FacebookPublisher.PostAndComment`
    - Create page post with sermon title and description; add comment with Spotify and Tithely URLs; return post URL
    - _Requirements: 8.1, 8.2, 8.3, 8.5_

  - [ ]* 8.10 Write property test for Facebook post and comment content
    - **Property 15: Facebook Post and Comment Contain Correct Content**
    - **Validates: Requirements 8.1, 8.2**

  - [ ]* 8.11 Write unit tests for Facebook publisher
    - Test auth error handling (Requirement 8.3)
    - Test successful post returns URL (Requirement 8.5)

- [x] 9. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. Implement pipeline orchestration
  - [x] 10.1 Implement `pipeline/pipeline.go` with `PipelineState`, `PipelineOptions`, `StepResult`, and `Run`
    - Execute steps in order: detect → trim → normalize → export → spotify → tithely → facebook
    - Respect `SkipSteps` and `DryRun` options; stop and report on any step failure
    - In dry-run mode, prefix every output line with `[DRY RUN]` and print planned actions for skipped upload steps
    - Print step status messages on each completion; print final summary with MP3 path and all URLs
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 11.1, 11.2, 11.3_

  - [ ]* 10.2 Write property test for pipeline step order
    - **Property 19: Pipeline Executes Steps in Defined Order**
    - **Validates: Requirements 10.1, 10.2**

  - [ ]* 10.3 Write property test for pipeline failure behavior
    - **Property 20: Pipeline Stops and Reports on Step Failure**
    - **Validates: Requirements 10.4**

  - [ ]* 10.4 Write property test for pipeline summary
    - **Property 21: Pipeline Summary Contains All Outputs**
    - **Validates: Requirements 10.5**

  - [ ]* 10.5 Write property test for dry run skipping uploads
    - **Property 22: Dry Run Skips Upload Steps**
    - **Validates: Requirements 11.1**

  - [ ]* 10.6 Write property test for dry run output prefix
    - **Property 23: Dry Run Output Lines Are Prefixed**
    - **Validates: Requirements 11.2, 11.3**

  - [ ]* 10.7 Write property test for no credential leakage
    - **Property 18: No Credential Leakage in Output**
    - **Validates: Requirements 9.6**

- [x] 11. Wire CLI flags and pipeline in `cmd/root.go`
  - [x] 11.1 Define all Cobra flags: `--file`, `--date`, `--title`, `--preacher`, `--season`, `--readings`, `--skip`, `--dry-run`, `--config`, `--loudness`, `--bitrate`, `--output-dir`
    - Parse `--skip` as comma-separated step names into `[]StepName`
    - Call `config.LoadConfig`, `metadata.CollectMetadata`, display formatted description for confirmation, then `pipeline.Run`
    - _Requirements: 1.1, 5.1, 9.1, 9.2, 10.1, 10.2, 11.1_

  - [ ]* 11.2 Write unit tests for CLI flag wiring
    - Test `--skip` parsing produces correct `SkipSteps` slice
    - Test `--dry-run` flag sets `DryRun: true` in options

- [x] 12. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests use `pgregory.net/rapid` with minimum 100 iterations; each must include the tag comment `// Feature: sermon-automation, Property {N}: {property_text}`
- Unit tests complement property tests by covering concrete examples, error conditions, and integration points
- Config file must be created with `0600` permissions; credentials must never appear in any log or error output
