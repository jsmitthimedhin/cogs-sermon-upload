package audio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// loudnormStats holds the measured loudness parameters from FFmpeg's first pass.
type loudnormStats struct {
	InputI            string `json:"input_i"`
	InputTP           string `json:"input_tp"`
	InputLRA          string `json:"input_lra"`
	InputThresh       string `json:"input_thresh"`
	OutputI           string `json:"output_i"`
	OutputTP          string `json:"output_tp"`
	OutputLRA         string `json:"output_lra"`
	OutputThresh      string `json:"output_thresh"`
	NormalizationType string `json:"normalization_type"`
	TargetOffset      string `json:"target_offset"`
}

// parseLoudnormJSON extracts and unmarshals the loudnorm JSON block from FFmpeg stderr.
// FFmpeg prints the JSON between lines containing "[Parsed_loudnorm_0 @" markers.
func parseLoudnormJSON(stderr string) (*loudnormStats, error) {
	// Find the opening brace of the JSON block that follows the loudnorm header.
	start := strings.Index(stderr, "{")
	if start == -1 {
		return nil, fmt.Errorf("no JSON block found in FFmpeg loudnorm output")
	}
	end := strings.LastIndex(stderr, "}")
	if end == -1 || end < start {
		return nil, fmt.Errorf("malformed JSON block in FFmpeg loudnorm output")
	}

	raw := stderr[start : end+1]
	var stats loudnormStats
	if err := json.Unmarshal([]byte(raw), &stats); err != nil {
		return nil, fmt.Errorf("failed to parse loudnorm JSON: %w", err)
	}
	return &stats, nil
}

// NormalizeAudio uses FFmpeg's loudnorm filter with a two-pass approach to normalize
// the input audio to the specified target LUFS level.
//
// Pass 1: Analyzes the file and captures measured loudness statistics from FFmpeg's JSON output.
// Pass 2: Applies linear normalization using the measured parameters.
//
// Returns the path to the normalized WAV file (caller is responsible for removal),
// the measured input LUFS (before), and the measured output LUFS (after).
func NormalizeAudio(inputPath string, targetLUFS float64) (normalizedPath string, beforeLUFS float64, afterLUFS float64, err error) {
	// --- Pass 1: measure loudness ---
	pass1Filter := fmt.Sprintf("loudnorm=I=%.1f:TP=-1.5:LRA=11:print_format=json", targetLUFS)

	var pass1Stderr bytes.Buffer
	pass1Cmd := exec.Command("ffmpeg",
		"-y",
		"-i", inputPath,
		"-af", pass1Filter,
		"-f", "null",
		"-",
	)
	pass1Cmd.Stderr = &pass1Stderr

	if runErr := pass1Cmd.Run(); runErr != nil {
		return "", 0, 0, fmt.Errorf("ffmpeg loudnorm pass 1 failed: %w\nstderr: %s", runErr, pass1Stderr.String())
	}

	stats, err := parseLoudnormJSON(pass1Stderr.String())
	if err != nil {
		return "", 0, 0, fmt.Errorf("failed to read loudnorm measurements: %w", err)
	}

	// Parse the before LUFS from the measured input_i field.
	var measuredI, measuredLRA, measuredTP, measuredThresh float64
	if _, scanErr := fmt.Sscanf(stats.InputI, "%f", &measuredI); scanErr != nil {
		return "", 0, 0, fmt.Errorf("failed to parse input_i %q: %w", stats.InputI, scanErr)
	}
	if _, scanErr := fmt.Sscanf(stats.InputLRA, "%f", &measuredLRA); scanErr != nil {
		return "", 0, 0, fmt.Errorf("failed to parse input_lra %q: %w", stats.InputLRA, scanErr)
	}
	if _, scanErr := fmt.Sscanf(stats.InputTP, "%f", &measuredTP); scanErr != nil {
		return "", 0, 0, fmt.Errorf("failed to parse input_tp %q: %w", stats.InputTP, scanErr)
	}
	if _, scanErr := fmt.Sscanf(stats.InputThresh, "%f", &measuredThresh); scanErr != nil {
		return "", 0, 0, fmt.Errorf("failed to parse input_thresh %q: %w", stats.InputThresh, scanErr)
	}
	beforeLUFS = measuredI

	// --- Pass 2: apply normalization ---
	tmpFile, err := os.CreateTemp("", "sermon-norm-*.wav")
	if err != nil {
		return "", 0, 0, fmt.Errorf("failed to create temp file for normalized audio: %w", err)
	}
	tmpFile.Close()
	normalizedPath = tmpFile.Name()

	pass2Filter := fmt.Sprintf(
		"loudnorm=I=%.1f:TP=-1.5:LRA=11:measured_I=%.2f:measured_LRA=%.2f:measured_TP=%.2f:measured_thresh=%.2f:linear=true:print_format=json",
		targetLUFS, measuredI, measuredLRA, measuredTP, measuredThresh,
	)

	var pass2Stderr bytes.Buffer
	pass2Cmd := exec.Command("ffmpeg",
		"-y",
		"-i", inputPath,
		"-af", pass2Filter,
		normalizedPath,
	)
	pass2Cmd.Stderr = &pass2Stderr

	if runErr := pass2Cmd.Run(); runErr != nil {
		os.Remove(normalizedPath)
		return "", 0, 0, fmt.Errorf("ffmpeg loudnorm pass 2 failed: %w\nstderr: %s", runErr, pass2Stderr.String())
	}

	// Parse the after LUFS from pass 2's JSON output.
	pass2Stats, err := parseLoudnormJSON(pass2Stderr.String())
	if err != nil {
		// Non-fatal: fall back to the target as the after value.
		afterLUFS = targetLUFS
	} else {
		var outputI float64
		if _, scanErr := fmt.Sscanf(pass2Stats.OutputI, "%f", &outputI); scanErr == nil {
			afterLUFS = outputI
		} else {
			afterLUFS = targetLUFS
		}
	}

	return normalizedPath, beforeLUFS, afterLUFS, nil
}
