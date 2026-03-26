package audio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// supportedFormats lists the audio file extensions accepted by the CLI.
var supportedFormats = []string{".wav", ".aiff", ".flac", ".mp3"}

// ValidateAudioFile checks that the file at path exists and has a supported
// audio extension. Returns a descriptive error for missing files or unsupported
// formats.
func ValidateAudioFile(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("audio file not found: %s", path)
	} else if err != nil {
		return fmt.Errorf("cannot access audio file %s: %w", path, err)
	}

	ext := strings.ToLower(filepath.Ext(path))
	for _, supported := range supportedFormats {
		if ext == supported {
			return nil
		}
	}

	return fmt.Errorf(
		"unsupported audio format %q for file %s; supported formats: %s",
		ext, path, strings.Join(supportedFormats, ", "),
	)
}
