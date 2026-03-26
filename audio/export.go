package audio

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"

	"cogs-sermon-upload/metadata"
)

// CheckFFmpeg verifies that FFmpeg is available in PATH.
// Returns a descriptive error with installation instructions if not found.
func CheckFFmpeg() error {
	_, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg not found in PATH: please install FFmpeg (https://ffmpeg.org/download.html) and ensure it is available on your system PATH")
	}
	return nil
}

// ExportMP3 uses FFmpeg to encode audio as MP3 at the specified bitrate.
// Writes the output file to outputDir with a filename derived from the sermon metadata.
// Returns the path to the exported MP3 file, or an error (including FFmpeg stderr) on failure.
func ExportMP3(inputPath string, bitrate int, outputDir string, meta metadata.SermonMetadata) (string, error) {
	outputPath := filepath.Join(outputDir, metadata.FormatFilename(&meta))

	var stderr bytes.Buffer
	cmd := exec.Command("ffmpeg",
		"-y",
		"-i", inputPath,
		"-b:a", fmt.Sprintf("%dk", bitrate),
		"-vn",
		outputPath,
	)
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ffmpeg MP3 export failed: %w\nffmpeg output:\n%s", err, stderr.String())
	}

	return outputPath, nil
}
