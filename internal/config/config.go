package config

import (
	"os"

	"crawler/internal/cache/storage/stype"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

var AppConfig appConfig

/*
Loads config from a file.
*/
func Load(configFile string) appConfig {
	f, err := os.Open(configFile)
	if err != nil {
		log.WithFields(log.Fields{
			"err":  err,
			"file": configFile,
		}).Fatalln("Failed to load application config file")
	}
	defer f.Close()

	var cfg appConfig
	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		log.WithFields(log.Fields{
			"err": err,
		}).Fatalln("Failed to decode config file")
	}
	return cfg
}

/*
Creates [appConfig] instance with default values.
*/
func Default() appConfig {
	return appConfig{
		Version: "n/a",
		Log: logConfig{
			Level:        log.InfoLevel,
			Pretty:       false,
			ReportCaller: false,
		},
		Server: serverConfig{
			Mode:            gin.ReleaseMode,
			Host:            "0.0.0.0",
			Port:            8080,
			ShutdownTimeout: 5,
		},
		Crawler: crawlerConfig{
			Cache: cacheConfig{
				Use:     true,
				Storage: stype.Mongodb,
			},
			Headless:       false,
			HeadlessConfig: nil,
			Http: httpConfig{
				Timeout:          20,
				KeepAliveTimeout: 30,
				MaxConnections:   100,
				HandshakeTimeout: 10,
				MaxRetries:       3,
				UserAgent:        "Mozilla/5.0 (compatible; Orbbot/1.1;)",
			},
		},
	}
}
