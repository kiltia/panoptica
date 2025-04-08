package config

import (
	"context"
	"log"
	"time"

	"crawler/pkg/config"

	"github.com/sethvargo/go-envconfig"
)

type KafkaConfig struct {
	EventsTopic           string `env:"EVENTS_TOPIC, default=orb.executor.events"`
	Broker                string `env:"BROKER, default=localhost:9094"`
	GroupID               string `env:"GROUP_ID, default=crawler.ce.group"`
	InputTopicPartitions  int    `env:"INPUT_TOPIC_PARTITIONS, default=1"`
	InputTopicReplication int    `env:"INPUT_TOPIC_REPLICATION, default=1"`
}

type BufferConfig struct {
	MaxRequests int `env:"MAX_REQUESTS, default=1000"`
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

type StorageProviderType string

const (
	StorageProviderMongo StorageProviderType = "mongo"
)

// TODO(nrydanov): tune these values based on real calculations
type RuntimeConfig struct {
	KafkaConsumerWorkers   int                 `env:"KAFKA_CONSUMER_WORKERS, default=1"`
	IncomingRequestWorkers int                 `env:"INCOMING_REQUEST_WORKERS, default=1"`
	MaxParallelRequests    int                 `env:"MAX_PARALLEL_REQUESTS, default=1"`
	CrawlerResponseWorkers int                 `env:"CRAWLER_RESPONSE_WORKERS, default=1"`
	ChannelBufferSize      int                 `env:"CHANNEL_BUFFER_SIZE, default=1000"`
	EventProvider          EventProviderType   `env:"EVENT_PROVIDER, default=bare"`
	TaskExecutor           TaskExecutorType    `env:"TASK_EXECUTOR, default=resty"`
	PubSubProvider         PubSubProviderType  `env:"PUBSUB_PROVIDER, default=redis"`
	StateProvider          StateProviderType   `env:"STATE_PROVIDER, default=redis"`
	StorageProvider        StorageProviderType `env:"STORAGE_PROVIDER, default=mongo"`
	HandlerTimeout         time.Duration       `env:"HANDLER_TIMEOUT, default=240s"`
}

type RedisConfig struct {
	Host              string        `env:"HOST, default=orb-redis:6379"`
	HeartbeatInterval time.Duration `env:"HEARTBEAT_INTERVAL, default=1s"`
	HeartbeatTimeout  time.Duration `env:"HEARTBEAT_TIMEOUT, default=5s"`
	Expiration        time.Duration `env:"EXPIRATION, default=10m"`
}

type HttpConfig struct {
	SimpleAddress   string        `env:"SIMPLE_ADDR, default=http://orb-scraper:8012/parse"`
	HeadlessAddress string        `env:"HEADLESS_ADDR, default=http://orb-scraper:8012/parse"`
	SimpleTimeout   time.Duration `env:"SIMPLE_TIMEOUT, default=30s"`
	HeadlessTimeout time.Duration `env:"HEADLESS_TIMEOUT, default=45s"`
	RequestTimeout  time.Duration `env:"REQUEST_TIMEOUT, default=60s"`
}

type MongoConfig struct {
	ConnectionString string `env:"CONNECTION_STRING, default=mongodb://orb-mongo:27017"`
}

type StorageConfig struct {
	Mongo MongoConfig `env:", prefix=MONGO_"`
}

type DiscovererConfig struct {
	PathFeatureExtractorPath string  `env:"PATH_FEATURE_EXTRACTOR_PATH, default=models/path"`
	TextFeatureExtractorPath string  `env:"TEXT_FEATURE_EXTRACTOR_PATH, default=models/text"`
	LogisticRegressionPath   string  `env:"LOGISTIC_REGRESSION_PATH, default=models/logistic_regression.json"`
	LogregThreshold          float64 `env:"LOGREG_THRESHOLD, default=0.05"`
	UsefulLinkThreshold      int     `env:"USEFUL_LINK_THRESHOLD, default=1"`
}

type Config struct {
	Kafka      KafkaConfig         `env:", prefix=KAFKA_"`
	Log        config.LogConfig    `env:", prefix=LOG_"`
	Http       HttpConfig          `env:", prefix=HTTP_"`
	Server     config.ServerConfig `env:", prefix=SERVER_"`
	Discoverer DiscovererConfig    `env:", prefix=DISCOVERER_"`
	Runtime    RuntimeConfig       `env:", prefix=RUNTIME_"`
	Redis      RedisConfig         `env:", prefix=REDIS_"`
	Storage    StorageConfig       `env:", prefix=STORAGE_"`
}

var C Config

func Load() {
	if err := envconfig.Process(context.Background(), &C); err != nil {
		log.Fatal(err)
	}
	log.Printf("Config: %+v\n", C)
}
