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
		panic("failed to load the config")
	}
	var cfg appConfig
	err = yaml.Unmarshal(content, &cfg)
	if err != nil {
		fmt.Printf(
			"Failed to unmarshal config file %s. Error %s\n",
			configFile,
			err,
		)
		panic("failed to load the config")
	}
	return cfg
}

// Creates [appConfig] instance with default values.
func Default() appConfig {
	return appConfig{
		Version:    "n/a",
		ApiKeys:    []string{},
		EnableDocs: false,
		Log: logConfig{
			// NOTE(sokunkov): NewAtomicLevel() returns InfoLevel by default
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
			EnableCache:    false,
			Simple: simpleConfig{
				IgnoreRobotsDelay:       false,
				IgnoreRobotsParseErrors: false,
				Timeout:                 30,
				HttpTimeout:             20,
				HandshakeTimeout:        10,
				MaxRetries:              3,
				MaxRedirects:            10,
				KeepAliveTimeout:        30,
				MaxConnections:          100,
				HeadersConfig: headersConfig{
					UserAgent:               "Mozilla/5.0 (compatible; Orbbot/1.1;)",
					Accept:                  "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
					AcceptEncoding:          "gzip, deflate",
					AcceptLanguage:          "en-GB,en-US;q=0.9,en;q=0.8",
					UpgradeInsecureRequests: 1,
					SecFetchDest:            "empty",
					SecFetchMode:            "cors",
					SecFetchSite:            "cross-site",
					SecFetchUser:            "?1",
					CacheControlMaxAge:      0,
				},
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
