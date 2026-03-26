package audio

import (
	"strings"
	"testing"
	"time"
)

// mockTranscriber implements Transcriber for testing.
type mockTranscriber struct {
	Words    []TranscriptWord
	Duration time.Duration
	Err      error
}

func (m *mockTranscriber) Transcribe(_ string) ([]TranscriptWord, time.Duration, error) {
	return m.Words, m.Duration, m.Err
}

// makeWords creates TranscriptWord slices from a sentence, spacing words 1s apart.
func makeWords(sentence string, startOffset time.Duration) []TranscriptWord {
	fields := strings.Fields(sentence)
	words := make([]TranscriptWord, len(fields))
	for i, w := range fields {
		words[i] = TranscriptWord{
			Word:  w,
			Start: startOffset + time.Duration(i)*time.Second,
			End:   startOffset + time.Duration(i)*time.Second + 500*time.Millisecond,
		}
	}
	return words
}

func TestDetectBoundaries_MatchesStartAndEnd(t *testing.T) {
	// Simulate: "hello world let us pray sermon content nicene creed goodbye"
	var words []TranscriptWord
	words = append(words, makeWords("hello world", 0)...)
	words = append(words, makeWords("let us pray", 2*time.Second)...)
	words = append(words, makeWords("sermon content here", 5*time.Second)...)
	words = append(words, makeWords("nicene creed", 8*time.Second)...)
	words = append(words, makeWords("goodbye", 10*time.Second)...)

	mock := &mockTranscriber{Words: words, Duration: 11 * time.Second}

	result, err := DetectBoundaries(mock, "fake.wav",
		[]string{"let us pray"},
		[]string{"nicene creed"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.StartPhrase != "let us pray" {
		t.Errorf("StartPhrase = %q, want %q", result.StartPhrase, "let us pray")
	}
	if result.EndPhrase != "nicene creed" {
		t.Errorf("EndPhrase = %q, want %q", result.EndPhrase, "nicene creed")
	}
	if result.UsedFileEnd {
		t.Error("UsedFileEnd should be false when end phrase is found")
	}
	if result.Duration <= 0 {
		t.Error("Duration should be positive")
	}
}

func TestDetectBoundaries_ErrorWhenNoStartPhrase(t *testing.T) {
	words := makeWords("hello world goodbye", 0)
	mock := &mockTranscriber{Words: words, Duration: 3 * time.Second}

	_, err := DetectBoundaries(mock, "fake.wav",
		[]string{"let us pray"},
		[]string{"amen"},
	)
	if err == nil {
		t.Fatal("expected error when start phrase not found, got nil")
	}
	if !strings.Contains(err.Error(), "start phrase not found") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDetectBoundaries_FallsBackToFileEnd(t *testing.T) {
	var words []TranscriptWord
	words = append(words, makeWords("intro", 0)...)
	words = append(words, makeWords("let us pray", 1*time.Second)...)
	words = append(words, makeWords("sermon content no end phrase", 4*time.Second)...)

	totalDuration := 10 * time.Second
	mock := &mockTranscriber{Words: words, Duration: totalDuration}

	result, err := DetectBoundaries(mock, "fake.wav",
		[]string{"let us pray"},
		[]string{"this phrase does not exist"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.UsedFileEnd {
		t.Error("UsedFileEnd should be true when end phrase is not found")
	}
	if result.EndTime != totalDuration {
		t.Errorf("EndTime = %v, want %v (total duration)", result.EndTime, totalDuration)
	}
	if result.EndPhrase != "" {
		t.Errorf("EndPhrase should be empty, got %q", result.EndPhrase)
	}
}

func TestDetectBoundaries_MultiplePhrasesPicksFirst(t *testing.T) {
	var words []TranscriptWord
	words = append(words, makeWords("let us pray", 0)...) // first start match
	words = append(words, makeWords("sermon content", 3*time.Second)...)
	words = append(words, makeWords("let's pray", 5*time.Second)...) // second start (should be ignored)
	words = append(words, makeWords("amen", 8*time.Second)...)       // first end match
	words = append(words, makeWords("nicene creed", 9*time.Second)...)

	mock := &mockTranscriber{Words: words, Duration: 11 * time.Second}

	result, err := DetectBoundaries(mock, "fake.wav",
		[]string{"let us pray", "let's pray"},
		[]string{"amen", "nicene creed"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.StartPhrase != "let us pray" {
		t.Errorf("StartPhrase = %q, want first match %q", result.StartPhrase, "let us pray")
	}
	if result.EndPhrase != "amen" {
		t.Errorf("EndPhrase = %q, want first match %q", result.EndPhrase, "amen")
	}
}

func TestDetectBoundaries_CaseInsensitive(t *testing.T) {
	var words []TranscriptWord
	words = append(words, makeWords("LET US PRAY", 0)...)
	words = append(words, makeWords("content", 3*time.Second)...)
	words = append(words, makeWords("AMEN", 4*time.Second)...)

	mock := &mockTranscriber{Words: words, Duration: 5 * time.Second}

	result, err := DetectBoundaries(mock, "fake.wav",
		[]string{"let us pray"},
		[]string{"amen"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.StartPhrase != "let us pray" {
		t.Errorf("StartPhrase = %q, want %q", result.StartPhrase, "let us pray")
	}
	if result.EndPhrase != "amen" {
		t.Errorf("EndPhrase = %q, want %q", result.EndPhrase, "amen")
	}
}

func TestDetectBoundaries_TranscriberError(t *testing.T) {
	mock := &mockTranscriber{Err: errForTest("transcription engine failed")}

	_, err := DetectBoundaries(mock, "fake.wav",
		[]string{"let us pray"},
		[]string{"amen"},
	)
	if err == nil {
		t.Fatal("expected error from transcriber, got nil")
	}
	if !strings.Contains(err.Error(), "transcription failed") {
		t.Errorf("unexpected error: %v", err)
	}
}

// errForTest is a simple error type for testing.
type errForTest string

func (e errForTest) Error() string { return string(e) }

func TestFormatBoundaryReport_ContainsFields(t *testing.T) {
	result := &BoundaryResult{
		StartTime:   10 * time.Second,
		EndTime:     60 * time.Second,
		StartPhrase: "let us pray",
		EndPhrase:   "amen",
		UsedFileEnd: false,
		Duration:    50 * time.Second,
	}

	report := FormatBoundaryReport(result)

	for _, want := range []string{"let us pray", "amen", "10s", "1m0s", "50s"} {
		if !strings.Contains(report, want) {
			t.Errorf("report missing %q in:\n%s", want, report)
		}
	}
}

func TestFormatBoundaryReport_UsedFileEnd(t *testing.T) {
	result := &BoundaryResult{
		StartTime:   5 * time.Second,
		EndTime:     30 * time.Second,
		StartPhrase: "let us pray",
		UsedFileEnd: true,
		Duration:    25 * time.Second,
	}

	report := FormatBoundaryReport(result)

	if !strings.Contains(report, "end of file") {
		t.Errorf("report should mention 'end of file' when UsedFileEnd is true:\n%s", report)
	}
}
