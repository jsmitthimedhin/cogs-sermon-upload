//go:build cgo

// Package audio provides speech recognition and audio processing utilities.
package audio

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	vosk "github.com/alphacep/vosk-api/go"
)

const (
	// voskSampleRate is the sample rate expected by the Vosk recognizer.
	voskSampleRate = 16000
	// voskReadBufSize is the buffer size for reading audio data.
	voskReadBufSize = 4096
)

// VoskTranscriber implements Transcriber using the Vosk speech-to-text engine.
type VoskTranscriber struct {
	// ModelPath is the path to the Vosk model directory.
	ModelPath string
}

// voskResult represents the JSON structure returned by Vosk for a final result.
type voskResult struct {
	Result []voskWord `json:"result"`
	Text   string     `json:"text"`
}

// voskWord represents a single word with timing from Vosk output.
type voskWord struct {
	Conf  float64 `json:"conf"`
	End   float64 `json:"end"`
	Start float64 `json:"start"`
	Word  string  `json:"word"`
}

// Transcribe converts the audio file to 16kHz mono WAV via FFmpeg, then runs
// Vosk recognition to produce word-level timestamps.
func (v *VoskTranscriber) Transcribe(audioPath string) ([]TranscriptWord, time.Duration, error) {
	// Convert to 16kHz mono WAV in a temp file for Vosk.
	tmpFile, err := os.CreateTemp("", "vosk-input-*.wav")
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	cmd := exec.Command("ffmpeg", "-y", "-i", audioPath,
		"-ar", fmt.Sprintf("%d", voskSampleRate),
		"-ac", "1", "-f", "wav", tmpPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, 0, fmt.Errorf("ffmpeg conversion failed: %s: %w", string(out), err)
	}

	model, err := vosk.NewModel(v.ModelPath)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to load Vosk model at %s: %w", v.ModelPath, err)
	}
	defer model.Free()

	rec, err := vosk.NewRecognizer(model, voskSampleRate)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create Vosk recognizer: %w", err)
	}
	defer rec.Free()
	rec.SetWords(1) // Enable word-level timestamps.

	f, err := os.Open(tmpPath)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to open converted audio: %w", err)
	}
	defer f.Close()

	// Skip WAV header (44 bytes).
	if _, err := f.Seek(44, io.SeekStart); err != nil {
		return nil, 0, fmt.Errorf("failed to skip WAV header: %w", err)
	}

	buf := make([]byte, voskReadBufSize)
	var allWords []TranscriptWord

	for {
		n, err := f.Read(buf)
		if n > 0 {
			if rec.AcceptWaveform(buf[:n]) != 0 {
				words, parseErr := parseVoskResult(rec.Result())
				if parseErr != nil {
					return nil, 0, parseErr
				}
				allWords = append(allWords, words...)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("error reading audio data: %w", err)
		}
	}

	// Get the final partial result.
	words, err := parseVoskResult(rec.FinalResult())
	if err != nil {
		return nil, 0, err
	}
	allWords = append(allWords, words...)

	// Calculate total duration from file size: (fileSize - 44) / (sampleRate * 2).
	fi, err := f.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to stat audio file: %w", err)
	}
	dataBytes := fi.Size() - 44
	totalDuration := time.Duration(float64(dataBytes) / float64(voskSampleRate*2) * float64(time.Second))

	return allWords, totalDuration, nil
}

// parseVoskResult parses a Vosk JSON result string into TranscriptWords.
func parseVoskResult(jsonStr string) ([]TranscriptWord, error) {
	var result voskResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse Vosk result: %w", err)
	}

	words := make([]TranscriptWord, 0, len(result.Result))
	for _, w := range result.Result {
		words = append(words, TranscriptWord{
			Word:  w.Word,
			Start: time.Duration(w.Start * float64(time.Second)),
			End:   time.Duration(w.End * float64(time.Second)),
		})
	}
	return words, nil
}
