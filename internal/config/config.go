package config

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

var AppConfig appConfig

// Loads config from a file.
func Load(configFile string) appConfig {
	content, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Printf(
			"Failed to load application config file %s. Error: %s\n",
			configFile,
			err,
		)
		os.Exit(1)
	}
	var cfg appConfig
	err = yaml.Unmarshal(content, &cfg)
	if err != nil {
		fmt.Printf(
			"Failed to unmarshal config file %s. Error %s\n",
			configFile,
			err,
		)
		os.Exit(1)
	}
	return cfg
}

// Creates [appConfig] instance with default values.
func Default() appConfig {
	return appConfig{
		Version: "n/a",
		ApiKey:  "",
		Log: zap.Config{
			// NOTE(sokunkov): NewAtomicLevel return info level by default
			Level:            zap.NewAtomicLevel(),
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
