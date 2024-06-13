package config

import (
	"go.uber.org/zap/zapcore"
)

type logConfig struct {
	Level        zapcore.Level `yaml:"level"`
	Pretty       bool          `yaml:"pretty"`
	ReportCaller bool          `yaml:"report_caller"`
}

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
	Timeout        int    `yaml:"timeout"         json:"timeout"`
	ShowBrowser    bool   `yaml:"show_browser"    json:"show_browser"`
	ShowImages     bool   `yaml:"show_images"     json:"show_images"`
	Incognito      bool   `yaml:"incognito"       json:"incognito"`
	ExecutablePath string `yaml:"executable"      json:"executable"`
	JsWaitTimeout  int    `yaml:"js_wait_timeout" json:"js_wait_timeout"`
	MaxRedirects   int    `yaml:"max_redirects"   json:"max_redirects"`
	UserAgent      string `yaml:"user_agent"`
}

type mongoConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	DatabaseName   string `yaml:"database_name"`
	Username       string `yaml:"username"`
	Password       string `yaml:"password"`
	RequestTimeout int    `yaml:"timeout"`
}

type appConfig struct {
	Version string        `yaml:"version"`
	ApiKey  string        `yaml:"api_key"`
	Log     logConfig     `yaml:"log"`
	Server  serverConfig  `yaml:"server"`
	Fetcher fetcherConfig `yaml:"fetcher"`
	Mongo   mongoConfig   `yaml:"mongo"`
}
