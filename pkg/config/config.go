// Package config contains shared configuration data for the project.
package config

import (
	"context"
	"encoding/json"
	"log"
	"sync/atomic"
	"time"

	"github.com/sethvargo/go-envconfig"
	"go.uber.org/zap"
)

type LogConfig struct {
	Level     zap.AtomicLevel `env:"LEVEL, default=debug"`
	DebugTime time.Duration   `env:"DEBUG_TIME, default=60s"`
	Active    atomic.Bool     `env:"ACTIVE, default=false"`
}

type ServerConfig struct {
	Host                string `env:"HOST, default=0.0.0.0"`
	Port                int    `env:"PORT, default=80"`
	Mode                string `env:"MODE, default=release"`
	ShutdownTimeout     int    `env:"SHUTDOWN_TIMEOUT, default=10"`
	EnablePprof         bool   `env:"ENABLE_PPROF, default=true"`
	EnableDocs          bool   `env:"ENABLE_DOCS, default=true"`
	MaxParallelRequests int    `env:"MAX_PARALLEL_REQUESTS, default=100"`
	RequestQueueSize    int    `env:"REQUEST_QUEUE_SIZE, default=10"`
}

type DocsConfig struct {
	Title       string `env:"TITLE, default=API"`
	Description string `env:"DESCRIPTION"`
}

type Config struct {
	Release string       `env:"RELEASE, default=unknown"`
	Log     LogConfig    `env:", prefix=LOG_"`
	Server  ServerConfig `env:", prefix=SERVER_"`
	Docs    DocsConfig   `env:", prefix=DOCS_"`
}

func Load(i any) error {
	if err := envconfig.Process(context.Background(), i); err != nil {
		return err
	}
	text, _ := json.MarshalIndent(i, "", "\t")
	log.Println(string(text))
	return nil
}
