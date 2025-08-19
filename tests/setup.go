package tests

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ory/dockertest"
	"github.com/ory/dockertest/docker"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type initializerFunc func(t *testing.T, pool *dockertest.Pool, networkId string, r *Resources) error

type resourceName string

const (
	Redis    resourceName = "redis"
	Mongo    resourceName = "mongo"
	Scraper  resourceName = "scraper"
	Executor resourceName = "executor"
)

var nameToInit map[resourceName]initializerFunc = map[resourceName]initializerFunc{
	Redis:    initRedis,
	Mongo:    initMongo,
	Scraper:  initScraper,
	Executor: initExecutor,
}

var (
	ErrExecutorNotResponding = errors.New("executor is not responding")
	ErrMongoNotResponding    = errors.New("mongo is not responding")
	ErrRedisNotResponding    = errors.New("redis is not responding")
	ErrScraperNotResponding  = errors.New("scraper is not responding")
)

func SetupEnv(
	t *testing.T,
	resources []resourceName,
) (Resources, error) {
	var err error
	var r Resources
	t.Log("Setting up environment")
	pool, err := dockertest.NewPool("")
	if err != nil {
		return r, err
	}

	err = pool.Client.Ping()

	if err != nil {
		return r, err
	} else {
		t.Log("Docker pool is ready")
		r.Pool = pool
	}
	networkName := "orb-test"
	network, err := createNetwork(networkName, err, pool)

	for _, resource := range resources {
		err = nameToInit[resource](t, pool, network.ID, &r)
		if err != nil {
			return r, fmt.Errorf("failed to initialize %s: %w", resource, err)
		}
	}

	t.Log("Waiting for environment to be ready", EnvWaitTime)
	time.Sleep(EnvWaitTime)

	return r, err
}

func createNetwork(
	networkName string,
	err error,
	pool *dockertest.Pool,
) (*docker.Network, error) {
	// Check if network exists
	network, _ := findNetwork(networkName, pool)
	if network == nil {
		network, err = pool.Client.CreateNetwork(docker.CreateNetworkOptions{
			Name:           networkName,
			Driver:         "bridge",
			CheckDuplicate: true,
		})
	}
	return network, err
}

func findNetwork(
	networkName string,
	pool *dockertest.Pool,
) (*docker.Network, error) {
	networks, err := pool.Client.ListNetworks()
	if err != nil {
		return nil, err
	}
	for _, net := range networks {
		if net.Name == networkName {
			return &net, nil
		}
	}
	return nil, nil
}

func pingService(resource *dockertest.Resource, path string, port string) bool {
	backoff := 1 * time.Second
	ok := false
	for range 3 {
		r, err := http.Get(
			fmt.Sprintf("http://127.0.0.1:%s%s", resource.GetPort(port), path),
		)
		if err == nil && r.StatusCode == http.StatusOK {
			ok = true
			break
		}
		time.Sleep(backoff)
		backoff *= 2
	}

	return ok
}

func initRedis(
	t *testing.T,
	pool *dockertest.Pool,
	networkId string,
	r *Resources,
) error {
	t.Log("Trying to initialize Redis")
	redisResource, err := pool.RunWithOptions(
		&dockertest.RunOptions{
			Name:       "orb-redis",
			Hostname:   "orb-redis",
			Repository: "valkey/valkey",
			Tag:        "8.1.0",
			NetworkID:  networkId,
		}, func(config *docker.HostConfig) {
			config.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
			config.PortBindings = map[docker.Port][]docker.PortBinding{
				"6379/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "6379",
					},
				},
			}
		},
	)
	if err != nil {
		return err
	} else {
		t.Log("Redis is successfully started")
		r.Redis = redisResource
	}
	if err = pool.Retry(func() error {
		t.Log("Checking Redis connection")
		db := redis.NewClient(&redis.Options{
			Addr: fmt.Sprintf("127.0.0.1:%s", redisResource.GetPort("6379/tcp")),
		})

		return db.Ping(context.Background()).Err()
	}); err != nil {
		return ErrRedisNotResponding
	} else {
		t.Log("Redis is ready")
	}

	return nil
}

func initMongo(
	t *testing.T,
	pool *dockertest.Pool,
	networkId string,
	r *Resources,
) error {
	t.Log("Trying to initialize Mongo")

	mongoResource, err := pool.RunWithOptions(
		&dockertest.RunOptions{
			Hostname:   "orb-mongo",
			Name:       "orb-mongo",
			Repository: "mongo",
			Tag:        "7.0.14",
			NetworkID:  networkId,
			Env: []string{
				"MONGO_INITDB_ROOT_USERNAME=root",
				"MONGO_INITDB_ROOT_PASSWORD=root",
			},
			PortBindings: map[docker.Port][]docker.PortBinding{
				"27017/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "27017",
					},
				},
			},
		}, func(hc *docker.HostConfig) {
			hc.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)

	if err != nil {
		return err
	} else {
		t.Log("Mongo is successfully started")
		r.Mongo = mongoResource
	}

	if err = pool.Retry(func() error {
		db, err := mongo.Connect(
			context.Background(),
			options.Client().ApplyURI(
				fmt.Sprintf("mongodb://127.0.0.1:%s", mongoResource.GetPort("27017/tcp")),
			),
		)
		if err != nil {
			t.Fatal(err)
		}

		return db.Ping(context.Background(), nil)
	}); err != nil {
		return ErrMongoNotResponding
	} else {
		t.Log("Mongo is ready")
	}

	return nil
}

func initScraper(
	t *testing.T,
	pool *dockertest.Pool,
	networkId string,
	r *Resources,
) error {
	t.Log("Trying to initialize Scraper")
	buildOpts := &dockertest.BuildOptions{
		Dockerfile: "deploy/Dockerfile.crawler",
		ContextDir: "../",
	}
	scraper, err := pool.BuildAndRunWithBuildOptions(buildOpts,
		&dockertest.RunOptions{
			Hostname:  "orb-scraper",
			Name:      "orb-scraper",
			Tag:       "latest",
			NetworkID: networkId,
			Env: []string{
				"LOG_LEVEL=debug",
				"MONGO_HOST=orb-mongo",
				"ENABLE_CACHE=false",
				"MONGO_PORT=27017",
			},
			Entrypoint: []string{
				"/app/scraper",
			},
			PortBindings: map[docker.Port][]docker.PortBinding{
				"80/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "8012",
					},
				},
			},
			ExposedPorts: []string{"80/tcp"},
		},
		func(hc *docker.HostConfig) {
			hc.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)

	if err != nil {
		return err
	} else {
		t.Log("Scraper is successfully started")
		r.Scraper = scraper
	}

	ok := pingService(scraper, "/ping", "80/tcp")

	if !ok {
		return ErrScraperNotResponding
	} else {
		t.Log("Scraper is ready")
	}

	return nil
}

func initExecutor(
	t *testing.T,
	pool *dockertest.Pool,
	networkId string,
	r *Resources,
) error {
	t.Log("Trying to initialize Executor")
	buildOpts := &dockertest.BuildOptions{
		Dockerfile: "deploy/Dockerfile.crawler",
		ContextDir: "../",
	}

	executor, err := pool.BuildAndRunWithBuildOptions(buildOpts,
		&dockertest.RunOptions{
			Hostname:  "orb-executor",
			Name:      "orb-executor",
			Tag:       "latest",
			NetworkID: networkId,
			Env: []string{
				"LOG_LEVEL=debug",
				"MONGODB_SERVICE_HOST=orb-mongo",
				"MONGODB_SERVICE_PORT=27017",
				"MONGODB_USERNAME=root",
				"MONGODB_PASSWORD=root",
				"REDIS_SERVICE_HOST=orb-redis",
				"REDIS_SERVICE_PORT=6379",
				"REDIS_USERNAME=",
				"REDIS_PASSWORD=",
				"CRAWLER_SCRAPER_SIMPLE_SERVICE_HOST=orb-scraper",
				"CRAWLER_SCRAPER_SIMPLE_SERVICE_PORT=80",
				"CRAWLER_SCRAPER_HEADLESS_SERVICE_HOST=orb-scraper",
				"CRAWLER_SCRAPER_HEADLESS_SERVICE_PORT=80",
				"RUNTIME_ENABLE_LLM=false",
				"RUNTIME_STATE_PROVIDER=redis",
				"RUNTIME_STORAGE_PROVIDER=mongo",
			},
			Entrypoint: []string{
				"/app/executor",
			},
			PortBindings: map[docker.Port][]docker.PortBinding{
				"80/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "8080",
					},
				},
			},
			ExposedPorts: []string{"80/tcp"},
		},
		func(hc *docker.HostConfig) {
			hc.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)

	if err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	} else {
		t.Log("Executor is successfully started")
		r.Executor = executor
	}

	ok := pingService(executor, "/ping", "80/tcp")

	if !ok {
		return ErrExecutorNotResponding
	} else {
		t.Log("Executor is ready")
	}

	return nil
}

const EnvWaitTime = time.Second * 5

type Resources struct {
	Pool     *dockertest.Pool
	Redis    *dockertest.Resource
	Mongo    *dockertest.Resource
	Scraper  *dockertest.Resource
	Executor *dockertest.Resource
}

func (r *Resources) Close(t *testing.T) {
	t.Log("Freeing resources")
	for _, resource := range []*dockertest.Resource{r.Redis, r.Mongo, r.Scraper, r.Executor} {
		if resource != nil {
			if err := r.Pool.Purge(resource); err != nil {
				t.Log(err)
			} else {
				t.Log(resource.Container.Name, "is purged")
			}
		}
	}
}
