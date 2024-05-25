package config

import (
	"crawler/internal/cache/storage/stype"

	log "github.com/sirupsen/logrus"
)

type logConfig struct {
	Level log.Level `yaml:"level"`
}

type serverConfig struct {
	Mode string `yaml:"mode"`
	Host string `yaml:"host"`
	Port int16  `yaml:"port"`
}

type crawlerConfig struct {
	Cache cacheConfig
}

type cacheConfig struct {
	Use     bool             `yaml:"use"`
	Storage stype.CacheStorageType `yaml:"storage"`
}

type Config struct {
	Log     logConfig     `yaml:"log"`
	Server  serverConfig  `yaml:"server"`
	Crawler crawlerConfig `yaml:"crawler"`
}
