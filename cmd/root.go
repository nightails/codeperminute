package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"

	"github.com/nightails/codeperminute/challenges"
	"github.com/nightails/codeperminute/internal/challenge"
	"github.com/nightails/codeperminute/internal/logging"
	"github.com/spf13/cobra"
)

const (
	exitOK      = 0
	exitRuntime = 1
	exitUsage   = 2
)

var (
	configPath string
	noSave     bool
	verbose    bool
)

var (
	logger   = slog.New(slog.DiscardHandler)
	logPath  string
	closeLog = func() {}
	catalog  *challenge.Catalog
)

type usageError struct {
	err error
}

func (e *usageError) Error() string { return e.err.Error() }

func (e *usageError) Unwrap() error { return e.err }

func usageArgs(validate cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := validate(cmd, args); err != nil {
			return &usageError{err}
		}
		return nil
	}
}

var rootCmd = &cobra.Command{
	Use:           "codeperminute",
	Short:         "Practice typing code, right from your terminal",
	Long:          "CodePerMinute measures your typing speed with coding challenges.",
	Args:          usageArgs(cobra.NoArgs),
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		setupLogging()
		return loadCatalog()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &usageError{err}
	})

	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "use this config file instead of the default location")
	rootCmd.PersistentFlags().BoolVar(&noSave, "no-save", false, "do not record results for this run")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "write debug-level messages to the log file")

	rootCmd.AddCommand(startCmd, versionCmd, challengesCmd)
}

func loadCatalog() error {
	cat, err := challenge.Load(challenges.FS)
	if err != nil {
		var ve *challenge.ValidationError
		if errors.As(err, &ve) {
			logger.Error("challenge file invalid",
				"file", ve.File, "challenge_id", ve.ChallengeID, "error", err)
		}
		return err
	}
	catalog = cat
	logger.Debug("challenge catalog loaded",
		"files", cat.FileCount(), "challenges", len(cat.All()))
	return nil
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	return run()
}

func run() (code int) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("panic recovered", "error", r, "stack", string(debug.Stack()))
			reportUnexpected()
			code = exitRuntime
		}
		closeLog()
	}()

	err := rootCmd.Execute()
	if err == nil {
		return exitOK
	}

	var ue *usageError
	if errors.As(err, &ue) {
		fmt.Fprintf(os.Stderr, "codeperminute: %v\nRun 'codeperminute --help' for usage.\n", err)
		return exitUsage
	}

	logger.Error("command failed", "error", err)
	fmt.Fprintf(os.Stderr, "codeperminute: %v\n", err)
	return exitRuntime
}

func setupLogging() {
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelDebug
	}

	path, err := logging.DefaultPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "codeperminute: logging disabled: %v\n", err)
		return
	}

	l, closer, err := logging.Open(path, level)
	if err != nil {
		fmt.Fprintf(os.Stderr, "codeperminute: logging disabled: %v\n", err)
		return
	}

	logger = l
	logPath = path
	closeLog = func() { _ = closer.Close() }
	logger.Info("program started", "version", version, "log_level", level.String())
}

func reportUnexpected() {
	if logPath == "" {
		fmt.Fprintln(os.Stderr, "codeperminute: unexpected error")
		return
	}
	fmt.Fprintf(os.Stderr, "codeperminute: unexpected error, details in %s\n", logPath)
}
