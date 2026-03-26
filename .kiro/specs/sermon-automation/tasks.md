# Implementation Plan: Sermon Automation CLI

## Overview

Implement `cogs-sermon-upload` as a Go CLI tool using Cobra for flag parsing, Vosk for offline speech recognition, and FFmpeg for audio processing. The pipeline runs sequentially: detect boundaries → trim → normalize → export MP3.

## Tasks

- [x] 1. Initialize Go module and project structure
  - Run `go mod init` and create the directory layout from the design: `cmd/`, `config/`, `audio/`, `metadata/`, `pipeline/`
  - Add dependencies: `github.com/spf13/cobra`, `gopkg.in/yaml.v3`, `pgregory.net/rapid`
  - Create `main.go` entry point that calls `cmd.Execute()`
  - _Requirements: 7.1_

- [x] 2. Implement configuration management
  - [x] 2.1 Implement `config/config.go` with `Config`, `AudioConfig`, `OutputConfig` structs and YAML tags
    - Implement `LoadConfig(path string) (*Config, error)` to read and unmarshal the YAML file
    - Implement `CreateTemplate(path string) error` that writes a template config with default values and `0600` permissions
    - On first run (config file not found), call `CreateTemplate` and exit with instructions
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

- [x] 3. Implement sermon metadata collection and validation
  - [x] 3.1 Implement `metadata/metadata.go` with `SermonMetadata` struct
    - Implement `ValidateDate(date string) error` using `time.Parse` with `"2006-01-02"` layout
    - Implement `FormatDescription(m *SermonMetadata) string` including date, title, preacher, season, and readings
    - Implement `FormatFilename(m *SermonMetadata) string` producing `YYYY-MM-DD-<slugified-title>.mp3`
    - Implement `CollectMetadata(flags SermonMetadata) (*SermonMetadata, error)` that prompts interactively for any missing fields
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

- [x] 4. Implement audio format validation and FFmpeg check
  - [x] 4.1 Implement audio format validation in `audio/validate.go` and `CheckFFmpeg` in `audio/export.go`
    - Check file existence and extension (case-insensitive) against `.wav`, `.aiff`, `.flac`, `.mp3`
    - Exit with descriptive error for missing file or unsupported format
    - Implement `CheckFFmpeg() error` using `exec.LookPath("ffmpeg")`
    - _Requirements: 1.1, 1.2, 1.3, 4.5_

- [x] 5. Implement speech recognition and boundary detection
  - [x] 5.1 Implement `audio/detect.go` with `Transcriber` interface, `BoundaryResult` struct, and `DetectBoundaries` function
    - Define `Transcriber` interface for swappable speech engines
    - Implement `VoskTranscriber` behind `//go:build cgo` tag in `audio/vosk.go`
    - Scan transcript for first occurrence of any start phrase; return error if none found
    - Scan transcript after start for first occurrence of any end phrase; fall back to file end with warning if none found
    - Log matched phrases and timestamps
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2a.1, 2a.2, 2a.3_

- [x] 6. Checkpoint - Ensure all tests pass

- [x] 7. Implement audio trimming, normalization, and MP3 export
  - [x] 7.1 Implement `audio/trim.go` — `TrimAudio(inputPath string, start, end time.Duration) (string, error)`
    - Build and execute FFmpeg `-ss`/`-to` command; write output to a temp file
    - _Requirements: 2.2, 2.3, 2.5_

  - [x] 7.2 Implement `audio/normalize.go` — `NormalizeAudio(inputPath string, targetLUFS float64) (string, float64, float64, error)`
    - Use FFmpeg `loudnorm` filter with two-pass approach; capture before/after LUFS from FFmpeg JSON output
    - _Requirements: 3.1, 3.2, 3.3_

  - [x] 7.3 Implement `audio/export.go` — `ExportMP3(inputPath string, bitrate int, outputDir string, metadata SermonMetadata) (string, error)`
    - Build FFmpeg command with `-b:a <bitrate>k`; write to `outputDir/<filename>` derived from `FormatFilename`
    - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [x] 8. Checkpoint - Ensure all tests pass

- [x] 9. Implement pipeline orchestration
  - [x] 9.1 Implement `pipeline/pipeline.go` with `PipelineState`, `PipelineOptions`, `StepResult`, and `Run`
    - Execute steps in order: detect → trim → normalize → export
    - Respect `SkipSteps` and `DryRun` options; stop and report on any step failure
    - In dry-run mode, prefix every output line with `[DRY RUN]`
    - Print step status messages on each completion; print final summary with MP3 path
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 8.1, 8.2_

- [x] 10. Wire CLI flags and pipeline in `cmd/root.go`
  - [x] 10.1 Define all Cobra flags: `--file`, `--date`, `--title`, `--preacher`, `--season`, `--readings`, `--skip`, `--dry-run`, `--config`, `--loudness`, `--bitrate`, `--output-dir`
    - Parse `--skip` as comma-separated step names into `[]StepName`
    - Call `config.LoadConfig`, `metadata.CollectMetadata`, display formatted description for confirmation, then `pipeline.Run`
    - _Requirements: 1.1, 5.1, 6.1, 6.2, 7.1, 7.2, 8.1_

- [x] 11. Final checkpoint - Ensure all tests pass

## Notes

- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Config file must be created with `0600` permissions
- Property tests use `pgregory.net/rapid` with minimum 100 iterations
