package config

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type serverConfig struct {
	Mode                string `yaml:"mode"`
	Host                string `yaml:"host"`
	Port                uint16 `yaml:"port"`
	ShutdownTimeout     uint   `yaml:"shutdown_timeout"`
	MaxParallelRequests uint   `yaml:"max_parallel_requests"`
	RequestQueueSize    uint   `yaml:"request_queue_size"`
}

type fetcherConfig struct {
	Simple         simpleConfig   `yaml:"simple"`
	EnableHeadless bool           `yaml:"enable_headless"`
	EnableCache    bool           `yaml:"enable_cache"`
	Headless       headlessConfig `yaml:"headless"`
}

type headersConfig struct {
	UserAgent               string `yaml:"user_agent"`
	Accept                  string `yaml:"accept"`
	AcceptEncoding          string `yaml:"accept_encoding"`
	AcceptLanguage          string `yaml:"accept_language"`
	UpgradeInsecureRequests int    `yaml:"upgrade_insecure_requests"`
	SecFetchDest            string `yaml:"sec_fetch_dest"`
	SecFetchMode            string `yaml:"sec_fetch_mode"`
	SecFetchSite            string `yaml:"sec_fetch_site"`
	SecFetchUser            string `yaml:"sec_fetch_user"`
	CacheControlMaxAge      int    `yaml:"cache_control_max_age"`
}

type simpleConfig struct {
	KeepAliveTimeout        int           `yaml:"keep_alive_timeout"`
	MaxConnections          int           `yaml:"max_connections"`
	IgnoreRobotsParseErrors bool          `yaml:"ignore_robots_parse_errors"`
	IgnoreRobotsDelay       bool          `yaml:"ignore_robots_delay"`
	Timeout                 int           `yaml:"timeout"`
	HttpTimeout             int           `yaml:"http_timeout"`
	HandshakeTimeout        int           `yaml:"handshake_timeout"`
	MaxRetries              int           `yaml:"max_retries"`
	MaxRedirects            int           `yaml:"max_redirects"`
	HeadersConfig           headersConfig `yaml:"headers"`
}

type headlessConfig struct {
	Timeout                 int           `yaml:"timeout"`
	ShowBrowser             bool          `yaml:"show_browser"`
	ShowImages              bool          `yaml:"show_images"`
	Incognito               bool          `yaml:"incognito"`
	IgnoreCertificateErrors bool          `yaml:"ignore_certificate_errors"`
	ExecutablePath          string        `yaml:"executable"`
	JsWaitTimeout           int           `yaml:"js_wait_timeout"`
	MaxRedirects            int           `yaml:"max_redirects"`
	HeadersConfig           headersConfig `yaml:"headers"`
}

type mongoConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	DatabaseName   string `yaml:"database_name"`
	Username       string `yaml:"username"`
	Password       string `yaml:"password"`
	RequestTimeout int    `yaml:"timeout"`
}

type encoderConfig struct {
	MessageKey   string               `yaml:"message_key"`
	LevelKey     string               `yaml:"level_key"`
	LevelEncoder zapcore.LevelEncoder `yaml:"level_encoder"`
	TimeKey      string               `yaml:"time_key"`
	TimeEncoder  zapcore.TimeEncoder  `yaml:"time_encoder"`
}

type logConfig struct {
	Level            zap.AtomicLevel `yaml:"level"`
	RestyLevel       zap.AtomicLevel `yaml:"resty_level"`
	Encoding         string          `yaml:"encoding"`
	OutputPaths      []string        `yaml:"output_paths"`
	ErrorOutputPaths []string        `yaml:"error_output_paths"`
	DevMode          bool            `yaml:"dev_mode"`
	EncoderConfig    encoderConfig   `yaml:"encoder_config"`
}

type connectionConfig struct {
	Username string `yaml:"username"`
	Database string `yaml:"database"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
}

type metadataConfig struct {
	Output              string           `yaml:"output"`
	BatchSize           int              `yaml:"batch_size"`
	UnloadTimeout       int              `yaml:"unload_timeout"`
	UrlMetadataTable    string           `yaml:"url_metadata_table"`
	DomainMetadataTable string           `yaml:"domain_metadata_table"`
	Connection          connectionConfig `yaml:"connection"`
}

type discovererConfig struct {
	PathFeatureExtractorPath string  `yaml:"path_feature_extractor_path"`
	TextFeatureExtractorPath string  `yaml:"text_feature_extractor_path"`
	LogisticRegressionPath   string  `yaml:"logistic_regression_path"`
	LogregThreshold          float64 `yaml:"logreg_threshold"`
	UsefulLinkThreshold      int     `yaml:"useful_link_threshold"`
}

type appConfig struct {
	Version     string           `yaml:"version"`
	ApiKeys     []string         `yaml:"api_keys"`
	EnableDocs  bool             `yaml:"enable_docs"`
	EnablePprof bool             `yaml:"enable_pprof"`
	Metadata    metadataConfig   `yaml:"metadata"`
	Log         logConfig        `yaml:"log"`
	Server      serverConfig     `yaml:"server"`
	Fetcher     fetcherConfig    `yaml:"fetcher"`
	Discoverer  discovererConfig `yaml:"discoverer"`
	Mongo       mongoConfig      `yaml:"mongo"`
}
