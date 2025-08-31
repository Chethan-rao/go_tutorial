package logger

import (
	"log"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var logger *zap.SugaredLogger

func Init() {
	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	cfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	cfg.EncoderConfig.LineEnding = "\n\n"
	cfg.DisableStacktrace = true

	baseLogger, err := cfg.Build(zap.AddCaller(), zap.AddCallerSkip(1))
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	logger = baseLogger.Sugar()
}

// Expose top-level functions
func Debug(args ...interface{})               { logger.Debug(args...) }
func Info(args ...interface{})                { logger.Info(args...) }
func Warn(args ...interface{})                { logger.Warn(args...) }
func Error(args ...interface{})               { logger.Error(args...) }
func Fatal(args ...interface{})               { logger.Fatal(args...) }
func Debugf(tmpl string, args ...interface{}) { logger.Debugf(tmpl, args...) }
func Infof(tmpl string, args ...interface{})  { logger.Infof(tmpl, args...) }
func Warnf(tmpl string, args ...interface{})  { logger.Warnf(tmpl, args...) }
func Errorf(tmpl string, args ...interface{}) { logger.Errorf(tmpl, args...) }
func Fatalf(tmpl string, args ...interface{}) { logger.Fatalf(tmpl, args...) }
