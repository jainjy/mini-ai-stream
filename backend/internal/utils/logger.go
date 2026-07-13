package utils

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger is the global application logger.
var Logger *zap.Logger

// InitLogger initializes the global logger based on the application configuration.
func InitLogger(level string, format string) {
	var cfg zap.Config

	if format == "json" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// Set log level
	switch level {
	case "debug":
		cfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		cfg.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		cfg.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stderr"}

	var err error
	Logger, err = cfg.Build()
	if err != nil {
		// Fallback to console logging if zap fails to initialize
		Logger = zap.NewExample()
	}

	// Set as global logger
	zap.ReplaceGlobals(Logger)

	// Redirect standard log to zap
	zap.RedirectStdLog(Logger)
}

// SyncLogger flushes the logger buffer.
func SyncLogger() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}

// GetLogger returns the global logger or creates a default one if not initialized.
func GetLogger() *zap.Logger {
	if Logger == nil {
		InitLogger("info", "console")
	}
	return Logger
}

// Fatal logs a fatal error and exits.
func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
	os.Exit(1)
}
