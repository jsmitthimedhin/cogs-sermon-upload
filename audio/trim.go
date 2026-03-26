package audio

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// formatDuration formats a time.Duration as HH:MM:SS.mmm for FFmpeg arguments.
func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	ms := int(d.Milliseconds()) % 1000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}

// TrimAudio uses FFmpeg to extract audio between start and end times.
// Writes trimmed audio to a temp WAV file and returns its path.
// The caller is responsible for removing the temp file when done.
func TrimAudio(inputPath string, start, end time.Duration) (trimmedPath string, err error) {
	tmpFile, err := os.CreateTemp("", "sermon-trim-*.wav")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file for trimmed audio: %w", err)
	}
	tmpFile.Close()
	trimmedPath = tmpFile.Name()

	args := []string{
		"-y",
		"-i", inputPath,
		"-ss", formatDuration(start),
		"-to", formatDuration(end),
		"-c", "copy",
		trimmedPath,
	}

	var stderr bytes.Buffer
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stderr = &stderr

	if runErr := cmd.Run(); runErr != nil {
		os.Remove(trimmedPath)
		return "", fmt.Errorf("ffmpeg trim failed: %w\nstderr: %s", runErr, stderr.String())
	}

	return trimmedPath, nil
}
