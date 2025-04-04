package config

import (
	"go.uber.org/zap"
)

type LogConfig struct {
	Level zap.AtomicLevel `env:"level, default=fatal"`
}

type ServerConfig struct {
	Host            string `env:"host, default=0.0.0.0"`
	Port            int    `env:"port, default=8080"`
	Mode            string `env:"mode, default=debug"`
	ShutdownTimeout int    `env:"shutdown_timeout, default=10"`
	EnablePprof     bool   `env:"enable_pprof, default=true"`
}

type Config struct {
	Log    LogConfig    `env_prefix:"LOG_"`
	Server ServerConfig `env_prefix:"SERVER_"`
}

var C Config
