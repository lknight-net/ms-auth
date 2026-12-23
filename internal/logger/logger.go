package logger

import (
	"log/slog"
	"os"
)

const defaultLogLevel = slog.LevelDebug

func NewLogger(level ...string) *slog.Logger {

	var lvl string
	var slogLevel slog.Level
	if len(level) > 0 {
		lvl = level[0]
	}

	switch lvl {
	case "error":
		slogLevel = slog.LevelError
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "debug":
		slogLevel = slog.LevelDebug
	}

	if len(level) == 0 {
		slogLevel = defaultLogLevel
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slogLevel,
	}))
	return log
}
