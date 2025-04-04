package config

import (
	"go.uber.org/zap"
)

type LogConfig struct {
	Level zap.AtomicLevel `env:"LEVEL, default=info"`
}

type ServerConfig struct {
	Host                string `env:"HOST, default=0.0.0.0"`
	Port                int    `env:"PORT, default=8080"`
	Mode                string `env:"MODE, default=debug"`
	ShutdownTimeout     int    `env:"SHUTDOWN_TIMEOUT, default=10"`
	EnablePprof         bool   `env:"ENABLE_PPROF, default=true"`
	MaxParallelRequests int    `env:"MAX_PARALLEL_REQUESTS, default=100"`
	RequestQueueSize    int    `env:"REQUEST_QUEUE_SIZE, default=10"`
}

type Config struct {
	Log    LogConfig    `env_prefix:"LOG_"`
	Server ServerConfig `env_prefix:"SERVER_"`
}

var C Config
