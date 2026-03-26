package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := `audio:
  start_phrases:
    - "Let's pray"
  end_phrases:
    - "Amen"
output:
  directory: "/tmp"
  loudness_target: -18.0
  bitrate: 192
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig returned unexpected error: %v", err)
	}

	if len(cfg.Audio.StartPhrases) != 1 || cfg.Audio.StartPhrases[0] != "Let's pray" {
		t.Errorf("unexpected start_phrases: %v", cfg.Audio.StartPhrases)
	}
	if len(cfg.Audio.EndPhrases) != 1 || cfg.Audio.EndPhrases[0] != "Amen" {
		t.Errorf("unexpected end_phrases: %v", cfg.Audio.EndPhrases)
	}
	if cfg.Output.Directory != "/tmp" {
		t.Errorf("unexpected directory: %q", cfg.Output.Directory)
	}
	if cfg.Output.LoudnessTarget != -18.0 {
		t.Errorf("unexpected loudness_target: %v", cfg.Output.LoudnessTarget)
	}
	if cfg.Output.Bitrate != 192 {
		t.Errorf("unexpected bitrate: %v", cfg.Output.Bitrate)
	}
}

func TestLoadConfig_MissingFile_CreatesTemplate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	_, err := LoadConfig(path)
	if err == nil {
		t.Fatal("expected error when config file is missing, got nil")
	}

	// Should mention the path in the error message.
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error message should contain path %q, got: %v", path, err)
	}

	// Template file should have been created.
	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("template file was not created: %v", statErr)
	}

	// Should have 0600 permissions.
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600 permissions, got %v", info.Mode().Perm())
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	if err := os.WriteFile(path, []byte(":\tinvalid: yaml: [\n"), 0600); err != nil {
		t.Fatalf("failed to write invalid config: %v", err)
	}

	_, err := LoadConfig(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
	if !strings.Contains(err.Error(), "failed to parse config file") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestCreateTemplate_ContentAndPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "config.yaml")

	if err := CreateTemplate(path); err != nil {
		t.Fatalf("CreateTemplate returned error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("template file not found: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600 permissions, got %v", info.Mode().Perm())
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read template: %v", err)
	}
	content := string(data)

	for _, want := range []string{"audio:", "start_phrases:", "end_phrases:", "output:", "loudness_target:", "bitrate:"} {
		if !strings.Contains(content, want) {
			t.Errorf("template missing %q", want)
		}
	}
}

func TestDefaultConfigPath_EndsWithExpectedSuffix(t *testing.T) {
	path, err := DefaultConfigPath()
	if err != nil {
		t.Fatalf("DefaultConfigPath returned error: %v", err)
	}

	want := filepath.Join(".cogs-sermon-upload", "config.yaml")
	if !strings.HasSuffix(path, want) {
		t.Errorf("DefaultConfigPath() = %q, want suffix %q", path, want)
	}
}
