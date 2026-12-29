package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// Open returns a logger that appends to the file at path, along with the
// file's closer. If the file cannot be used, it returns a logger that discards
// everything and the error, so callers can warn once and carry on.
func Open(path string, level slog.Level) (*slog.Logger, io.Closer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return discard(), nil, err
	}

	size, rotated, rotateErr := rotateIfLarge(path, maxLogSize)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return discard(), nil, err
	}

	logger := slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{Level: level}))
	if rotateErr != nil {
		logger.Warn("log rotation failed", "path", path, "error", rotateErr)
	}
	if rotated {
		logger.Warn("log file rotated", "path", path, "size", size)
	}
	return logger, f, nil
}

func discard() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}
