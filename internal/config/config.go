package config

import (
	"crawler/internal/cache/storage/stype"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

/*
Loads config from a file.

File name is specified in the CONFIG_FILE environment
variable, which is loaded either directly, or using the .env file.
*/
func Load() *Config {
	godotenv.Load() // loaded values have lower priority

	configFile, status := os.LookupEnv("CONFIG_FILE")
	if !status {
		log.Info("`CONFIG_FILE` env variable not set, using default values")
		return Default()
	}

	f, err := os.Open(configFile)
	if err != nil {
		log.WithFields(log.Fields{
			"err":  err,
			"file": configFile,
		}).Fatal("Failed to load application config file")
	}
	defer f.Close()

	var cfg Config
	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		log.WithFields(log.Fields{
			"err": err,
		}).Fatal("Failed to decode config file")
	}
	return &cfg
}

/*
Creates [Config] instance with default values.
*/
func Default() *Config {
	return &Config{
		Log: logConfig{
			Level: log.InfoLevel,
		},
		Server: serverConfig{
			Mode: gin.DebugMode,
			Host: "0.0.0.0",
			Port: 8080,
		},
		Crawler: crawlerConfig{
			Cache: cacheConfig{
				Use:     true,
				Storage: stype.Mongodb,
			},
		},
	}
}
