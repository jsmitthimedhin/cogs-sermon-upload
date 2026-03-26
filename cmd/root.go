package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"cogs-sermon-upload/audio"
	"cogs-sermon-upload/config"
	"cogs-sermon-upload/metadata"
	"cogs-sermon-upload/pipeline"

	"github.com/spf13/cobra"
)

// noopTranscriber is used when CGo is not available. It returns an error
// instructing the user to rebuild with CGo enabled and install the Vosk model.
type noopTranscriber struct{}

func (n *noopTranscriber) Transcribe(_ string) ([]audio.TranscriptWord, time.Duration, error) {
	return nil, 0, fmt.Errorf("speech recognition requires CGo: rebuild with CGO_ENABLED=1 and install the Vosk model")
}

// CLI flag variables.
var (
	filePath   string
	date       string
	title      string
	preacher   string
	season     string
	readings   string
	skip       string
	dryRun     bool
	configPath string
	loudness   float64
	bitrate    int
	outputDir  string
)

var rootCmd = &cobra.Command{
	Use:   "cogs-sermon-upload",
	Short: "Automate weekly sermon processing",
	Long:  "A CLI tool that automates sermon audio processing, including boundary detection, trimming, normalization, and MP3 export.",
	RunE:  runRoot,
}

func init() {
	rootCmd.Flags().StringVar(&filePath, "file", "", "Path to raw audio file (required)")
	rootCmd.Flags().StringVar(&date, "date", "", "Sermon date in YYYY-MM-DD format")
	rootCmd.Flags().StringVar(&title, "title", "", "Sermon title")
	rootCmd.Flags().StringVar(&preacher, "preacher", "", "Preacher name")
	rootCmd.Flags().StringVar(&season, "season", "", "Liturgical season")
	rootCmd.Flags().StringVar(&readings, "readings", "", "Scripture readings")
	rootCmd.Flags().StringVar(&skip, "skip", "", "Comma-separated step names to skip (e.g. detect,trim)")
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview mode: process audio but show what would happen")

	defaultCfgPath, err := config.DefaultConfigPath()
	if err != nil {
		defaultCfgPath = ""
	}
	rootCmd.Flags().StringVar(&configPath, "config", defaultCfgPath, "Path to config file")
	rootCmd.Flags().Float64Var(&loudness, "loudness", -16.0, "Target loudness in LUFS")
	rootCmd.Flags().IntVar(&bitrate, "bitrate", 128, "MP3 bitrate in kbps")
	rootCmd.Flags().StringVar(&outputDir, "output-dir", ".", "Output directory for MP3")
}

// parseSkipSteps splits the comma-separated --skip flag value into a slice of
// pipeline.StepName values. Empty strings are filtered out.
func parseSkipSteps(raw string) []pipeline.StepName {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	steps := make([]pipeline.StepName, 0, len(parts))
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s != "" {
			steps = append(steps, pipeline.StepName(s))
		}
	}
	return steps
}

func runRoot(cmd *cobra.Command, args []string) error {
	// 1. Validate the audio file path.
	if filePath == "" {
		return fmt.Errorf("--file is required: provide the path to the raw audio file")
	}
	if err := audio.ValidateAudioFile(filePath); err != nil {
		return err
	}

	// 2. Check that FFmpeg is available.
	if err := audio.CheckFFmpeg(); err != nil {
		return err
	}

	// 3. Load configuration.
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return err
	}

	// 4. Override config output settings with flag values when explicitly set.
	if cmd.Flags().Changed("loudness") {
		cfg.Output.LoudnessTarget = loudness
	}
	if cmd.Flags().Changed("bitrate") {
		cfg.Output.Bitrate = bitrate
	}
	if cmd.Flags().Changed("output-dir") {
		cfg.Output.Directory = outputDir
	}

	// 5. Parse skip steps.
	skipSteps := parseSkipSteps(skip)

	// 6. Collect sermon metadata (prompts interactively for missing fields).
	flags := metadata.SermonMetadata{
		Date:     date,
		Title:    title,
		Preacher: preacher,
		Season:   season,
		Readings: readings,
	}
	meta, err := metadata.CollectMetadata(flags)
	if err != nil {
		return err
	}

	// 7. Display formatted description and prompt for confirmation.
	desc := metadata.FormatDescription(meta)
	fmt.Println("\n--- Sermon Details ---")
	fmt.Println(desc)
	fmt.Println("----------------------")
	fmt.Print("Proceed? (y/n): ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("failed to read confirmation input")
	}
	answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
	if answer != "y" && answer != "yes" {
		fmt.Println("Aborted.")
		return nil
	}

	// 8. Build pipeline options.
	opts := pipeline.PipelineOptions{
		SkipSteps: skipSteps,
		DryRun:    dryRun,
	}

	// 9. Use a noop transcriber when CGo is not available.
	//    In CGo builds, the caller would supply a *audio.VoskTranscriber instead.
	var transcriber audio.Transcriber = &noopTranscriber{}

	// 10. Run the pipeline.
	_, err = pipeline.Run(filePath, cfg, meta, opts, transcriber)
	return err
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
