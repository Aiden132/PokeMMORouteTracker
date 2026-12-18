package app

import (
	"log/slog"
	"os"
	"strings"
)

func NewLogger(level string) *slog.Logger {
	var LogLevel slog.Level

	switch strings.ToUpper(level) {
		case "DEBUG":
			LogLevel = slog.LevelDebug
		case "WARN":
			LogLevel = slog.LevelWarn
		case "ERROR":
			LogLevel = slog.LevelError
		default:
			LogLevel = slog.LevelInfo
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: LogLevel,
	})

	return slog.New(handler)
}
