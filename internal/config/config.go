package config

import (
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

var AppConfig appConfig

// Loads config from a file.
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
	zap.S().Infow("Config loaded", "file", configFile)
	return cfg
}

// Creates [appConfig] instance with default values.
func Default() appConfig {
	logLevel, _ := zap.ParseAtomicLevel("info")
	return appConfig{
		Version: "n/a",
		ApiKey:  "",
		Log: zap.Config{
			Level:            logLevel,
			Encoding:         "json",
			OutputPaths:      []string{"stdout"},
			ErrorOutputPaths: []string{"stderr"},
		},
		Server: serverConfig{
			Mode:            gin.ReleaseMode,
			Host:            "0.0.0.0",
			Port:            8080,
			ShutdownTimeout: 5,
		},
		Fetcher: fetcherConfig{
			EnableHeadless: false,
			Simple: simpleConfig{
				IgnoreRobotsTxt:   false,
				IgnoreRobotsDelay: false,
				Timeout:           30,
				HttpTimeout:       20,
				KeepAliveTimeout:  30,
				MaxConnections:    100,
				HandshakeTimeout:  10,
				MaxRetries:        3,
				MaxRedirects:      10,
				UserAgent:         "Mozilla/5.0 (compatible; Orbbot/1.1;)",
			},
		},
		Mongo: mongoConfig{
			Host:           "0.0.0.0",
			Port:           27017,
			DatabaseName:   "crawler_cache",
			Username:       "mongoadmin",
			Password:       "secret",
			RequestTimeout: 10,
		},
	}
}
