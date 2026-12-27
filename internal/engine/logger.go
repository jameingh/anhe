package engine

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

var (
	logOnce sync.Once
	appLog  *slog.Logger
)

const maxLogSizeBytes = 2 * 1024 * 1024

// Log returns the shared structured logger writing to <UserConfigDir>/anhe/anhe.log.
// Falls back to stderr if the config directory is unavailable.
func Log() *slog.Logger {
	logOnce.Do(func() {
		dir, err := os.UserConfigDir()
		if err != nil {
			appLog = slog.New(slog.NewTextHandler(os.Stderr, nil))
			return
		}
		logDir := filepath.Join(dir, "anhe")
		if err := os.MkdirAll(logDir, 0o755); err != nil {
			appLog = slog.New(slog.NewTextHandler(os.Stderr, nil))
			return
		}
		logPath := filepath.Join(logDir, "anhe.log")
		if fi, err := os.Stat(logPath); err == nil && fi.Size() > maxLogSizeBytes {
			_ = os.Remove(logPath)
		}
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			appLog = slog.New(slog.NewTextHandler(os.Stderr, nil))
			return
		}
		appLog = slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{Level: slog.LevelInfo}))
	})
	return appLog
}
