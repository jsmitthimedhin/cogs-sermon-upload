package pipeline

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"cogs-sermon-upload/audio"
	"cogs-sermon-upload/config"
	"cogs-sermon-upload/metadata"
)

// mockTranscriber implements audio.Transcriber for testing.
type mockTranscriber struct {
	Words    []audio.TranscriptWord
	Duration time.Duration
	Err      error
}

func (m *mockTranscriber) Transcribe(_ string) ([]audio.TranscriptWord, time.Duration, error) {
	return m.Words, m.Duration, m.Err
}

func TestShouldSkip(t *testing.T) {
	opts := PipelineOptions{
		SkipSteps: []StepName{StepTrim, StepNormalize},
	}

	tests := []struct {
		step StepName
		want bool
	}{
		{StepDetect, false},
		{StepTrim, true},
		{StepNormalize, true},
		{StepExport, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.step), func(t *testing.T) {
			got := opts.ShouldSkip(tt.step)
			if got != tt.want {
				t.Errorf("ShouldSkip(%q) = %v, want %v", tt.step, got, tt.want)
			}
		})
	}
}

func TestShouldSkip_EmptySkipList(t *testing.T) {
	opts := PipelineOptions{}
	for _, step := range stepOrder {
		if opts.ShouldSkip(step) {
			t.Errorf("ShouldSkip(%q) should be false with empty skip list", step)
		}
	}
}

func TestStepOrder(t *testing.T) {
	expected := []StepName{StepDetect, StepTrim, StepNormalize, StepExport}

	if len(stepOrder) != len(expected) {
		t.Fatalf("stepOrder has %d steps, want %d", len(stepOrder), len(expected))
	}

	for i, step := range expected {
		if stepOrder[i] != step {
			t.Errorf("stepOrder[%d] = %q, want %q", i, stepOrder[i], step)
		}
	}
}

func TestPipeline_FailingStepStopsAndReturnsPartialResults(t *testing.T) {
	// Use a transcriber that returns an error to make the detect step fail.
	mock := &mockTranscriber{
		Err: fmt.Errorf("transcription engine unavailable"),
	}

	cfg := &config.Config{
		Audio: config.AudioConfig{
			StartPhrases: []string{"let us pray"},
			EndPhrases:   []string{"amen"},
		},
		Output: config.OutputConfig{
			Directory:      t.TempDir(),
			LoudnessTarget: -16.0,
			Bitrate:        128,
		},
	}
	meta := &metadata.SermonMetadata{
		Date:     "2025-01-12",
		Title:    "Test Sermon",
		Preacher: "Test Preacher",
		Season:   "Epiphany",
		Readings: "John 10:1-18",
	}
	opts := PipelineOptions{DryRun: false}

	results, err := Run("fake-audio.wav", cfg, meta, opts, mock)
	if err == nil {
		t.Fatal("expected error from failing detect step, got nil")
	}

	if !strings.Contains(err.Error(), "boundary detection failed") {
		t.Errorf("unexpected error: %v", err)
	}

	// Should have exactly one result (the failed detect step).
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Name != StepDetect {
		t.Errorf("result[0].Name = %q, want %q", results[0].Name, StepDetect)
	}
	if results[0].Completed {
		t.Error("result[0].Completed should be false for a failed step")
	}
}

func TestPipeline_SkippedStepsNotInResults(t *testing.T) {
	// Skip all steps — pipeline should produce no results and no error.
	mock := &mockTranscriber{}
	cfg := &config.Config{
		Output: config.OutputConfig{
			Directory: t.TempDir(),
		},
	}
	meta := &metadata.SermonMetadata{
		Date:     "2025-01-12",
		Title:    "Test",
		Preacher: "Test",
		Season:   "Test",
		Readings: "Test",
	}
	opts := PipelineOptions{
		SkipSteps: []StepName{StepDetect, StepTrim, StepNormalize, StepExport},
	}

	results, err := Run("fake.wav", cfg, meta, opts, mock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results when all steps skipped, got %d", len(results))
	}
}

func TestPipeline_DryRunStillExecutesAudioSteps(t *testing.T) {
	// In dry-run mode, audio steps should still execute.
	// Use a failing transcriber to prove the detect step was attempted.
	mock := &mockTranscriber{
		Err: fmt.Errorf("transcription engine unavailable"),
	}

	cfg := &config.Config{
		Audio: config.AudioConfig{
			StartPhrases: []string{"let us pray"},
			EndPhrases:   []string{"amen"},
		},
		Output: config.OutputConfig{
			Directory:      t.TempDir(),
			LoudnessTarget: -16.0,
			Bitrate:        128,
		},
	}
	meta := &metadata.SermonMetadata{
		Date:     "2025-01-12",
		Title:    "Test Sermon",
		Preacher: "Test Preacher",
		Season:   "Epiphany",
		Readings: "John 10:1-18",
	}
	opts := PipelineOptions{DryRun: true}

	_, err := Run("fake-audio.wav", cfg, meta, opts, mock)
	// The detect step should have been attempted and failed, proving dry-run
	// doesn't skip audio steps.
	if err == nil {
		t.Fatal("expected error from detect step in dry-run mode, got nil")
	}
	if !strings.Contains(err.Error(), "boundary detection failed") {
		t.Errorf("unexpected error: %v", err)
	}
}
