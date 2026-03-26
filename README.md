# cogs-sermon-upload

Ben's note: Just playing around with Kiro during an innovation sprint. 

A Go CLI tool that automates weekly sermon audio processing. It detects sermon boundaries using speech recognition, trims the audio, normalizes volume, and exports to MP3.

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [FFmpeg](https://ffmpeg.org/download.html) installed and available in your PATH

## Running

You can run the tool two ways:

```bash
# Option 1: Run directly (no build step)
go run . --file sermon.wav --date 2025-03-23 --title "The Good Shepherd" ...

# Option 2: Build a binary first, then run it
go build -o cogs-sermon-upload .
./cogs-sermon-upload --file sermon.wav --date 2025-03-23 --title "The Good Shepherd" ...
```

Option 1 is easiest for weekly use. Option 2 is better if you want to put the binary somewhere on your PATH so you can call it from anywhere.

## Configuration

On first run, the tool creates a config file at `~/.cogs-sermon-upload/config.yaml` with defaults:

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

You can customize the start/end phrases if your liturgy differs, and change the output directory, loudness target (LUFS), or MP3 bitrate.

Use `--config /path/to/config.yaml` to point to a different config file.

## Usage

### Full pipeline

```bash
go run . \
  --file /Volumes/USB/sermon-recording.wav \
  --date 2025-03-23 \
  --title "The Good Shepherd" \
  --preacher "Fr. Smith" \
  --season "Lent" \
  --readings "John 10:1-18"
```

This will:
1. Transcribe the audio and detect where "Let's pray" and the Nicene creed are spoken
2. Trim the audio to those boundaries
3. Normalize volume to -16 LUFS
4. Export as `2025-03-23-the-good-shepherd.mp3`

### Interactive mode

If you omit metadata flags, the tool prompts you:

```bash
go run . --file /Volumes/USB/sermon.wav
```

### Dry run

Preview what would happen without processing:

```bash
go run . --file sermon.wav --dry-run
```

### Skip steps

Skip specific steps (detect, trim, normalize, export):

```bash
go run . --file sermon.wav --skip detect,trim
```

### Custom output settings

```bash
go run . \
  --file sermon.wav \
  --loudness -14.0 \
  --bitrate 192 \
  --output-dir ./output
```

## All flags

| Flag | Default | Description |
|------|---------|-------------|
| `--file` | (required) | Path to raw audio file |
| `--date` | (prompted) | Sermon date (YYYY-MM-DD) |
| `--title` | (prompted) | Sermon title |
| `--preacher` | (prompted) | Preacher name |
| `--season` | (prompted) | Liturgical season |
| `--readings` | (prompted) | Scripture readings |
| `--skip` | | Comma-separated steps to skip |
| `--dry-run` | false | Preview mode |
| `--config` | ~/.cogs-sermon-upload/config.yaml | Config file path |
| `--loudness` | -16.0 | Target loudness in LUFS |
| `--bitrate` | 128 | MP3 bitrate in kbps |
| `--output-dir` | . | Output directory for MP3 |

## Speech recognition

The boundary detection currently requires a `Transcriber` implementation. The codebase includes a `Transcriber` interface in `audio/detect.go` — a Vosk-based implementation can be added when the native library is installed. Without it, the detect step will return an error with instructions.

## Supported audio formats

`.wav`, `.aiff`, `.flac`, `.mp3`
