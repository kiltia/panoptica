package config

import (
	"context"
	"crawler/pkg/config"
	"log"
	"time"

	"github.com/sethvargo/go-envconfig"
	"go.uber.org/zap"
)

type Config struct {
	Version     string              `env:"VERSION, default=dev"`
	ApiKeys     []string            `env:"API_KEYS"`
	EnableDocs  bool                `env:"ENABLE_DOCS, default=true"`
	EnablePprof bool                `env:"ENABLE_PPROF, default=true"`
	Metadata    MetadataConfig      `env:", prefix=METADATA_"`
	Log         config.LogConfig    `env:", prefix=LOG_"`
	Server      config.ServerConfig `env:", prefix=SERVER_"`
	Fetcher     FetcherConfig       `env:", prefix=FETCHER_"`
	Mongo       MongoConfig         `env:", prefix=MONGODB_"`
}

type FetcherConfig struct {
	Simple         SimpleConfig   `env:", prefix=SIMPLE_"`
	Headless       HeadlessConfig `env:", prefix=HEADLESS_"`
	EnableHeadless bool           `env:"ENABLE_HEADLESS, default=false"`
	EnableCache    bool           `env:"ENABLE_CACHE, default=false"`
}

type HeadersConfig struct {
	UserAgent               string `env:"USER_AGENT, default=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36"`
	Accept                  string `env:"ACCEPT, default=text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8"`
	AcceptEncoding          string `env:"ACCEPT_ENCODING, default=gzip, deflate"`
	AcceptLanguage          string `env:"ACCEPT_LANGUAGE, default=en-US,en;q=0.9"`
	UpgradeInsecureRequests int    `env:"UPGRADE_INSECURE_REQUESTS, default=1"`
	SecFetchDest            string `env:"SEC_FETCH_DEST, default=document"`
	SecFetchMode            string `env:"SEC_FETCH_MODE, default=navigate"`
	SecFetchSite            string `env:"SEC_FETCH_SITE, default=none"`
	SecFetchUser            string `env:"SEC_FETCH_USER, default=?1"`
	CacheControlMaxAge      int    `env:"CACHE_CONTROL_MAX_AGE, default=60"`
}

type SimpleConfig struct {
	KeepAliveTimeout        time.Duration `env:"KEEP_ALIVE_TIMEOUT, default=30s"`
	MaxConnections          int           `env:"MAX_CONNECTIONS, default=100"`
	IgnoreRobotsParseErrors bool          `env:"IGNORE_ROBOTS_PARSE_ERRORS, default=true"`
	IgnoreRobotsDelay       bool          `env:"IGNORE_ROBOTS_DELAY, default=false"`
	Timeout                 time.Duration `env:"TIMEOUT, default=60s"`
	HttpTimeout             time.Duration `env:"HTTP_TIMEOUT, default=30s"`
	HandshakeTimeout        time.Duration `env:"HANDSHAKE_TIMEOUT, default=10s"`
	MaxRetries              int           `env:"MAX_RETRIES, default=3"`
	MaxRedirects            int           `env:"MAX_REDIRECTS, default=10"`
	HeadersConfig           HeadersConfig `env:", prefix=HEADERS_"`
}

type HeadlessConfig struct {
	Timeout                 time.Duration `env:"TIMEOUT, default=40s"`
	ShowBrowser             bool          `env:"SHOW_BROWSER, default=false"`
	ShowImages              bool          `env:"SHOW_IMAGES, default=false"`
	Incognito               bool          `env:"INCOGNITO, default=false"`
	IgnoreCertificateErrors bool          `env:"IGNORE_CERTIFICATE_ERRORS, default=true"`
	ExecutablePath          string        `env:"EXECUTABLE_PATH"`
	JsWaitTimeout           time.Duration `env:"JS_WAIT_TIMEOUT, default=10s"`
	MaxRedirects            int           `env:"MAX_REDIRECTS, default=10"`
	HeadersConfig           HeadersConfig `env:", prefix=HEADERS_"`
}

type MongoConfig struct {
	Host           string        `env:"HOST, default=localhost"`
	Port           int           `env:"PORT, default=27017"`
	DatabaseName   string        `env:"DATABASE_NAME, default=crawler_cache"`
	Username       string        `env:"USERNAME, default=mongoadmin"`
	Password       string        `env:"PASSWORD, default=secret"`
	RequestTimeout time.Duration `env:"TIMEOUT, default=5s"`
}

type LogConfig struct {
	Level zap.AtomicLevel `env:"LEVEL, default=info"`
}

type MetadataConfig struct {
	Output              string           `env:"OUTPUT, default=mongo"`
	BatchSize           int              `env:"BATCH_SIZE, default=5000"`
	UnloadTimeout       time.Duration    `env:"UNLOAD_TIMEOUT, default=30s"`
	UrlMetadataTable    string           `env:"URL_METADATA_TABLE, default=url_metadata"`
	DomainMetadataTable string           `env:"DOMAIN_METADATA_TABLE, default=domain_metadata"`
	Connection          ConnectionConfig `env:", prefix=CONNECTION_"`
}

type ConnectionConfig struct {
	Username string `env:"USERNAME, default=mongoadmin"`
	Database string `env:"DATABASE, default=metadata"`
	Password string `env:"PASSWORD, default=secret"`
	Host     string `env:"HOST, default=localhost"`
	Port     string `env:"PORT, default=27017"`
}

type DiscovererConfig struct {
	PathFeatureExtractorPath string  `env:"PATH_FEATURE_EXTRACTOR_PATH, required"`
	TextFeatureExtractorPath string  `env:"TEXT_FEATURE_EXTRACTOR_PATH, required"`
	LogisticRegressionPath   string  `env:"LOGISTIC_REGRESSION_PATH, required"`
	LogregThreshold          float64 `env:"LOGREG_THRESHOLD, default=0.05"`
	UsefulLinkThreshold      int     `env:"USEFUL_LINK_THRESHOLD, default=1"`
}

var C Config

func Load() {
	if err := envconfig.Process(context.Background(), &C); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
}
