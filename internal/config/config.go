package config

import (
	"os"

	"crawler/internal/cache/storage/stype"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

var AppConfig appConfig

/*
Loads config from a file.
*/
func Load(configFile string) appConfig {
	f, err := os.Open(configFile)
	if err != nil {
		zap.S().Fatalw(
			"Failed to load application config file",
			"err", err,
			"file", configFile,
		)
	}
	defer f.Close()

	var cfg appConfig
	decoder := yaml.NewDecoder(f)
	if err = decoder.Decode(&cfg); err != nil {
		zap.S().Fatalw("Failed to decode config file", "err", err)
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
			Level:        zap.InfoLevel,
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
			ModelThreshold: 0.05,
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
