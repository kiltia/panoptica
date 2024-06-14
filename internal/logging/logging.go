package logging

import (
	"crawler/internal/config"

	"go.uber.org/zap"
)

var Logger *zap.SugaredLogger

// Configures the global logger.
func Init() *zap.SugaredLogger {
	logger := zap.Must(config.AppConfig.Log.Build()).Sugar()

	return logger
}
