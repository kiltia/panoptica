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
	encConf := zapcore.EncoderConfig{
		MessageKey:  config.AppConfig.Log.EncoderConfig.MessageKey,
		LevelKey:    config.AppConfig.Log.EncoderConfig.LevelKey,
		EncodeLevel: config.AppConfig.Log.EncoderConfig.LevelEncoder,
		TimeKey:     config.AppConfig.Log.EncoderConfig.TimeKey,
		EncodeTime:  config.AppConfig.Log.EncoderConfig.TimeEncoder,
	}

	conf := zap.Config{
		Level:            config.AppConfig.Log.Level,
		Encoding:         config.AppConfig.Log.Encoding,
		OutputPaths:      config.AppConfig.Log.OutputPaths,
		ErrorOutputPaths: config.AppConfig.Log.ErrorOutputPaths,
		Development:      config.AppConfig.Log.DevMode,
		EncoderConfig:    encConf,
	}

	S = &Logger{
		internal: zap.Must(conf.Build()).Sugar(),
	}
}
