// Package pipeline orchestrates the sermon processing workflow steps.
package pipeline

import (
	"cogs-sermon-upload/audio"
	"cogs-sermon-upload/config"
	"cogs-sermon-upload/metadata"
	"fmt"
	"os"
)

// StepName identifies a pipeline step.
type StepName string

const (
	StepDetect    StepName = "detect"
	StepTrim      StepName = "trim"
	StepNormalize StepName = "normalize"
	StepExport    StepName = "export"
)

// stepOrder defines the canonical execution order of pipeline steps.
var stepOrder = []StepName{
	StepDetect,
	StepTrim,
	StepNormalize,
	StepExport,
}

// StepResult records the outcome of a single pipeline step.
type StepResult struct {
	Name      StepName
	Completed bool
	Output    string // URL or file path produced by the step
	Error     error
}

// PipelineOptions controls skip and dry-run behaviour.
type PipelineOptions struct {
	SkipSteps []StepName
	DryRun    bool
}

// ShouldSkip reports whether the given step should be skipped.
func (opts PipelineOptions) ShouldSkip(step StepName) bool {
	for _, s := range opts.SkipSteps {
		if s == step {
			return true
		}
	}
	return false
}

// PipelineState carries all intermediate data between steps.
type PipelineState struct {
	RawAudioPath   string
	TrimmedPath    string
	NormalizedPath string
	MP3Path        string
	BoundaryResult *audio.BoundaryResult
	Metadata       *metadata.SermonMetadata
	Config         *config.Config
	Options        PipelineOptions
	Results        []StepResult
}

// printf prints a formatted message, prefixing with "[DRY RUN] " when in dry-run mode.
func (s *PipelineState) printf(format string, args ...interface{}) {
	if s.Options.DryRun {
		fmt.Printf("[DRY RUN] "+format, args...)
	} else {
		fmt.Printf(format, args...)
	}
}

// recordResult appends a StepResult to the state.
func (s *PipelineState) recordResult(name StepName, completed bool, output string, err error) {
	s.Results = append(s.Results, StepResult{
		Name:      name,
		Completed: completed,
		Output:    output,
		Error:     err,
	})
}

// Run executes the full pipeline in order, respecting skip and dry-run options.
// Audio steps (detect, trim, normalize, export) always execute even in dry-run mode.
// Returns the results for each step attempted and any fatal error.
func Run(
	audioPath string,
	cfg *config.Config,
	meta *metadata.SermonMetadata,
	opts PipelineOptions,
	transcriber audio.Transcriber,
) ([]StepResult, error) {
	state := &PipelineState{
		RawAudioPath: audioPath,
		Metadata:     meta,
		Config:       cfg,
		Options:      opts,
	}

	// Resolve start/end phrases from config, falling back to built-in defaults.
	startPhrases := cfg.Audio.StartPhrases
	if len(startPhrases) == 0 {
		startPhrases = []string{"Let's pray", "Let us pray"}
	}
	endPhrases := cfg.Audio.EndPhrases
	if len(endPhrases) == 0 {
		endPhrases = []string{"Let us confess our faith in the words of the Nicene creed"}
	}

	// Resolve output settings.
	outputDir := cfg.Output.Directory
	if outputDir == "" {
		outputDir = "."
	}
	targetLUFS := cfg.Output.LoudnessTarget
	if targetLUFS == 0 {
		targetLUFS = -16.0
	}
	bitrate := cfg.Output.Bitrate
	if bitrate == 0 {
		bitrate = 128
	}

	for _, step := range stepOrder {
		if opts.ShouldSkip(step) {
			state.printf("Skipping step: %s\n", step)
			continue
		}

		var stepErr error
		var stepOutput string

		switch step {
		case StepDetect:
			stepOutput, stepErr = runDetect(state, transcriber, startPhrases, endPhrases)
		case StepTrim:
			stepOutput, stepErr = runTrim(state)
		case StepNormalize:
			stepOutput, stepErr = runNormalize(state, targetLUFS)
		case StepExport:
			stepOutput, stepErr = runExport(state, bitrate, outputDir)
			// Clean up temp files after export regardless of success.
			if state.TrimmedPath != "" {
				os.Remove(state.TrimmedPath)
				state.TrimmedPath = ""
			}
			if state.NormalizedPath != "" {
				os.Remove(state.NormalizedPath)
				state.NormalizedPath = ""
			}
		}

		if stepErr != nil {
			state.recordResult(step, false, "", stepErr)
			state.printf("Step %s FAILED: %v\n", step, stepErr)
			printFailureSummary(state)
			return state.Results, stepErr
		}

		state.recordResult(step, true, stepOutput, nil)
		state.printf("Step %s completed: %s\n", step, stepOutput)
	}

	printSummary(state)
	return state.Results, nil
}

// printSummary prints the final pipeline summary with the MP3 path.
func printSummary(s *PipelineState) {
	s.printf("\n=== Pipeline Summary ===\n")
	s.printf("MP3: %s\n", s.MP3Path)
}

// printFailureSummary prints which steps completed and which remain after a failure.
func printFailureSummary(s *PipelineState) {
	s.printf("\n=== Pipeline Failed ===\n")
	completed := []StepName{}
	for _, r := range s.Results {
		if r.Completed {
			completed = append(completed, r.Name)
		}
	}
	if len(completed) > 0 {
		s.printf("Completed steps: ")
		for i, name := range completed {
			if i > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%s", name)
		}
		fmt.Printf("\n")
	}
}

// runDetect executes the boundary detection step.
func runDetect(s *PipelineState, transcriber audio.Transcriber, startPhrases, endPhrases []string) (string, error) {
	result, err := audio.DetectBoundaries(transcriber, s.RawAudioPath, startPhrases, endPhrases)
	if err != nil {
		return "", fmt.Errorf("boundary detection failed: %w", err)
	}
	s.BoundaryResult = result
	report := audio.FormatBoundaryReport(result)
	return report, nil
}

// runTrim executes the audio trimming step.
func runTrim(s *PipelineState) (string, error) {
	if s.BoundaryResult == nil {
		return "", fmt.Errorf("trim step requires boundary detection result")
	}
	trimmedPath, err := audio.TrimAudio(s.RawAudioPath, s.BoundaryResult.StartTime, s.BoundaryResult.EndTime)
	if err != nil {
		return "", fmt.Errorf("audio trimming failed: %w", err)
	}
	s.TrimmedPath = trimmedPath
	return trimmedPath, nil
}

// runNormalize executes the audio normalization step.
func runNormalize(s *PipelineState, targetLUFS float64) (string, error) {
	inputPath := s.TrimmedPath
	if inputPath == "" {
		inputPath = s.RawAudioPath
	}
	normalizedPath, beforeLUFS, afterLUFS, err := audio.NormalizeAudio(inputPath, targetLUFS)
	if err != nil {
		return "", fmt.Errorf("audio normalization failed: %w", err)
	}
	s.NormalizedPath = normalizedPath
	return fmt.Sprintf("%s (%.1f LUFS → %.1f LUFS)", normalizedPath, beforeLUFS, afterLUFS), nil
}

// runExport executes the MP3 export step.
func runExport(s *PipelineState, bitrate int, outputDir string) (string, error) {
	inputPath := s.NormalizedPath
	if inputPath == "" {
		inputPath = s.TrimmedPath
	}
	if inputPath == "" {
		inputPath = s.RawAudioPath
	}
	mp3Path, err := audio.ExportMP3(inputPath, bitrate, outputDir, *s.Metadata)
	if err != nil {
		return "", fmt.Errorf("MP3 export failed: %w", err)
	}
	s.MP3Path = mp3Path
	return mp3Path, nil
}
