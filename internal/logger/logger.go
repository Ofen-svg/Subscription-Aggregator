package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New(level string) (*zap.Logger, error) {
	enabler := zap.NewAtomicLevel()
	switch level {
	case "debug":
		enabler.SetLevel(zapcore.DebugLevel)
	case "info":
		enabler.SetLevel(zapcore.InfoLevel)
	case "warn":
		enabler.SetLevel(zapcore.WarnLevel)
	case "error":
		enabler.SetLevel(zapcore.ErrorLevel)
	default:
		enabler.SetLevel(zapcore.InfoLevel)
	}
	cfg := zap.Config{
		Level:       enabler,
		Development: false,
		Encoding:    "json",
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "ts",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.LowercaseLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.StringDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}
	return cfg.Build()
}
