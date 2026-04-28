package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

// Init configures and initialises the global structured logger.
// In production (GIN_MODE=release) it uses JSON output; otherwise pretty console output.
func Init(env string) {
	var cfg zap.Config

	if env == "release" {
		cfg = zap.NewProductionConfig()
		cfg.EncoderConfig.TimeKey = "ts"
		cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	var err error
	Log, err = cfg.Build(zap.AddCallerSkip(0))
	if err != nil {
		// Fall back to stderr if zap itself fails — must not panic.
		zap.NewExample().Sugar().Errorf("failed to initialise zap logger: %v", err)
		os.Exit(1)
	}
}

// Sugar returns the sugared (printf-style) logger for convenience.
func Sugar() *zap.SugaredLogger {
	if Log == nil {
		Init("development")
	}
	return Log.Sugar()
}

// Sync flushes buffered log entries. Call defer logger.Sync() in main.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
