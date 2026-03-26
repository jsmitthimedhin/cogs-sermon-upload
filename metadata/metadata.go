// Package metadata handles sermon metadata collection, validation, and formatting.
package metadata

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// SermonMetadata holds all descriptive fields for a sermon episode.
type SermonMetadata struct {
	Date     string // YYYY-MM-DD
	Title    string
	Preacher string
	Season   string
	Readings string
}

// ValidateDate checks that the date string is a valid YYYY-MM-DD calendar date.
// It rejects strings that don't match the layout or represent impossible dates
// (e.g., month 13, February 30).
func ValidateDate(date string) error {
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date %q: expected format YYYY-MM-DD (e.g. 2025-01-12)", date)
	}
	return nil
}

// FormatDescription produces a human-readable description string from metadata,
// containing date, title, preacher name, liturgical season, and readings.
func FormatDescription(m *SermonMetadata) string {
	return fmt.Sprintf("Date: %s\nTitle: %s\nPreacher: %s\nSeason: %s\nReadings: %s",
		m.Date, m.Title, m.Preacher, m.Season, m.Readings)
}

// slugRe matches any character that is not alphanumeric or a hyphen.
var slugRe = regexp.MustCompile(`[^a-z0-9-]+`)

// slugify lowercases s, replaces spaces with hyphens, and removes all other
// characters that are not alphanumeric or hyphens.
func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = slugRe.ReplaceAllString(s, "")
	return s
}

// FormatFilename produces a filename like "2025-01-12-sermon-title.mp3"
// derived from the metadata date and slugified title.
func FormatFilename(m *SermonMetadata) string {
	return fmt.Sprintf("%s-%s.mp3", m.Date, slugify(m.Title))
}

// CollectMetadata gathers metadata from the provided flags struct, prompting
// interactively on os.Stdin for any field that is empty.
// Returns an error if date validation fails or if a prompt cannot be read.
func CollectMetadata(flags SermonMetadata) (*SermonMetadata, error) {
	m := flags
	scanner := bufio.NewScanner(os.Stdin)

	if m.Date == "" {
		val, err := prompt(scanner, "Sermon date (YYYY-MM-DD): ")
		if err != nil {
			return nil, fmt.Errorf("reading date: %w", err)
		}
		m.Date = val
	}

	if err := ValidateDate(m.Date); err != nil {
		return nil, err
	}

	if m.Title == "" {
		val, err := prompt(scanner, "Sermon title: ")
		if err != nil {
			return nil, fmt.Errorf("reading title: %w", err)
		}
		m.Title = val
	}

	if m.Preacher == "" {
		val, err := prompt(scanner, "Preacher name: ")
		if err != nil {
			return nil, fmt.Errorf("reading preacher: %w", err)
		}
		m.Preacher = val
	}

	if m.Season == "" {
		val, err := prompt(scanner, "Liturgical season: ")
		if err != nil {
			return nil, fmt.Errorf("reading season: %w", err)
		}
		m.Season = val
	}

	if m.Readings == "" {
		val, err := prompt(scanner, "Scripture readings: ")
		if err != nil {
			return nil, fmt.Errorf("reading readings: %w", err)
		}
		m.Readings = val
	}

	return &m, nil
}

// prompt writes the given message to stdout and reads a trimmed line from the scanner.
func prompt(scanner *bufio.Scanner, message string) (string, error) {
	fmt.Print(message)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", fmt.Errorf("unexpected end of input")
	}
	return strings.TrimSpace(scanner.Text()), nil
}
