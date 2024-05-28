package logging

import (
	"crawler/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

/*
Configures the global logger.
*/
func Init() error {
	var zapConfig zap.Config
	if config.AppConfig.Log.Pretty {
		zapConfig = zap.NewDevelopmentConfig()
	} else {
		zapConfig = zap.NewProductionConfig()
	}

	zapConfig.Level.SetLevel(config.AppConfig.Log.Level)
	zapConfig.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	logger, err := zapConfig.Build()
	if err != nil {
		return err
	}

	zap.ReplaceGlobals(logger)
	return nil
}
