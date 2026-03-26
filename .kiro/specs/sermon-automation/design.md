# Design Document: Sermon Automation CLI

## Overview

`cogs-sermon-upload` is a Go CLI tool that automates the weekly sermon processing pipeline for a church. It takes a raw audio recording from a USB drive and performs the following steps in sequence:

1. Detects sermon boundaries using speech-to-text recognition
2. Trims the audio to the detected boundaries
3. Normalizes volume to podcast-standard loudness (-16 LUFS)
4. Exports the result as MP3

The tool is configured via a YAML file storing speech recognition phrases and output settings. It supports `--skip` to omit specific steps and `--dry-run` to preview actions.

### Key Design Decisions

- **FFmpeg as external dependency**: Audio trimming, normalization, and MP3 encoding all delegate to FFmpeg via `os/exec`. This avoids pulling in large CGo audio libraries and leverages a battle-tested tool.
- **Vosk for speech recognition**: Vosk provides offline, local speech-to-text with a Go binding (`github.com/alphacep/vosk-api/go`). This avoids cloud API costs and latency for a task that runs weekly on a single file. A small English model (~50MB) is sufficient for detecting known phrases.
- **Sequential pipeline with early exit**: Steps execute in order. If any step fails, the pipeline stops and reports which steps completed and which remain. This is simpler than partial recovery and matches the user's mental model.
- **Cobra for CLI framework**: Standard Go CLI framework providing flag parsing, subcommands (if needed later), and help generation.

## Architecture

The tool follows a pipeline architecture where each stage transforms or acts on the output of the previous stage.

```mermaid
flowchart TD
    A[CLI Entry Point] --> B[Load Config]
    B --> C[Validate Input File]
    C --> D[Collect Sermon Metadata]
    D --> E[Speech Recognition & Boundary Detection]
    E --> F[Audio Trimming via FFmpeg]
    F --> G[Volume Normalization via FFmpeg]
    G --> H[MP3 Export via FFmpeg]
    H --> M[Print Summary]
```

### Package Structure

```
cogs-sermon-upload/
├── main.go                  # Entry point, Cobra root command
├── cmd/
│   └── root.go              # CLI flag definitions, pipeline orchestration
├── config/
│   └── config.go            # YAML config loading, validation, template generation
├── audio/
│   ├── detect.go            # Speech recognition, boundary detection (Vosk)
│   ├── trim.go              # FFmpeg-based trimming
│   ├── normalize.go         # FFmpeg-based loudness normalization
│   └── export.go            # FFmpeg-based MP3 encoding
├── metadata/
│   └── metadata.go          # Sermon metadata collection, formatting, validation
├── pipeline/
│   └── pipeline.go          # Step orchestration, skip/dry-run logic
└── go.mod
```

## Components and Interfaces

### CLI Entry Point (`cmd/root.go`)

Defines all CLI flags and wires the pipeline together.

```go
// Flags
// --file string        Path to raw audio file (required)
// --date string        Sermon date in YYYY-MM-DD format
// --title string       Sermon title
// --preacher string    Preacher name
// --season string      Liturgical season
// --readings string    Scripture readings
// --skip string        Comma-separated steps to skip (e.g. detect,trim)
// --dry-run bool       Preview mode
// --config string      Path to config file (default: ~/.cogs-sermon-upload/config.yaml)
// --loudness float     Target loudness in LUFS (default: -16)
// --bitrate int        MP3 bitrate in kbps (default: 128)
// --output-dir string  Output directory for MP3 (default: current directory)
```

### Config (`config/config.go`)

```go
type Config struct {
    Audio    AudioConfig    `yaml:"audio"`
    Output   OutputConfig   `yaml:"output"`
}

type AudioConfig struct {
    StartPhrases []string `yaml:"start_phrases"`
    EndPhrases   []string `yaml:"end_phrases"`
}

type OutputConfig struct {
    Directory      string  `yaml:"directory"`
    LoudnessTarget float64 `yaml:"loudness_target"`
    Bitrate        int     `yaml:"bitrate"`
}

// LoadConfig reads and validates the YAML config file.
func LoadConfig(path string) (*Config, error)

// CreateTemplate writes a template config file with default values.
func CreateTemplate(path string) error
```

### Audio Detection (`audio/detect.go`)

```go
type BoundaryResult struct {
    StartTime     time.Duration
    EndTime       time.Duration
    StartPhrase   string
    EndPhrase     string // empty if end-of-file was used
    UsedFileEnd   bool
    Duration      time.Duration
}

// DetectBoundaries uses Vosk speech recognition to find sermon start/end phrases.
// Returns an error if no start phrase is found.
// Falls back to end-of-file if no end phrase is detected.
func DetectBoundaries(audioPath string, startPhrases, endPhrases []string) (*BoundaryResult, error)
```

### Audio Processing (`audio/trim.go`, `audio/normalize.go`, `audio/export.go`)

```go
// TrimAudio uses FFmpeg to extract audio between start and end times.
// Writes trimmed audio to a temp file and returns its path.
func TrimAudio(inputPath string, start, end time.Duration) (trimmedPath string, err error)

// NormalizeAudio uses FFmpeg loudnorm filter to normalize to target LUFS.
// Returns the path to the normalized file and before/after loudness measurements.
func NormalizeAudio(inputPath string, targetLUFS float64) (normalizedPath string, beforeLUFS float64, afterLUFS float64, err error)

// ExportMP3 uses FFmpeg to encode audio as MP3 at the specified bitrate.
// Writes to outputDir with filename derived from metadata.
func ExportMP3(inputPath string, bitrate int, outputDir string, metadata SermonMetadata) (mp3Path string, err error)

// CheckFFmpeg verifies that FFmpeg is available in PATH.
func CheckFFmpeg() error
```

### Metadata (`metadata/metadata.go`)

```go
type SermonMetadata struct {
    Date     string // YYYY-MM-DD
    Title    string
    Preacher string
    Season   string
    Readings string
}

// CollectMetadata gathers metadata from CLI flags, prompting interactively for missing fields.
func CollectMetadata(flags SermonMetadata) (*SermonMetadata, error)

// ValidateDate checks that the date string is valid YYYY-MM-DD format.
func ValidateDate(date string) error

// FormatDescription produces a formatted description string from metadata.
func FormatDescription(m *SermonMetadata) string

// FormatFilename produces a filename like "2025-01-12-sermon-title.mp3".
func FormatFilename(m *SermonMetadata) string
```

### Pipeline Orchestration (`pipeline/pipeline.go`)

```go
type StepName string

const (
    StepDetect    StepName = "detect"
    StepTrim      StepName = "trim"
    StepNormalize StepName = "normalize"
    StepExport    StepName = "export"
)

type StepResult struct {
    Name      StepName
    Completed bool
    Output    string // file path produced
    Error     error
}

type PipelineOptions struct {
    SkipSteps []StepName
    DryRun    bool
}

// Run executes the full pipeline in order, respecting skip and dry-run options.
// Returns results for each step attempted.
func Run(audioPath string, config *Config, metadata *SermonMetadata, opts PipelineOptions, transcriber Transcriber) ([]StepResult, error)

// ShouldSkip checks if a step should be skipped based on options.
func (opts PipelineOptions) ShouldSkip(step StepName) bool
```


## Data Models

### Config File Schema (`config.yaml`)

```yaml
audio:
  start_phrases:
    - "Let's pray"
    - "Let us pray"
  end_phrases:
    - "Let us confess our faith in the words of the Nicene creed"

output:
  directory: "."
  loudness_target: -16.0
  bitrate: 128
```

### Sermon Metadata

| Field    | Type   | Source          | Validation                  |
|----------|--------|-----------------|-----------------------------|
| Date     | string | `--date` / prompt | Must match `YYYY-MM-DD`   |
| Title    | string | `--title` / prompt | Non-empty                 |
| Preacher | string | `--preacher` / prompt | Non-empty              |
| Season   | string | `--season` / prompt | Non-empty               |
| Readings | string | `--readings` / prompt | Non-empty              |

### Pipeline State

The pipeline passes state between steps using a context struct:

```go
type PipelineState struct {
    RawAudioPath    string
    TrimmedPath     string
    NormalizedPath  string
    MP3Path         string
    BoundaryResult  *BoundaryResult
    Metadata        *SermonMetadata
    Config          *Config
    Options         PipelineOptions
    Results         []StepResult
}
```

### Supported Audio Formats

| Extension | MIME Type       |
|-----------|-----------------|
| `.wav`    | `audio/wav`     |
| `.aiff`   | `audio/aiff`    |
| `.flac`   | `audio/flac`    |
| `.mp3`    | `audio/mpeg`    |

File format validation is done by checking the file extension (case-insensitive).


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Audio Format Validation Accepts Supported and Rejects Unsupported Formats

*For any* file path string, the format validator should accept it if and only if its extension (case-insensitive) is one of `.wav`, `.aiff`, `.flac`, or `.mp3`, and reject all other extensions with an error message that lists the supported formats.

**Validates: Requirements 1.1, 1.3**

---

### Property 2: Boundary Detection Correctly Identifies Start and End Phrases

*For any* transcript with word-level timestamps and any non-empty list of start phrases and end phrases, the boundary detector should return the timestamp of the first occurrence of any start phrase as the start time, and the timestamp of the first occurrence of any end phrase (after the start) as the end time.

**Validates: Requirements 2.2, 2.3**

---

### Property 3: Missing Start Phrase Produces an Error

*For any* transcript that contains none of the configured start phrases, the boundary detector should return an error (not a result).

**Validates: Requirements 2.4**

---

### Property 4: Missing End Phrase Falls Back to File End

*For any* transcript that contains a start phrase but no end phrase, the boundary detector should return a result where `UsedFileEnd` is true and the end time equals the total audio duration, and should produce a warning message.

**Validates: Requirements 2.5**

---

### Property 5: Boundary Report Contains All Required Fields

*For any* `BoundaryResult`, the formatted report string should contain the start time, end time, duration, matched start phrase, and matched end phrase (or a fallback indicator if end-of-file was used).

**Validates: Requirements 2.6, 2.7**

---

### Property 6: Custom Config Phrases Override Defaults

*For any* non-empty list of custom start phrases and end phrases stored in the config, the boundary detector should be invoked with those custom phrases rather than the built-in defaults.

**Validates: Requirements 2a.3**

---

### Property 7: Normalization Command Uses Correct LUFS Target

*For any* target LUFS value (default -16 or custom), the FFmpeg command constructed for loudness normalization should include that exact LUFS value in its arguments.

**Validates: Requirements 3.1, 3.2**

---

### Property 8: Normalization Report Contains Before and After Loudness

*For any* pair of before/after LUFS measurements, the normalization report string should contain both values.

**Validates: Requirements 3.3**

---

### Property 9: MP3 Export Command Uses Correct Bitrate and Output Path

*For any* bitrate value and output directory, the FFmpeg command for MP3 encoding should include that bitrate in its arguments, and the output file path should be within the specified output directory.

**Validates: Requirements 4.1, 4.2, 4.3**

---

### Property 10: Output Filename Matches Metadata Pattern

*For any* valid `SermonMetadata`, the generated filename should match the pattern `YYYY-MM-DD-<slugified-title>.mp3` where the date and title are derived from the metadata.

**Validates: Requirements 4.4**

---

### Property 11: Date Validation Accepts Valid and Rejects Invalid Dates

*For any* string, the date validator should accept it if and only if it matches the `YYYY-MM-DD` format and represents a valid calendar date (e.g., rejects `2025-13-01`, `2025-02-30`, `not-a-date`).

**Validates: Requirements 5.3**

---

### Property 12: Formatted Description Contains All Metadata Fields

*For any* `SermonMetadata`, the formatted description string should contain the date, title, preacher name, liturgical season, and readings.

**Validates: Requirements 5.4**

---

### Property 13: Config Round-Trip Serialization

*For any* valid `Config` struct, serializing it to YAML and deserializing it back should produce a struct equal to the original.

**Validates: Requirements 6.3, 2a.1**

---

### Property 14: Pipeline Executes Steps in Defined Order

*For any* pipeline run, the steps that execute should appear in the order: detect → trim → normalize → export, with skipped steps absent from the execution sequence but not disrupting the order of remaining steps.

**Validates: Requirements 7.1, 7.2**

---

### Property 15: Pipeline Stops and Reports on Step Failure

*For any* step that returns an error, the pipeline should stop at that step, and the returned results should correctly mark all prior steps as completed and all subsequent steps as not attempted.

**Validates: Requirements 7.4**

---

### Property 16: Pipeline Summary Contains MP3 Path

*For any* successful pipeline run, the summary output should contain the MP3 file path.

**Validates: Requirements 7.5**

---

### Property 17: Dry Run Output Lines Are Prefixed

*For any* output line produced during a dry-run pipeline execution, the line should begin with the prefix `[DRY RUN]`.

**Validates: Requirements 8.1, 8.2**


## Error Handling

### Error Categories

| Category | Examples | Behavior |
|----------|----------|----------|
| Input Validation | Missing file, unsupported format, invalid date | Exit immediately with descriptive error message |
| Missing Dependency | FFmpeg not in PATH | Exit with installation instructions |
| Config Errors | Missing config file | Exit with instructions to review config; on first run, generate template |
| Speech Recognition | No start phrase found | Exit with error indicating start phrase not detected |
| Speech Recognition | No end phrase found | Warn and fall back to end-of-file |
| Audio Processing | FFmpeg command failure | Exit with FFmpeg stderr output for debugging |
| Pipeline Failure | Any step fails | Stop pipeline, report completed steps and remaining steps |

### Security Considerations

- Config file permissions should be validated as user-read-only (`0600`) on creation
- The template config file is created with `0600` permissions

## Testing Strategy

### Dual Testing Approach

This project uses both unit tests and property-based tests for comprehensive coverage:

- **Unit tests**: Verify specific examples, edge cases, integration points, and error conditions
- **Property-based tests**: Verify universal properties across randomly generated inputs

Both are complementary. Unit tests catch concrete bugs with known inputs. Property tests verify general correctness across the input space.

### Property-Based Testing Library

**Library**: [`pgregory.net/rapid`](https://github.com/flyingmutant/rapid) — a Go property-based testing library with integrated shrinking.

**Configuration**:
- Minimum 100 iterations per property test
- Each property test must be tagged with a comment referencing the design property
- Tag format: `// Feature: sermon-automation, Property {number}: {property_text}`
- Each correctness property is implemented by a single property-based test function

### Test Organization

```
cogs-sermon-upload/
├── audio/
│   ├── detect_test.go       # Properties 2, 3, 4, 5, 6
│   ├── trim_test.go         # (integration, requires FFmpeg)
│   ├── normalize_test.go    # Properties 7, 8
│   └── export_test.go       # Properties 9, 10
├── config/
│   └── config_test.go       # Property 13
├── metadata/
│   └── metadata_test.go     # Properties 11, 12
├── pipeline/
│   └── pipeline_test.go     # Properties 14, 15, 16, 17
└── cmd/
    └── root_test.go         # Property 1 (format validation)
```

### Property Test Coverage Map

| Property | Test File | What It Validates |
|----------|-----------|-------------------|
| 1  | `cmd/root_test.go` | Audio format validation |
| 2  | `audio/detect_test.go` | Boundary phrase detection |
| 3  | `audio/detect_test.go` | Missing start phrase error |
| 4  | `audio/detect_test.go` | End-of-file fallback |
| 5  | `audio/detect_test.go` | Boundary report completeness |
| 6  | `audio/detect_test.go` | Custom phrase override |
| 7  | `audio/normalize_test.go` | LUFS target in FFmpeg command |
| 8  | `audio/normalize_test.go` | Before/after loudness report |
| 9  | `audio/export_test.go` | Bitrate and output path in FFmpeg command |
| 10 | `audio/export_test.go` | Filename pattern from metadata |
| 11 | `metadata/metadata_test.go` | Date validation |
| 12 | `metadata/metadata_test.go` | Description contains all fields |
| 13 | `config/config_test.go` | Config YAML round-trip |
| 14 | `pipeline/pipeline_test.go` | Step execution order |
| 15 | `pipeline/pipeline_test.go` | Failure stops pipeline |
| 16 | `pipeline/pipeline_test.go` | Summary contains MP3 path |
| 17 | `pipeline/pipeline_test.go` | Dry run output prefix |

### Unit Test Focus Areas

Unit tests (non-property) should cover:
- FFmpeg not found error message (Requirement 4.5)
- Default phrase fallback when config has no custom phrases (Requirement 2a.2)
- Template config file creation on first run (Requirement 6.4)
- Default config path resolution (Requirement 6.1)
- Custom config path via `--config` flag (Requirement 6.2)
- Interactive metadata prompting (Requirement 5.2)

