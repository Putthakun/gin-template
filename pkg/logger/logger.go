// Package logger wraps uber/zap and exposes a global logger.
// Call Init() once at startup; then use Info/Error/Warn/Fatal anywhere.
package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger

func init() {
	// Fallback logger so package is safe before Init() is called.
	log, _ = zap.NewDevelopment()
}

// Init initialises the global logger based on the environment.
// env = "production" → JSON structured logs (no colour).
// env = anything else → coloured console logs for development.
func Init(env string) error {
	var cfg zap.Config
	if env == "production" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	var err error
	log, err = cfg.Build()
	return err
}

// Sync flushes any buffered log entries. Call defer logger.Sync() in main.
func Sync() { _ = log.Sync() }

// Get returns the underlying *zap.Logger for use with zap.Field helpers.
func Get() *zap.Logger { return log }

func Info(msg string, fields ...zap.Field)  { log.Info(msg, fields...) }
func Warn(msg string, fields ...zap.Field)  { log.Warn(msg, fields...) }
func Error(msg string, fields ...zap.Field) { log.Error(msg, fields...) }
func Fatal(msg string, fields ...zap.Field) { log.Fatal(msg, fields...) }
