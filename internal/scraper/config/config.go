package config

import (
	"time"
)

type FetcherConfig struct{}

type SimpleConfig struct {
	Timeout      time.Duration `env:"TIMEOUT, default=30s"`
	MaxRedirects int           `env:"MAX_REDIRECTS, default=10"`
}

type HeadlessConfig struct {
	Timeout        time.Duration `env:"TIMEOUT, default=30s"`
	NetworkTimeout time.Duration `env:"NETWORK_TIMEOUT, default=10s"`
	ShowBrowser    bool          `env:"SHOW_BROWSER"`
	RenderImages   bool          `env:"RENDER_IMAGES"`
	ExecutablePath string        `env:"EXECUTABLE"`
	MaxRedirects   int           `env:"MAX_REDIRECTS, default=10"`
}

type DbConnectionConfig struct {
	Username string `env:"USERNAME"`
	Password string `env:"PASSWORD"`
	Database string `env:"DATABASE, default=crawler_cache"`
	Host     string `env:"SERVICE_HOST, default=127.0.0.1"`
	Port     string `env:"SERVICE_PORT, default=27017"`
}

type MetadataOutput string

const (
	MetadataOutputClickhouse MetadataOutput = "clickhouse"
	MetadataOutputLogs       MetadataOutput = "logs"
)

type MetadataConfig struct {
	Output        MetadataOutput     `env:"OUTPUT, default=logs"`
	BatchSize     int                `env:"BATCH_SIZE, default=5000"`
	UnloadTimeout time.Duration      `env:"UNLOAD_TIMEOUT, default=5m"`
	UrlTable      string             `env:"URL_TABLE, default=url_metadata"`
	DomainTable   string             `env:"DOMAIN_TABLE, default=domain_metadata"`
	Connection    DbConnectionConfig `env:", prefix=CONNECTION_"`
}

type Config struct {
	Release        string             `env:"RELEASE, default=unknown:no-commit"`
	EnableDocs     bool               `env:"ENABLE_DOCS, default=true"`
	EnablePprof    bool               `env:"ENABLE_PPROF, default=true"`
	EnableHeadless bool               `env:"ENABLE_HEADLESS, default=true"`
	EnableCache    bool               `env:"ENABLE_CACHE, default=false"`
	Metadata       MetadataConfig     `env:", prefix=METADATA_"`
	Simple         SimpleConfig       `env:", prefix=SIMPLE_"`
	Headless       HeadlessConfig     `env:", prefix=HEADLESS_"`
	Mongo          DbConnectionConfig `env:", prefix=MONGODB_"`
}

var C Config
