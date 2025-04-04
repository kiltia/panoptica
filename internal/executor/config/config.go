package config

import (
	"context"
	"log"
	"time"

	"crawler/pkg/config"
	"github.com/sethvargo/go-envconfig"
)

type loggingConfig struct {
	Level string `env:"level, default=fatal"`
}

type KafkaConfig struct {
	EventsTopic           string `env:"events_topic, default=orb.executor.events"`
	Broker                string `env:"broker, default=localhost:9094"`
	GroupID               string `env:"group_id, default=crawler.ce.group"`
	InputTopicPartitions  int    `env:"input_topic_partitions, default=1"`
	InputTopicReplication int    `env:"input_topic_replication, default=1"`
}

type BufferConfig struct {
	MaxRequests int `env:"max_requests, default=1000"`
}

type EventProviderType string

const (
	EventProviderKafka EventProviderType = "kafka"
	EventProviderBare  EventProviderType = "bare"
)

type TaskExecutorType string

const (
	TaskExecutorResty TaskExecutorType = "resty"
)

type PubSubProviderType string

const (
	PubSubProviderRedis PubSubProviderType = "redis"
)

type StateProviderType string

const (
	StateProviderRedis StateProviderType = "redis"
)

// TODO(nrydanov): tune these values based on real calculations
type RuntimeConfig struct {
	KafkaConsumerWorkers   int                `env:"kafka_consumer_workers, default=1"`
	IncomingRequestWorkers int                `env:"incoming_request_workers, default=100"`
	MaxParallelRequests    int                `env:"max_parallel_requests, default=1000"`
	CrawlerResponseWorkers int                `env:"crawler_response_workers, default=100"`
	ChannelBufferSize      int                `env:"channel_buffer_size, default=1000"`
	EventProvider          EventProviderType  `env:"event_provider, default=bare"`
	TaskExecutor           TaskExecutorType   `env:"task_executor, default=resty"`
	PubSubProvider         PubSubProviderType `env:"pubsub_provider, default=redis"`
	StateProvider          StateProviderType  `env:"state_provider, default=redis"`
	HandlerTimeout         time.Duration      `env:"handler_timeout, default=240s"`
}

type RedisConfig struct {
	Host              string        `env:"host, default=localhost:8080"`
	HeartbeatInterval time.Duration `env:"heartbeat_interval, default=1s"`
	HeartbeatTimeout  time.Duration `env:"heartbeat_timeout, default=5s"`
	Expiration        time.Duration `env:"expiration, default=10m"`
}

type HttpConfig struct {
	SimpleAddress   string        `env:"simple_addr, default=http://localhost:8012/parse"`
	HeadlessAddress string        `env:"headless_addr, default=http://localhost:8012/parse"`
	SimpleTimeout   time.Duration `env:"simple_timeout, default=30s"`
	HeadlessTimeout time.Duration `env:"headless_timeout, default=45s"`
	RequestTimeout  time.Duration `env:"request_timeout, default=60s"`
}

type DiscovererConfig struct {
	PathFeatureExtractorPath string  `env:"path_feature_extractor_path, default=models/path"`
	TextFeatureExtractorPath string  `env:"text_feature_extractor_path, default=models/text"`
	LogisticRegressionPath   string  `env:"logistic_regression_path, default=models/logistic_regression.json"`
	LogregThreshold          float64 `env:"logreg_threshold, default=0.05"`
	UsefulLinkThreshold      int     `env:"useful_link_threshold, default=1"`
}

type Config struct {
	Kafka      KafkaConfig         `env:", prefix=kafka_"`
	Log        config.LogConfig    `env:", prefix=log_"`
	Http       HttpConfig          `env:", prefix=http_"`
	Server     config.ServerConfig `env:", prefix=server_"`
	Discoverer DiscovererConfig    `env:", prefix=discoverer_"`
	Runtime    RuntimeConfig       `env:", prefix=runtime_"`
	Redis      RedisConfig         `env:", prefix=redis_"`
}

var C Config

func LoadConfig(ctx context.Context) {
	if err := envconfig.Process(ctx, &C); err != nil {
		log.Fatal(err)
	}
	log.Printf("Config: %+v\n", C)
}
