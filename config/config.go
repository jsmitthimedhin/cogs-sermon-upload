// Package config handles YAML configuration loading, validation, and template generation.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DefaultConfigDir is the directory name under the user's home for config storage.
const DefaultConfigDir = ".cogs-sermon-upload"

// DefaultConfigFile is the config filename.
const DefaultConfigFile = "config.yaml"

// Config holds all application configuration.
type Config struct {
	Audio  AudioConfig  `yaml:"audio"`
	Output OutputConfig `yaml:"output"`
}

// AudioConfig holds speech recognition phrase configuration.
type AudioConfig struct {
	StartPhrases []string `yaml:"start_phrases"`
	EndPhrases   []string `yaml:"end_phrases"`
	WhisperModel string   `yaml:"whisper_model"`
}

// OutputConfig holds output defaults.
type OutputConfig struct {
	Directory      string  `yaml:"directory"`
	LoudnessTarget float64 `yaml:"loudness_target"`
	Bitrate        int     `yaml:"bitrate"`
}

// DefaultConfigPath returns the default config file path: ~/.cogs-sermon-upload/config.yaml
func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("unable to determine home directory: %w", err)
	}
	return filepath.Join(home, DefaultConfigDir, DefaultConfigFile), nil
}

// LoadConfig reads and unmarshals the YAML config file at the given path.
// If the file does not exist, it creates a template and returns an error
// instructing the user to fill in their settings and run again.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if templateErr := CreateTemplate(path); templateErr != nil {
				return nil, fmt.Errorf("config file not found and failed to create template: %w", templateErr)
			}
			return nil, fmt.Errorf("config file created at %s — please fill in your settings and run again", path)
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// templateContent is the YAML template written on first run.
const templateContent = `audio:
  start_phrases:
    - "Let's pray"
    - "Let us pray"
  end_phrases:
    - "Let us confess our faith in the words of the Nicene creed"
  # Whisper model: tiny, base, small, medium, large
  # Larger models are more accurate but slower. "small" is a good balance.
  whisper_model: "small"

output:
  directory: "."
  loudness_target: -16.0
  bitrate: 128
`

// CreateTemplate writes a template config file with placeholder values.
// The file is created with 0600 permissions (user read/write only).
func CreateTemplate(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(templateContent), 0600); err != nil {
		return fmt.Errorf("failed to write config template: %w", err)
	}
	return nil
}
