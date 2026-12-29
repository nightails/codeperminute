package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runCLI executes the root command with args and returns its stdout.
// Logging is pointed at a temporary state directory so tests do not write
// to the user's log file.
func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Cleanup(closeLog)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(args)
	t.Cleanup(func() {
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})

	err := rootCmd.Execute()
	return out.String(), err
}

func TestVersionPrintsBuildInfo(t *testing.T) {
	out, err := runCLI(t, "version")

	require.NoError(t, err)
	assert.Contains(t, out, "codeperminute dev")
	assert.Contains(t, out, "commit none")
	assert.Contains(t, out, "built unknown")
}

func TestStartIsNotImplementedYet(t *testing.T) {
	_, err := runCLI(t, "start")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented yet")
}

func TestUnknownCommandIsUsageError(t *testing.T) {
	_, err := runCLI(t, "does-not-exist")

	require.Error(t, err)
	var ue *usageError
	assert.ErrorAs(t, err, &ue)
}

func TestUnknownFlagIsUsageError(t *testing.T) {
	_, err := runCLI(t, "version", "--no-such-flag")

	require.Error(t, err)
	var ue *usageError
	assert.ErrorAs(t, err, &ue)
}

func TestRootWithoutArgsShowsHelp(t *testing.T) {
	out, err := runCLI(t)

	require.NoError(t, err)
	assert.Contains(t, out, "Usage:")
	assert.Contains(t, out, "version")
}
