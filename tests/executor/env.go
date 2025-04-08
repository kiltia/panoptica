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
)

const EnvWaitTime = time.Second * 2

func setupEnv(t *testing.T, resourceMap ResourceMap, assertFails bool) (Resources, error) {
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

	if resourceMap.Redis {
		redisResource, err := pool.RunWithOptions(
			&dockertest.RunOptions{
				Name:       "orb-redis",
				Hostname:   "orb-redis",
				Repository: "dragonflydb/dragonfly",
				Tag:        "v1.27.1",
				NetworkID:  network.ID,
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
				Addr: fmt.Sprintf("localhost:%s", redisResource.GetPort("6379/tcp")),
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
	if resourceMap.Mongo {
		mongoResource, err := pool.RunWithOptions(
			&dockertest.RunOptions{
				Hostname:   "orb-mongo",
				Repository: "mongo",
				Tag:        "8.0.6",
				NetworkID:  network.ID,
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
					fmt.Sprintf("mongodb://localhost:%s", mongoResource.GetPort("27017/tcp")),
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

	buildOpts := &dockertest.BuildOptions{
		Dockerfile: "deploy/Dockerfile.crawler",
		ContextDir: "../../",
	}

	if resourceMap.Scraper {
		scraper, err := pool.BuildAndRunWithBuildOptions(buildOpts,
			&dockertest.RunOptions{
				Hostname:  "orb-scraper",
				Name:      "orb-scraper",
				Tag:       "latest",
				NetworkID: network.ID,
				Env: []string{
					"CONFIG_FILE=config.yaml",
				},
				Entrypoint: []string{
					"/app/scraper",
				},
				PortBindings: map[docker.Port][]docker.PortBinding{
					"8012/tcp": {
						{
							HostIP:   "127.0.0.1",
							HostPort: "8012",
						},
					},
				},
				ExposedPorts: []string{"8012/tcp"},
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

		ok := pingService(scraper, "/ping", "8012/tcp")

		if !ok {
			if assertFails {
				t.Fatal("Scraper is not responding")
			}
		} else {
			t.Log("Scraper is ready")
		}

	}

	if resourceMap.Executor {
		executor, err := pool.BuildAndRunWithBuildOptions(buildOpts,
			&dockertest.RunOptions{
				Hostname:  "orb-executor",
				Name:      "orb-executor",
				Tag:       "latest",
				NetworkID: network.ID,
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

