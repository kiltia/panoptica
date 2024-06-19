package config

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type serverConfig struct {
	Mode            string `yaml:"mode"`
	Host            string `yaml:"host"`
	Port            uint16 `yaml:"port"`
	ShutdownTimeout uint   `yaml:"shutdown_timeout"`
}

type fetcherConfig struct {
	Simple         simpleConfig   `yaml:"simple"`
	EnableHeadless bool           `yaml:"enable_headless"`
	Headless       headlessConfig `yaml:"headless"`
}

type simpleConfig struct {
	IgnoreRobotsTxt   bool   `yaml:"ignore_robots_txt"`
	IgnoreRobotsDelay bool   `yaml:"ignore_robots_delay"`
	Timeout           int    `yaml:"timeout"`
	HttpTimeout       int    `yaml:"http_timeout"`
	KeepAliveTimeout  int    `yaml:"keep_alive_timeout"`
	MaxConnections    int    `yaml:"max_connections"`
	HandshakeTimeout  int    `yaml:"handshake_timeout"`
	MaxRetries        int    `yaml:"max_retries"`
	UserAgent         string `yaml:"user_agent"`
	MaxRedirects      int    `yaml:"max_redirects"`
}

type headlessConfig struct {
	Timeout                 int    `yaml:"timeout"`
	ShowBrowser             bool   `yaml:"show_browser"`
	ShowImages              bool   `yaml:"show_images"`
	Incognito               bool   `yaml:"incognito"`
	IgnoreCertificateErrors bool   `yaml:"ignore_certificate_errors"`
	ExecutablePath          string `yaml:"executable"`
	JsWaitTimeout           int    `yaml:"js_wait_timeout"`
	MaxRedirects            int    `yaml:"max_redirects"`
	UserAgent               string `yaml:"user_agent"`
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
	Encoding         string          `yaml:"encoding"`
	OutputPaths      []string        `yaml:"output_paths"`
	ErrorOutputPaths []string        `yaml:"error_output_paths"`
	DevMode          bool            `yaml:"dev_mode"`
	EncoderConfig    encoderConfig   `yaml:"encoder_config"`
}

type appConfig struct {
	Version string        `yaml:"version"`
	ApiKey  string        `yaml:"api_key"`
	Log     logConfig     `yaml:"log"`
	Server  serverConfig  `yaml:"server"`
	Fetcher fetcherConfig `yaml:"fetcher"`
	Mongo   mongoConfig   `yaml:"mongo"`
}
