package tests

import (
	"context"
	"fmt"
	"maps"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const APIKey = "fb26cfe2-e9e3-4096-b577-797567d0e848"

const (
	MongoName      = "mongo"
	RedisName      = "redis"
	ScraperName    = "scraper"
	ExecutorName   = "executor"
	FakeServerName = "fakeserver"
)

func initRedis(
	t *testing.T,
	net *testcontainers.DockerNetwork,
) (nat.Port, error) {
	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "redis:latest",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections"),
		Name:         RedisName,
		Networks:     []string{net.Name},
	}
	redisC, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		},
	)
	testcontainers.CleanupContainer(t, redisC)
	require.NoError(t, err)

	return redisC.MappedPort(ctx, "6379")
}

func initMongo(t *testing.T, net *testcontainers.DockerNetwork) {
	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "mongo:latest",
		ExposedPorts: []string{"27017/tcp"},
		WaitingFor:   wait.ForLog("Waiting for connections"),
		Name:         MongoName,
		Networks:     []string{net.Name},
		Env: map[string]string{
			"MONGO_INITDB_ROOT_USERNAME": "root",
			"MONGO_INITDB_ROOT_PASSWORD": "example",
		},
	}
	mongoC, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		},
	)
	testcontainers.CleanupContainer(t, mongoC)
	require.NoError(t, err)
}

func initScraper(
	t *testing.T,
	net *testcontainers.DockerNetwork,
	routerIP string,
	env ...string,
) (nat.Port, error) {
	defaultEnv := map[string]string{
		"ENABLE_CACHE":     "false",
		"ALLOWED_API_KEYS": APIKey,
	}

	if overrideEnv, err := varToEnv(env...); err != nil {
		return "", err
	} else {
		maps.Copy(defaultEnv, overrideEnv)
	}

	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Context:    "..",
			Dockerfile: "./deploy/Dockerfile.crawler",
		},
		ExposedPorts: []string{"80/tcp"},
		WaitingFor:   wait.ForLog("Server is running"),
		Entrypoint:   []string{"/app/scraper"},
		Networks:     []string{net.Name},
		Name:         ScraperName,
		Env:          defaultEnv,
		HostConfigModifier: func(cfg *container.HostConfig) {
			cfg.ExtraHosts = []string{
				fmt.Sprintf("apple.com:%s", routerIP),
				fmt.Sprintf("aboba.com:%s", routerIP),
				fmt.Sprintf("www.apple.com:%s", routerIP),
				fmt.Sprintf("ibm.com:%s", routerIP),
				fmt.Sprintf("google.com:%s", routerIP),
			}
		},
	}
	scraperC, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		},
	)
	testcontainers.CleanupContainer(t, scraperC)
	require.NoError(t, err)

	return scraperC.MappedPort(ctx, "80")
}

func initFakeServer(
	t *testing.T,
	net *testcontainers.DockerNetwork,
) (string, string) {
	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Context:    "..",
			Dockerfile: "./deploy/Dockerfile.fakeserver",
		},
		ExposedPorts: []string{"80/tcp"},
		Networks:     []string{net.Name},
		Name:         FakeServerName,
	}
	scraperC, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		},
	)
	testcontainers.CleanupContainer(t, scraperC)
	require.NoError(t, err)

	host, _ := scraperC.ContainerIP(ctx)
	port, _ := scraperC.MappedPort(ctx, "80")

	return host, port.Port()
}

func initExecutor(
	t *testing.T,
	net *testcontainers.DockerNetwork,
	routerIP string,
	env ...string,
) (nat.Port, error) {
	defaultEnv := map[string]string{
		"RUNTIME_ENABLE_LLM":     "0",
		"EXECUTOR_SIMPLE_HOST":   "scraper",
		"EXECUTOR_SIMPLE_PORT":   "80",
		"EXECUTOR_HEADLESS_HOST": "scraper",
		"EXECUTOR_HEADLESS_PORT": "80",
	}

	if overrideEnv, err := varToEnv(env...); err != nil {
		return "", err
	} else {
		maps.Copy(defaultEnv, overrideEnv)
	}

	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Context:    "..",
			Dockerfile: "./deploy/Dockerfile.crawler",
		},
		ExposedPorts: []string{"80/tcp"},
		Networks:     []string{net.Name},
		WaitingFor:   wait.ForLog("Server is running"),
		Entrypoint:   []string{"/app/executor"},
		Name:         ExecutorName,
		Env:          defaultEnv,
		HostConfigModifier: func(cfg *container.HostConfig) {
			cfg.ExtraHosts = []string{fmt.Sprintf("www.apple.com:%s", routerIP)}
		},
	}
	executorC, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		},
	)
	testcontainers.CleanupContainer(t, executorC)
	require.NoError(t, err)

	return executorC.MappedPort(ctx, "80")
}
