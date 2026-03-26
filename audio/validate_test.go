package audio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAudioFile_AcceptsSupportedFormats(t *testing.T) {
	dir := t.TempDir()

	extensions := []string{".wav", ".aiff", ".flac", ".mp3", ".WAV", ".AIFF", ".FLAC", ".MP3", ".Mp3"}
	for _, ext := range extensions {
		path := filepath.Join(dir, "test"+ext)
		if err := os.WriteFile(path, []byte("fake audio"), 0644); err != nil {
			t.Fatalf("failed to create test file: %v", err)
		}
		if err := ValidateAudioFile(path); err != nil {
			t.Errorf("ValidateAudioFile(%q) returned error for supported format: %v", ext, err)
		}
	}
}

func TestValidateAudioFile_RejectsUnsupportedFormats(t *testing.T) {
	dir := t.TempDir()

	extensions := []string{".txt", ".pdf", ".ogg", ".doc", ".py"}
	for _, ext := range extensions {
		path := filepath.Join(dir, "test"+ext)
		if err := os.WriteFile(path, []byte("not audio"), 0644); err != nil {
			t.Fatalf("failed to create test file: %v", err)
		}
		err := ValidateAudioFile(path)
		if err == nil {
			t.Errorf("ValidateAudioFile(%q) expected error for unsupported format, got nil", ext)
		}
		if err != nil && !strings.Contains(err.Error(), "unsupported audio format") {
			t.Errorf("ValidateAudioFile(%q) unexpected error: %v", ext, err)
		}
	}
}

func TestValidateAudioFile_NonExistentFile(t *testing.T) {
	err := ValidateAudioFile("/nonexistent/path/audio.wav")
	if err == nil {
		t.Fatal("expected error for non-existent file, got nil")
	}
	if !strings.Contains(err.Error(), "audio file not found") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestCheckFFmpeg_DoesNotPanic(t *testing.T) {
	// Just verify it doesn't panic. The result depends on whether FFmpeg is installed.
	_ = CheckFFmpeg()
}
