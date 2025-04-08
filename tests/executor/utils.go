package tests

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ory/dockertest"
	"github.com/ory/dockertest/docker"
)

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
		r, err := http.Get(fmt.Sprintf("http://localhost:%s%s", resource.GetPort(port), path))
		if err == nil && r.StatusCode == http.StatusOK {
			ok = true
			break
		}
		time.Sleep(backoff)
		backoff *= 2
	}

	return ok
}
