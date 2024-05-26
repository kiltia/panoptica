package logging

import (
	"crawler/internal/config"
	log "github.com/sirupsen/logrus"
)

func Init() {
	formatter := &log.JSONFormatter{
		PrettyPrint: config.AppConfig.Log.Pretty,
	}
	log.SetFormatter(formatter)
	log.SetLevel(config.AppConfig.Log.Level)
	log.SetReportCaller(config.AppConfig.Log.ReportCaller)
}
