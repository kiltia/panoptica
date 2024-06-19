package logging

import (
	"crawler/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var logger *zap.SugaredLogger

// Configures the global logger.
func Init() {
	logger = zap.Must(config.AppConfig.Log.Build()).Sugar()
}

func Log(
	level string,
	message string,
	logObject LogObject,
) {
	lvl, _ := zapcore.ParseLevel(level)
	logger.Logw(lvl, message, zap.Inline(logObject))
}

func GetLogger() *zap.SugaredLogger {
	return logger
}
