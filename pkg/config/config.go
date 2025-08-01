// Package config contains shared configuration data for the project.
package config

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/sethvargo/go-envconfig"
	"go.uber.org/zap"
)

type LogConfig struct {
	Level           zap.AtomicLevel `env:"LEVEL, default=debug"`
	DebugTime       time.Duration   `env:"DEBUG_TIME, default=60s"`
	Active          atomic.Bool     `env:"ACTIVE, default=false"`
	EnableTelemetry bool            `env:"ENABLE_TELEMETRY, default=false"`
}

type ServerConfig struct {
	Host                string `env:"HOST, default=0.0.0.0"`
	Port                int    `env:"PORT, default=80"`
	Mode                string `env:"MODE, default=release"`
	ShutdownTimeout     int    `env:"SHUTDOWN_TIMEOUT, default=10"`
	EnablePprof         bool   `env:"ENABLE_PPROF, default=true"`
	EnableDocs          bool   `env:"ENABLE_DOCS, default=true"`
	RequestQueueSize    int    `env:"REQUEST_QUEUE_SIZE, default=10"`
	MaxParallelRequests int    `env:"MAX_PARALLEL_REQUESTS, default=100"`
}
type RedisConfig struct {
	Host              string        `env:"SERVICE_HOST, default=127.0.0.1"`
	Port              string        `env:"SERVICE_PORT, default=6379"`
	Username          string        `env:"USERNAME"`
	Password          string        `env:"PASSWORD"`
	HeartbeatInterval time.Duration `env:"HEARTBEAT_INTERVAL, default=1s"`
	HeartbeatTimeout  time.Duration `env:"HEARTBEAT_TIMEOUT, default=5s"`
	Expiration        time.Duration `env:"EXPIRATION, default=2m"`
}

func (c RedisConfig) GetAddr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

type DocsConfig struct {
	Title       string `env:"TITLE, default=API"`
	Description string `env:"DESCRIPTION"`
}

type OTelConfig struct {
	Host        string `env:"HOST, default=localhost"`
	Port        uint16 `env:"PORT, default=4317"`
	Secure      bool   `env:"SECURE"`
	ServiceName string `env:"SERVICE_NAME, default=crawler"`
}

type Config struct {
	Release string       `env:"RELEASE, default=unknown"`
	Log     LogConfig    `env:", prefix=LOG_"`
	Server  ServerConfig `env:", prefix=SERVER_"`
	Docs    DocsConfig   `env:", prefix=DOCS_"`
	OTel    OTelConfig   `env:", prefix=OTEL_"`
}

func Load(i any) error {
	return envconfig.Process(context.Background(), i)
}
