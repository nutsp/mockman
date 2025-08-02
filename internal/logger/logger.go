package logger

import (
	"log/slog"
	"os"
	"strings"
)

// Config holds logger configuration
type Config struct {
	Level string
}

// NewLogger creates a new structured logger with the given configuration
func NewLogger(config Config) *slog.Logger {
	// Parse log level
	logLevel := slog.LevelInfo
	if config.Level != "" {
		switch strings.ToUpper(config.Level) {
		case "DEBUG":
			logLevel = slog.LevelDebug
		case "INFO":
			logLevel = slog.LevelInfo
		case "WARN":
			logLevel = slog.LevelWarn
		case "ERROR":
			logLevel = slog.LevelError
		}
	}

	// Create logger with text handler
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	// Set as default logger
	slog.SetDefault(logger)

	return logger
}

// NewLoggerFromEnv creates a new logger using environment variables
func NewLoggerFromEnv() *slog.Logger {
	config := Config{
		Level: os.Getenv("LOG_LEVEL"),
	}
	return NewLogger(config)
}
