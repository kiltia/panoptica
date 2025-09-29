// Package config contains specific Executor configuration.
package config

import (
	"fmt"
	"time"
)

type KafkaConfig struct {
	EventsTopic           string `env:"EVENTS_TOPIC, default=orb.executor.events"`
	Broker                string `env:"BROKER, default=kafka:9094"`
	GroupID               string `env:"GROUP_ID, default=crawler.ce.group"`
	InputTopicPartitions  int    `env:"INPUT_TOPIC_PARTITIONS, default=1"`
	InputTopicReplication int    `env:"INPUT_TOPIC_REPLICATION, default=1"`
	ConsumerWorkers       int    `env:"CONSUMER_WORKERS, default=1"`
}

type EventProviderType string

const (
	EventProviderKafka EventProviderType = "kafka"
	EventProviderBare  EventProviderType = "inmemory"
)

type TaskExecutorType string

const (
	TaskExecutorResty TaskExecutorType = "resty"
)

type PubSubProviderType string

const (
	PubSubProviderRedis    PubSubProviderType = "redis"
	PubSubProviderInMemory PubSubProviderType = "inmemory"
)

type StateProviderType string

const (
	StateProviderRedis    StateProviderType = "redis"
	StateProviderInMemory StateProviderType = "inmemory"
)

type StorageProviderType string

const (
	StorageProviderMongo    StorageProviderType = "mongo"
	StorageProviderRedis    StorageProviderType = "redis"
	StorageProviderInMemory StorageProviderType = "inmemory"
)

// TODO(nrydanov): tune these values based on real calculations
type RuntimeConfig struct {
	KafkaConsumerWorkers int `env:"KAFKA_CONSUMER_WORKERS, default=1"`
	// NOTE(nrydanov): Setting defaults to 1000000 to avoid accident deadlock
	// It will be fixed in the future
	IncomingRequestLimit int                 `env:"INCOMING_REQUEST_PARALLELISM, default=1000000"`
	ScraperRequestLimit  int                 `env:"MAX_PARALLEL_REQUESTS, default=1000000"`
	ScraperResponseLimit int                 `env:"SCRAPER_RESPONSE_PARALLELISM, default=1000000"`
	EventProvider        EventProviderType   `env:"EVENT_PROVIDER, default=inmemory"`
	TaskExecutor         TaskExecutorType    `env:"TASK_EXECUTOR, default=resty"`
	PubSubProvider       PubSubProviderType  `env:"PUBSUB_PROVIDER, default=inmemory"`
	StateProvider        StateProviderType   `env:"STATE_PROVIDER, default=inmemory"`
	StorageProvider      StorageProviderType `env:"STORAGE_PROVIDER, default=inmemory"`
	EnableLLM            bool                `env:"ENABLE_LLM, default=false"`
	HandlerTimeout       time.Duration       `env:"HANDLER_TIMEOUT, default=300s"`
	TaskParallelism      int                 `env:"EXECUTOR_TASK_PARALLELISM, default=8"`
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

type ExecutorConfig struct {
	// TODO(nrydanov): Make decisions about naming conventions
	SimpleHost       string        `env:"CRAWLER_SCRAPER_SIMPLE_SERVICE_HOST, default=127.0.0.1"`
	SimplePort       string        `env:"CRAWLER_SCRAPER_SIMPLE_SERVICE_PORT, default=8080"`
	HeadlessHost     string        `env:"CRAWLER_SCRAPER_HEADLESS_SERVICE_HOST, default=127.0.0.1"`
	HeadlessPort     string        `env:"CRAWLER_SCRAPER_HEADLESS_SERVICE_PORT, default=8080"`
	SimpleTimeout    time.Duration `env:"EXECUTOR_SIMPLE_TIMEOUT, default=30s"`
	HeadlessTimeout  time.Duration `env:"EXECUTOR_HEADLESS_TIMEOUT, default=45s"`
	RobotsTxtTimeout time.Duration `env:"EXECUTOR_ROBOTS_TXT_TIMEOUT, default=5s"`
	RequestTimeout   time.Duration `env:"EXECUTOR_REQUEST_TIMEOUT, default=60s"`
	UrlsHardLimit    int           `env:"EXECUTOR_HARD_URL_LIMIT, default=200"`
}

func (c ExecutorConfig) GetSimpleAddress() string {
	return fmt.Sprintf("%s:%s", c.SimpleHost, c.SimplePort)
}

func (c ExecutorConfig) GetHeadlessAddress() string {
	return fmt.Sprintf("%s:%s", c.HeadlessHost, c.HeadlessPort)
}

type MongoConfig struct {
	Username string `env:"USERNAME, default=root"`
	Password string `env:"PASSWORD, default=root"`
	Host     string `env:"SERVICE_HOST, default=mongodb"`
	Port     string `env:"SERVICE_PORT, default=27017"`
}

type DiscovererConfig struct {
	PathFeatureExtractorPath string  `env:"PATH_FEATURE_EXTRACTOR_PATH, default=models/path"`
	TextFeatureExtractorPath string  `env:"TEXT_FEATURE_EXTRACTOR_PATH, default=models/text"`
	LogisticRegressionPath   string  `env:"LOGISTIC_REGRESSION_PATH, default=models/logistic_regression.json"`
	LogregThreshold          float64 `env:"LOGREG_THRESHOLD, default=0.05"`
	UsefulLinkThreshold      int     `env:"USEFUL_LINK_THRESHOLD, default=1"`
}

type OpenAIConfig struct {
	ApiKey  string `env:"API_KEY"`
	BaseUrl string `env:"BASE_URL"`
}

type GeminiConfig struct {
	ApiKey  string        `env:"API_KEY"`
	Timeout time.Duration `env:"TIMEOUT, default=60s"`
}

type Config struct {
	Kafka      KafkaConfig      `env:", prefix=KAFKA_"`
	Discoverer DiscovererConfig `env:", prefix=DISCOVERER_"`
	Runtime    RuntimeConfig    `env:", prefix=RUNTIME_"`
	Redis      RedisConfig      `env:", prefix=REDIS_"`
	Mongo      MongoConfig      `env:", prefix=MONGODB_"`
	Executor   ExecutorConfig
	OpenAI     OpenAIConfig `env:", prefix=OPENAI_"`
	Gemini     GeminiConfig `env:", prefix=GEMINI_"`
}

func (c MongoConfig) GetAddr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}
