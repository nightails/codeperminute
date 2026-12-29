package logging

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenWritesAtConfiguredLevel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")

	logger, closer, err := Open(path, slog.LevelWarn)
	require.NoError(t, err)

	logger.Info("hidden info")
	logger.Warn("visible warning", "key", "value")
	require.NoError(t, closer.Close())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)

	assert.NotContains(t, content, "hidden info")
	assert.Contains(t, content, "visible warning")
	assert.Contains(t, content, "key=value")
}

func TestOpenDebugLevelWritesDebug(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")

	logger, closer, err := Open(path, slog.LevelDebug)
	require.NoError(t, err)

	logger.Debug("debug detail")
	require.NoError(t, closer.Close())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "debug detail")
}

func TestOpenAppendsToExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")

	for _, msg := range []string{"first run", "second run"} {
		logger, closer, err := Open(path, slog.LevelInfo)
		require.NoError(t, err)
		logger.Info(msg)
		require.NoError(t, closer.Close())
	}

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "first run")
	assert.Contains(t, string(data), "second run")
}

func TestOpenFailureReturnsDiscardLogger(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))

	logger, closer, err := Open(filepath.Join(blocker, "app.log"), slog.LevelInfo)

	assert.Error(t, err)
	assert.Nil(t, closer)
	require.NotNil(t, logger)
	assert.NotPanics(t, func() { logger.Error("goes nowhere") })
}

func TestRotateIfLargeRenamesOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("x", 100)), 0o600))

	size, rotated, err := rotateIfLarge(path, 50)

	require.NoError(t, err)
	assert.True(t, rotated)
	assert.Equal(t, int64(100), size)
	_, err = os.Stat(path + ".1")
	assert.NoError(t, err)
	_, err = os.Stat(path)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestRotateIfLargeKeepsSmallFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	require.NoError(t, os.WriteFile(path, []byte("small"), 0o600))

	_, rotated, err := rotateIfLarge(path, 50)

	require.NoError(t, err)
	assert.False(t, rotated)
	_, err = os.Stat(path)
	assert.NoError(t, err)
}

func TestRotateIfLargeMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.log")

	size, rotated, err := rotateIfLarge(path, 50)

	require.NoError(t, err)
	assert.False(t, rotated)
	assert.Equal(t, int64(0), size)
}

func TestDefaultPath(t *testing.T) {
	home := filepath.Join("/home", "user")

	tests := []struct {
		name string
		goos string
		env  map[string]string
		want string
	}{
		{
			name: "linux default",
			goos: "linux",
			env:  map[string]string{},
			want: filepath.Join(home, ".local", "state", "codeperminute", "codeperminute.log"),
		},
		{
			name: "linux with XDG_STATE_HOME",
			goos: "linux",
			env:  map[string]string{"XDG_STATE_HOME": "/custom/state"},
			want: filepath.Join("/custom/state", "codeperminute", "codeperminute.log"),
		},
		{
			name: "darwin uses the same XDG layout",
			goos: "darwin",
			env:  map[string]string{},
			want: filepath.Join(home, ".local", "state", "codeperminute", "codeperminute.log"),
		},
		{
			name: "windows with LOCALAPPDATA",
			goos: "windows",
			env:  map[string]string{"LOCALAPPDATA": `C:\Users\user\AppData\Local`},
			want: filepath.Join(`C:\Users\user\AppData\Local`, "codeperminute", "codeperminute.log"),
		},
		{
			name: "windows fallback without LOCALAPPDATA",
			goos: "windows",
			env:  map[string]string{},
			want: filepath.Join(home, "AppData", "Local", "codeperminute", "codeperminute.log"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }
			assert.Equal(t, tt.want, defaultPath(tt.goos, getenv, home))
		})
	}
}
