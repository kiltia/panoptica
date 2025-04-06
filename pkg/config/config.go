package config

import (
	"context"
	"log"

	"github.com/sethvargo/go-envconfig"
	"go.uber.org/zap"
)

type LogConfig struct {
	Level zap.AtomicLevel `env:"LEVEL, default=info" yaml:"level"`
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
	Log    LogConfig    `env:", prefix=LOG_"`
	Server ServerConfig `env:", prefix=SERVER_"`
}

func Load(i any) {
	if err := envconfig.Process(context.Background(), i); err != nil {
		log.Fatal(err)
	}
	log.Printf("Config: %+v\n", i)
}
