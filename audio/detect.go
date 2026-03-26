// Package audio provides speech recognition and audio processing utilities.
package audio

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// TranscriptWord represents a single word from a speech-to-text transcript
// with its timing information.
type TranscriptWord struct {
	Word  string
	Start time.Duration
	End   time.Duration
}

// Transcriber abstracts speech-to-text transcription so that different engines
// (e.g. Vosk, Whisper) can be swapped in without changing boundary detection logic.
type Transcriber interface {
	// Transcribe processes the audio file at audioPath and returns a slice of
	// words with timestamps, the total audio duration, and any error.
	Transcribe(audioPath string) ([]TranscriptWord, time.Duration, error)
}

// BoundaryResult holds the detected sermon start and end boundaries.
type BoundaryResult struct {
	StartTime   time.Duration
	EndTime     time.Duration
	StartPhrase string
	EndPhrase   string // empty if end-of-file was used
	UsedFileEnd bool
	Duration    time.Duration
}

// DetectBoundaries uses a Transcriber to find sermon start/end phrases in the
// audio file. It returns an error if no start phrase is found. If no end phrase
// is detected, it falls back to the end of the file and logs a warning.
func DetectBoundaries(transcriber Transcriber, audioPath string, startPhrases, endPhrases []string) (*BoundaryResult, error) {
	if len(startPhrases) == 0 {
		return nil, fmt.Errorf("no start phrases configured")
	}

	words, totalDuration, err := transcriber.Transcribe(audioPath)
	if err != nil {
		return nil, fmt.Errorf("transcription failed: %w", err)
	}

	// Find the first occurrence of any start phrase.
	startIdx, startPhrase, startTime := findPhrase(words, startPhrases, 0)
	if startIdx < 0 {
		return nil, fmt.Errorf("sermon start phrase not found in audio; looked for: %s", strings.Join(startPhrases, ", "))
	}
	log.Printf("Matched start phrase %q at %s", startPhrase, startTime)

	// Search for end phrase only after the start phrase.
	searchFrom := startIdx + countWords(startPhrase)
	endIdx, endPhrase, _ := findPhrase(words, endPhrases, searchFrom)

	result := &BoundaryResult{
		StartTime:   startTime,
		StartPhrase: startPhrase,
	}

	if endIdx < 0 {
		// Fall back to end of file.
		log.Printf("WARNING: sermon end phrase not found; falling back to end of file at %s", totalDuration)
		result.EndTime = totalDuration
		result.UsedFileEnd = true
	} else {
		// Use the end of the last word in the matched end phrase.
		lastWordIdx := endIdx + countWords(endPhrase) - 1
		if lastWordIdx < len(words) {
			result.EndTime = words[lastWordIdx].End
		} else {
			result.EndTime = totalDuration
		}
		result.EndPhrase = endPhrase
		log.Printf("Matched end phrase %q at %s", endPhrase, result.EndTime)
	}

	result.Duration = result.EndTime - result.StartTime
	return result, nil
}

// findPhrase scans the transcript starting at fromIdx for the first occurrence
// of any phrase from the given list. Phrases are matched case-insensitively
// against a sliding window of consecutive words.
//
// Returns the index of the first word of the match, the matched phrase, and the
// start timestamp of the first matched word. Returns (-1, "", 0) if no match.
func findPhrase(words []TranscriptWord, phrases []string, fromIdx int) (int, string, time.Duration) {
	for i := fromIdx; i < len(words); i++ {
		for _, phrase := range phrases {
			phraseWordCount := countWords(phrase)
			if phraseWordCount == 0 {
				continue
			}
			if i+phraseWordCount > len(words) {
				continue
			}
			if matchesWindow(words, i, phrase) {
				return i, phrase, words[i].Start
			}
		}
	}
	return -1, "", 0
}

// matchesWindow checks whether the transcript words starting at idx match the
// given phrase using case-insensitive comparison.
func matchesWindow(words []TranscriptWord, idx int, phrase string) bool {
	phraseWords := splitWords(phrase)
	if idx+len(phraseWords) > len(words) {
		return false
	}
	for j, pw := range phraseWords {
		if !strings.EqualFold(words[idx+j].Word, pw) {
			return false
		}
	}
	return true
}

// countWords returns the number of whitespace-separated tokens in s.
func countWords(s string) int {
	return len(splitWords(s))
}

// splitWords splits a string into whitespace-separated tokens.
func splitWords(s string) []string {
	return strings.Fields(s)
}

// FormatBoundaryReport produces a human-readable report of the boundary result.
func FormatBoundaryReport(r *BoundaryResult) string {
	endInfo := fmt.Sprintf("phrase %q", r.EndPhrase)
	if r.UsedFileEnd {
		endInfo = "end of file (no end phrase detected)"
	}
	return fmt.Sprintf(
		"Sermon boundaries detected:\n  Start: %s (matched %q)\n  End:   %s (%s)\n  Duration: %s",
		r.StartTime, r.StartPhrase,
		r.EndTime, endInfo,
		r.Duration,
	)
}
