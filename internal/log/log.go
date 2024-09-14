package log

import (
	"crawler/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	internal *zap.SugaredLogger
}

var S *Logger

// Configures the global logger.
func Init() {
	conf := fromConfig(config.AppConfig.Log.Level)
	S = &Logger{
		internal: zap.Must(conf.Build()).Sugar(),
	}
}

func NewRestyLogger() *Logger {
	conf := fromConfig(config.AppConfig.Log.RestyLevel)
	return &Logger{
		internal: zap.Must(conf.Build()).Sugar(),
	}
}

func encoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		MessageKey:  config.AppConfig.Log.EncoderConfig.MessageKey,
		LevelKey:    config.AppConfig.Log.EncoderConfig.LevelKey,
		EncodeLevel: config.AppConfig.Log.EncoderConfig.LevelEncoder,
		TimeKey:     config.AppConfig.Log.EncoderConfig.TimeKey,
		EncodeTime:  config.AppConfig.Log.EncoderConfig.TimeEncoder,
	}
}

func fromConfig(level zap.AtomicLevel) zap.Config {
	return zap.Config{
		Level:            level,
		Encoding:         config.AppConfig.Log.Encoding,
		OutputPaths:      config.AppConfig.Log.OutputPaths,
		ErrorOutputPaths: config.AppConfig.Log.ErrorOutputPaths,
		Development:      config.AppConfig.Log.DevMode,
		EncoderConfig:    encoderConfig(),
	}
}
