package config

import (
	"crawler/internal/cache/storage/stype"

	log "github.com/sirupsen/logrus"
)

type logConfig struct {
	Level        log.Level `yaml:"level"`
	Pretty       bool      `yaml:"pretty"`
	ReportCaller bool      `yaml:"report_caller"`
}

type serverConfig struct {
	Mode            string `yaml:"mode"`
	Host            string `yaml:"host"`
	Port            uint16 `yaml:"port"`
	ShutdownTimeout uint   `yaml:"shutdown_timeout"`
}

type crawlerConfig struct {
	Cache          cacheConfig     `yaml:"cache"`
	Headless       bool            `yaml:"headless"`
	Http           httpConfig      `yaml:"http"`
	HeadlessConfig *headlessConfig `yaml:"headless_config"`
}

type cacheConfig struct {
	Use     bool                   `yaml:"use"`
	Storage stype.CacheStorageType `yaml:"storage"`
}

type httpConfig struct {
	Timeout          int    `yaml:"timeout"`
	KeepAliveTimeout int    `yaml:"keep_alive_timeout"`
	MaxConnections   int    `yaml:"max_connections"`
	HandshakeTimeout int    `yaml:"handshake_timeout"`
	MaxRetries       int    `yaml:"max_retries"`
	UserAgent        string `yaml:"user_agent"`
}

type headlessConfig struct {
	ShowBrowser    bool   `yaml:"show_browser"`
	ExecutablePath string `yaml:"executable"`
}

type appConfig struct {
	Version string        `yaml:"version"`
	Log     logConfig     `yaml:"log"`
	Server  serverConfig  `yaml:"server"`
	Crawler crawlerConfig `yaml:"crawler"`
}
