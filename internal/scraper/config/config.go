// Package config contains configuration models for the Scraper service
package config

import (
	"time"

	"crawler/pkg/dnscache"
)

type FetcherConfig struct{}

type SimpleConfig struct {
	Timeout      time.Duration `env:"TIMEOUT, default=30s"`
	MaxRedirects int           `env:"MAX_REDIRECTS, default=10"`
	UserAgent    string        `env:"USER_AGENT"`
}

type HeadlessConfig struct {
	Timeout        time.Duration `env:"TIMEOUT, default=30s"`
	NetworkTimeout time.Duration `env:"NETWORK_TIMEOUT, default=10s"`
	ShowBrowser    bool          `env:"SHOW_BROWSER"`
	RenderImages   bool          `env:"RENDER_IMAGES"`
	ExecutablePath string        `env:"EXECUTABLE"`
	MaxRedirects   int           `env:"MAX_REDIRECTS, default=10"`
}

type MongoConfig struct {
	Username string `env:"USERNAME"`
	Password string `env:"PASSWORD"`
	Database string `env:"DATABASE, default=crawler_cache"`
	Host     string `env:"SERVICE_HOST, default=127.0.0.1"`
	Port     string `env:"SERVICE_PORT, default=27017"`
}

type ClickhouseConfig struct {
	Username string `env:"USERNAME, default=metadata_ro"`
	Password string `env:"PASSWORD"`
	Database string `env:"DATABASE, default=crawler"`
	Host     string `env:"SERVICE_HOST, default=127.0.0.1"`
	Port     string `env:"SERVICE_PORT, default=9000"`
}

type MetadataOutput string

const (
	MetadataOutputClickhouse MetadataOutput = "clickhouse"
	MetadataOutputLogs       MetadataOutput = "logs"
	MetadataOutputNoop       MetadataOutput = "noop"
)

type MetadataConfig struct {
	Output        MetadataOutput   `env:"OUTPUT, default=noop"`
	BatchSize     int              `env:"BATCH_SIZE, default=5000"`
	UnloadTimeout time.Duration    `env:"UNLOAD_TIMEOUT, default=5m"`
	URLTable      string           `env:"URL_TABLE, default=url_metadata"`
	DomainTable   string           `env:"DOMAIN_TABLE, default=domain_metadata"`
	Connection    ClickhouseConfig `env:", prefix=CONNECTION_"`
}

type Config struct {
	EnableHeadless bool                  `env:"ENABLE_HEADLESS, default=true"`
	EnableCache    bool                  `env:"ENABLE_CACHE, default=false"`
	AllowedAPIKeys []string              `env:"ALLOWED_API_KEYS"`
	DNSCache       dnscache.DNSCacheName `env:"DNS_CACHE, default=noop"`
	Metadata       MetadataConfig        `env:", prefix=METADATA_"`
	Simple         SimpleConfig          `env:", prefix=SIMPLE_"`
	Headless       HeadlessConfig        `env:", prefix=HEADLESS_"`
	Mongo          MongoConfig           `env:", prefix=MONGODB_"`
	Redis          RedisConfig           `env:", prefix=REDIS_"`
}

type RedisConfig struct {
	Host string `env:"SERVICE_HOST, default=127.0.0.1"`
	Port string `env:"SERVICE_PORT, default=6379"`
}

func (c *RedisConfig) GetAddr() string {
	return c.Host + ":" + c.Port
}
