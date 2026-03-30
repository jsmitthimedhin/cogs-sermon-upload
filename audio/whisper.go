package audio

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// WhisperTranscriber implements Transcriber by shelling out to the OpenAI
// Whisper CLI (pip install openai-whisper). It produces word-level timestamps
// via the --word_timestamps flag and reads the JSON output.
type WhisperTranscriber struct {
	// Model is the Whisper model size (tiny, base, small, medium, large).
	// Defaults to "base" if empty.
	Model string
	// DumpTranscript, if non-empty, writes the full word-level transcript
	// to this file path for debugging phrase detection issues.
	DumpTranscript string
}

// whisperSegment represents a segment from Whisper's JSON output.
type whisperSegment struct {
	Start float64       `json:"start"`
	End   float64       `json:"end"`
	Text  string        `json:"text"`
	Words []whisperWord `json:"words"`
}

// whisperWord represents a word with timing from Whisper's JSON output.
type whisperWord struct {
	Word  string  `json:"word"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// whisperResult is the top-level JSON structure from Whisper output.
type whisperResult struct {
	Segments []whisperSegment `json:"segments"`
}

// CheckWhisper verifies that the whisper CLI is available in PATH.
func CheckWhisper() error {
	_, err := exec.LookPath("whisper")
	if err != nil {
		return fmt.Errorf("whisper CLI not found in PATH: install with 'pip install openai-whisper'")
	}
	return nil
}

// Transcribe runs the whisper CLI on the audio file and parses word-level
// timestamps from the JSON output.
func (w *WhisperTranscriber) Transcribe(audioPath string) ([]TranscriptWord, time.Duration, error) {
	if err := CheckWhisper(); err != nil {
		return nil, 0, err
	}

	model := w.Model
	if model == "" {
		model = "base"
	}

	// Create a temp directory for whisper output files.
	tmpDir, err := os.MkdirTemp("", "whisper-out-*")
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run whisper with word-level timestamps and JSON output.
	cmd := exec.Command("whisper",
		audioPath,
		"--model", model,
		"--output_format", "json",
		"--word_timestamps", "True",
		"--output_dir", tmpDir,
		"--language", "en",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, 0, fmt.Errorf("whisper failed: %w\noutput: %s", err, string(output))
	}

	// Find the JSON output file. Whisper names it based on the input filename.
	baseName := filepath.Base(audioPath)
	ext := filepath.Ext(baseName)
	jsonName := baseName[:len(baseName)-len(ext)] + ".json"
	jsonPath := filepath.Join(tmpDir, jsonName)

	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to read whisper output at %s: %w", jsonPath, err)
	}

	var result whisperResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, 0, fmt.Errorf("failed to parse whisper JSON: %w", err)
	}

	// Extract words with timestamps.
	var words []TranscriptWord
	var maxEnd float64

	for _, seg := range result.Segments {
		if seg.End > maxEnd {
			maxEnd = seg.End
		}
		for _, w := range seg.Words {
			words = append(words, TranscriptWord{
				Word:  trimPunctuation(w.Word),
				Start: time.Duration(w.Start * float64(time.Second)),
				End:   time.Duration(w.End * float64(time.Second)),
			})
			if w.End > maxEnd {
				maxEnd = w.End
			}
		}
	}

	totalDuration := time.Duration(maxEnd * float64(time.Second))

	// Dump transcript to file if requested.
	if w.DumpTranscript != "" {
		if err := writeTranscriptDump(w.DumpTranscript, words); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to write transcript dump: %v\n", err)
		} else {
			fmt.Printf("Transcript saved to %s\n", w.DumpTranscript)
		}
	}

	return words, totalDuration, nil
}

// trimPunctuation removes leading/trailing whitespace and common punctuation
// from a word to improve phrase matching.
func trimPunctuation(s string) string {
	// Whisper often prepends a space to words.
	result := []byte(s)
	// Trim spaces.
	start := 0
	for start < len(result) && (result[start] == ' ' || result[start] == '\t') {
		start++
	}
	end := len(result)
	for end > start && (result[end-1] == ' ' || result[end-1] == '\t') {
		end--
	}
	result = result[start:end]

	// Trim trailing punctuation that would interfere with phrase matching.
	for len(result) > 0 {
		last := result[len(result)-1]
		if last == '.' || last == ',' || last == '!' || last == '?' || last == ';' || last == ':' || last == '"' || last == '\'' {
			result = result[:len(result)-1]
		} else {
			break
		}
	}
	// Trim leading punctuation.
	for len(result) > 0 {
		first := result[0]
		if first == '"' || first == '\'' {
			result = result[1:]
		} else {
			break
		}
	}

	return string(result)
}

// writeTranscriptDump writes the full word-level transcript to a text file.
// Each line shows the timestamp and the word as seen by the phrase matcher.
func writeTranscriptDump(path string, words []TranscriptWord) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	for _, w := range words {
		fmt.Fprintf(f, "[%s - %s] %s\n", w.Start, w.End, w.Word)
	}
	return nil
}
