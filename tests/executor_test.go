package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ory/dockertest"
	"github.com/ory/dockertest/docker"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
)

type initializerFunc func(t *testing.T, pool *dockertest.Pool, networkId string, r *Resources, assertFails bool)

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

func createNetwork(networkName string, err error, pool *dockertest.Pool) (*docker.Network, error) {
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

func findNetwork(networkName string, pool *dockertest.Pool) (*docker.Network, error) {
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
		r, err := http.Get(fmt.Sprintf("http://127.0.0.1:%s%s", resource.GetPort(port), path))
		if err == nil && r.StatusCode == http.StatusOK {
			ok = true
			break
		}
		time.Sleep(backoff)
		backoff *= 2
	}

	return ok
}

const EnvWaitTime = time.Second * 2

func initRedis(t *testing.T, pool *dockertest.Pool, networkId string, r *Resources, assertFails bool) {
	t.Log("Trying to initialize Redis")
	redisResource, err := pool.RunWithOptions(
		&dockertest.RunOptions{
			Name:       "orb-redis",
			Hostname:   "orb-redis",
			Repository: "dragonflydb/dragonfly",
			Tag:        "v1.27.1",
			NetworkID:  networkId,
		}, func(config *docker.HostConfig) {
			config.AutoRemove = true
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
		t.Fatal(err)
	} else {
		t.Log("Redis is successfully started")
		r.Redis = redisResource
	}
	if err = pool.Retry(func() error {
		db := redis.NewClient(&redis.Options{
			Addr: fmt.Sprintf("127.0.0.1:%s", redisResource.GetPort("6379/tcp")),
		})

		return db.Ping(context.Background()).Err()
	}); err != nil {
		if assertFails {
			t.Fatal("Can't establish connection to Redis", err)
		}
	} else {
		t.Log("Redis is ready")
	}
}

func initMongo(t *testing.T, pool *dockertest.Pool, networkId string, r *Resources, assertFails bool) {
	t.Log("Trying to initialize Mongo")

	mongoResource, err := pool.RunWithOptions(
		&dockertest.RunOptions{
			Hostname:   "orb-mongo",
			Repository: "mongo",
			Tag:        "8.0.6",
			NetworkID:  networkId,
			PortBindings: map[docker.Port][]docker.PortBinding{
				"27017/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "27017",
					},
				},
				"27018/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "27018",
					},
				},
			},
		}, func(hc *docker.HostConfig) {
			hc.AutoRemove = true
			hc.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)

	if err != nil {
		t.Fatal(err)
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
		if assertFails {
			t.Fatal("Can't establish connection to Mongo", err)
		}
	} else {
		t.Log("Mongo is ready")
	}
}

func initScraper(t *testing.T, pool *dockertest.Pool, networkId string, r *Resources, assertFails bool) {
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
			Env: nil,
			Entrypoint: []string{
				"/app/scraper",
			},
			PortBindings: map[docker.Port][]docker.PortBinding{
				"8080/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "8012",
					},
				},
			},
			ExposedPorts: []string{"8080/tcp"},
		},
		func(hc *docker.HostConfig) {
			hc.AutoRemove = true
			hc.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)

	if err != nil {
		t.Fatal(err)
	} else {
		t.Log("Scraper is successfully started")
		r.Scraper = scraper
	}

	ok := pingService(scraper, "/ping", "8080/tcp")

	if !ok {
		if assertFails {
			t.Fatal("Scraper is not responding")
		}
	} else {
		t.Log("Scraper is ready")
	}

}

func initExecutor(t *testing.T, pool *dockertest.Pool, networkId string, r *Resources, assertFails bool) {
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
			Env:       []string{},
			Entrypoint: []string{
				"/app/executor",
			},
			PortBindings: map[docker.Port][]docker.PortBinding{
				"8080/tcp": {
					{
						HostIP:   "127.0.0.1",
						HostPort: "8080",
					},
				},
			},
			ExposedPorts: []string{"8080/tcp"},
		},
		func(hc *docker.HostConfig) {
			hc.AutoRemove = true
			hc.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)

	if err != nil {
		t.Fatal(err)
	} else {
		t.Log("Executor is successfully started")
		r.Executor = executor
	}

	ok := pingService(executor, "/ping", "8080/tcp")

	if !ok {
		if assertFails {
			assert.True(t, ok, "Executor is not responding")
		}
	} else {
		t.Log("Executor is ready")
	}
}

func setupEnv(t *testing.T, resources []resourceName, assertFails bool) (Resources, error) {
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
		nameToInit[resource](t, pool, network.ID, &r, assertFails)
	}

	t.Log("Waiting for environment to be ready", EnvWaitTime)
	time.Sleep(EnvWaitTime)

	return r, err
}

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

const TestTimeout = time.Second * 20

type ResourceMap struct {
	Redis    bool
	Mongo    bool
	Scraper  bool
	Executor bool
}

func TestValidationError(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Redis, Mongo, Scraper, Executor},
		true,
	)
	defer r.Close(t)
	client := http.Client{Timeout: TestTimeout}
	resp, err := client.Get("http://127.0.0.1:8012/parse")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatal("expected 422")
	}

}

func TestDeadRedis(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Mongo, Scraper, Executor},
		false,
	)
	defer r.Close(t)
	if err != nil {
		r.Close(t)
		t.Fatal(err)
	}

	ok := pingService(r.Executor, "/ping", "8080/tcp")
	assert.Equal(
		t,
		false,
		ok,
		"executor should be dead because of redis",
		r.Executor.Container.State.String(),
	)
}

func TestDeadMongo(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Redis, Scraper, Executor},
		false,
	)
	defer r.Close(t)
	if err != nil {
		t.Fatal(err)
	}

	ok := pingService(r.Executor, "/ping", "8012/tcp")
	assert.Equal(
		t,
		false,
		ok,
		"executor should be dead because of mongo",
	)
}

func TestSimple(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Redis, Mongo, Scraper, Executor},
		true,
	)
	defer r.Close(t)
	client := http.Client{Timeout: time.Second * 30}

	resp, err := client.Get(
		"http://127.0.0.1:8012/parse?url=https://www.google.com",
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHeadless(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Redis, Mongo, Scraper, Executor},
		true,
	)
	defer r.Close(t)
	client := http.Client{Timeout: time.Second * 30}

	resp, err := client.Get(
		"http://127.0.0.1:8012/parse?url=https://www.google.com&headless=true",
	)

	if err != nil {
		t.Fatal(err)
	}

	time.Sleep(time.Second * 7200)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
