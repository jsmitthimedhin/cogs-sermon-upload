package metadata

import (
	"strings"
	"testing"
)

func TestValidateDate_ValidDates(t *testing.T) {
	valid := []string{
		"2025-01-12",
		"2000-02-29", // leap year
		"1999-12-31",
		"2025-06-15",
	}
	for _, d := range valid {
		if err := ValidateDate(d); err != nil {
			t.Errorf("ValidateDate(%q) returned error: %v", d, err)
		}
	}
}

func TestValidateDate_InvalidDates(t *testing.T) {
	invalid := []string{
		"not-a-date",
		"2025-13-01", // month 13
		"2025-02-30", // Feb 30
		"2025/01/12", // wrong separator
		"01-12-2025", // wrong order
		"",           // empty
		"2025-1-2",   // missing leading zeros
		"2001-02-29", // not a leap year
	}
	for _, d := range invalid {
		if err := ValidateDate(d); err == nil {
			t.Errorf("ValidateDate(%q) expected error, got nil", d)
		}
	}
}

func TestFormatDescription_ContainsAllFields(t *testing.T) {
	m := &SermonMetadata{
		Date:     "2025-01-12",
		Title:    "The Good Shepherd",
		Preacher: "Rev. Smith",
		Season:   "Epiphany",
		Readings: "John 10:1-18",
	}
	desc := FormatDescription(m)

	for _, want := range []string{m.Date, m.Title, m.Preacher, m.Season, m.Readings} {
		if !strings.Contains(desc, want) {
			t.Errorf("FormatDescription missing %q in:\n%s", want, desc)
		}
	}
}

func TestFormatFilename(t *testing.T) {
	tests := []struct {
		name string
		meta *SermonMetadata
		want string
	}{
		{
			name: "simple title",
			meta: &SermonMetadata{Date: "2025-01-12", Title: "The Good Shepherd"},
			want: "2025-01-12-the-good-shepherd.mp3",
		},
		{
			name: "title with special chars",
			meta: &SermonMetadata{Date: "2025-06-15", Title: "God's Love & Grace!"},
			want: "2025-06-15-gods-love--grace.mp3",
		},
		{
			name: "title with numbers",
			meta: &SermonMetadata{Date: "2025-03-01", Title: "Psalm 23 Reflection"},
			want: "2025-03-01-psalm-23-reflection.mp3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatFilename(tt.meta)
			if got != tt.want {
				t.Errorf("FormatFilename() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"The Good Shepherd", "the-good-shepherd"},
		{"UPPERCASE TITLE", "uppercase-title"},
		{"special!@#chars", "specialchars"},
		{"already-slugified", "already-slugified"},
		{"  extra  spaces  ", "--extra--spaces--"},
		{"Numbers 123 Here", "numbers-123-here"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := slugify(tt.input)
			if got != tt.want {
				t.Errorf("slugify(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
