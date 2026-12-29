package logging

import (
	"os"
	"path/filepath"
	"runtime"
)

const (
	appDir  = "codeperminute"
	logFile = "codeperminute.log"
)

// DefaultPath returns the platform log file location.
// See docs/design/10-logging.md, section 4.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return defaultPath(runtime.GOOS, os.Getenv, home), nil
}

func defaultPath(goos string, getenv func(string) string, home string) string {
	if goos == "windows" {
		base := getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, appDir, logFile)
	}

	base := getenv("XDG_STATE_HOME")
	if base == "" {
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, appDir, logFile)
}
