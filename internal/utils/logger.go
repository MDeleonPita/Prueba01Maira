package utils

import (
	"log/slog"
	"os"
)

var LoggerDebug *slog.Logger
var LoggerInfo *slog.Logger
var LoggerError *slog.Logger

func InitLogger() {
	LoggerDebug = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	LoggerInfo = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	LoggerError = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

}
