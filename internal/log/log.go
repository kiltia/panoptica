package log

import (
	"crawler/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var S *Logger

type Logger struct {
	internal *zap.SugaredLogger
}

func (l *Logger) GetInternal() *zap.SugaredLogger {
	return l.internal
}

// Creates a new [Logger] using the global configuration and level.
func New(config *config.LogConfig) *Logger {
	encConf := zapcore.EncoderConfig{
		MessageKey:    config.EncoderConfig.MessageKey,
		LevelKey:      config.EncoderConfig.LevelKey,
		TimeKey:       config.EncoderConfig.TimeKey,
		NameKey:       config.EncoderConfig.NameKey,
		CallerKey:     config.EncoderConfig.CallerKey,
		FunctionKey:   config.EncoderConfig.FunctionKey,
		StacktraceKey: config.EncoderConfig.StacktraceKey,
		EncodeLevel:   config.EncoderConfig.LevelEncoder,
		EncodeTime:    config.EncoderConfig.TimeEncoder,
	}

	conf := zap.Config{
		Level:            config.Level,
		Encoding:         config.Encoding,
		OutputPaths:      config.OutputPaths,
		ErrorOutputPaths: config.ErrorOutputPaths,
		Development:      config.DevMode,
		EncoderConfig:    encConf,
	}

	return &Logger{
		internal: zap.Must(conf.Build()).Sugar(),
	}
}

// Configures the global logger.
func Init(config *config.LogConfig) {
	S = New(config)
}
