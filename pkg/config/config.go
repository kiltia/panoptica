package config

import (
	"go.uber.org/zap"
)

type LogConfig struct {
	Level zap.AtomicLevel `env:"LEVEL, default=info" yaml:"level"`
}

type ServerConfig struct {
	Host                string `env:"HOST, default=0.0.0.0" yaml:"host"`
	Port                int    `env:"PORT, default=8080" yaml:"port"`
	Mode                string `env:"MODE, default=debug" yaml:"mode"`
	ShutdownTimeout     int    `env:"SHUTDOWN_TIMEOUT, default=10" yaml:"shutdown_timeout"`
	EnablePprof         bool   `env:"ENABLE_PPROF, default=true" yaml:"enable_pprof"`
	MaxParallelRequests int    `env:"MAX_PARALLEL_REQUESTS, default=100" yaml:"max_parallel_requests"`
	RequestQueueSize    int    `env:"REQUEST_QUEUE_SIZE, default=10" yaml:"request_queue_size"`
}

type Config struct {
	Log    LogConfig    `env_prefix:"LOG_" yaml:"log"`
	Server ServerConfig `env_prefix:"SERVER_" yaml:"server"`
}

var C Config
