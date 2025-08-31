package logger

import (
	"log"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	instance *zap.SugaredLogger
	once     sync.Once
)

// Init initializes the logger singleton
func Init() {
	once.Do(func() {
		cfg := zap.NewDevelopmentConfig()
		cfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		cfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		cfg.EncoderConfig.LineEnding = "\n\n"
		cfg.DisableStacktrace = true

		baseLogger, err := cfg.Build(zap.AddCaller(), zap.AddCallerSkip(2))
		if err != nil {
			log.Fatalf("failed to initialize logger: %v", err)
		}
		instance = baseLogger.Sugar()
	})
}

// safeLog executes a logging function with nil checks
func safeLog(logFunc func(...interface{}), args ...interface{}) {
	if instance != nil {
		logFunc(args...)
	} else {
		log.Println(args...)
	}
}

// safeLogf executes a formatted logging function with nil checks
func safeLogf(logFunc func(string, ...interface{}), format string, args ...interface{}) {
	if instance != nil {
		logFunc(format, args...)
	} else {
		log.Printf(format, args...)
	}
}

// Expose top-level functions with safety checks
func Debug(args ...interface{})               { safeLog(instance.Debug, args...) }
func Info(args ...interface{})                { safeLog(instance.Info, args...) }
func Warn(args ...interface{})                { safeLog(instance.Warn, args...) }
func Error(args ...interface{})               { safeLog(instance.Error, args...) }
func Fatal(args ...interface{})               { safeLog(instance.Fatal, args...) }
func Debugf(tmpl string, args ...interface{}) { safeLogf(instance.Debugf, tmpl, args...) }
func Infof(tmpl string, args ...interface{})  { safeLogf(instance.Infof, tmpl, args...) }
func Warnf(tmpl string, args ...interface{})  { safeLogf(instance.Warnf, tmpl, args...) }
func Errorf(tmpl string, args ...interface{}) { safeLogf(instance.Errorf, tmpl, args...) }
func Fatalf(tmpl string, args ...interface{}) { safeLogf(instance.Fatalf, tmpl, args...) }

// Sync flushes any buffered log entries
func Sync() error {
	if l := instance; l != nil {
		return l.Sync()
	}
	return nil
}
