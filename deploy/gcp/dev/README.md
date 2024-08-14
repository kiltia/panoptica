# How to deploy and use *dev* configuration in minikube?

## Before you start

Please, make sure your minikube instance is using the Docker
driver. Other driver configurations weren't tested and are not guaranteed
to work properly.

Typically, you would start your minikube instance using this command:

```bash
minikube start --driver=docker
```

This might take some time.

To stop the instance and remove all traces that it has left:

```bash
minikube delete
```

Check that everything has successfully been set up by running:

## Deploying the application

Change the current working directory to `deploy`:

```bash
cd deploy
```

From here, you will have to build the image and cache it locally
in minikube (so that we don't have to push a *dev* image into the registry
and then pull it).

This process is not great from the engineering point of view, but
minikube has recently been having issues with loading images into its cache
directly from the Docker daemon, so we must work around it.

There are a few convenience scripts in the `justfile` exactly for that!
Run:

```bash
just dev-build
```

The image will be built from source, stored in a `.tar` archive, and
then loaded into the minikube instance that is currently running.

The `gcp/dev/deployment.yaml` file is already configured to tell Kubernetes
to not pull images from anywhere, other than its cache.

Before we launch the pods, we must first add a missing `ConfigMap`,
which contains most of the parameters that crawler needs. To generate it
from files stored in the `config` directory and immediately apply it, run:

```bash
just gen-configmap
```

Now, apply resource definitions stored in the `gcp/dev`. To do that,
simply run:

```bash
just dev-apply
```

Check that everything has started successfully:

```bash
kubectl get pod
```

To test that the application can respond to any requests, we must obtain
its external IP. Minikube can temporarily expose a `Service` of type
`LoadBalancer` with the following command (run it in a separate shell):

```bash
minikube tunnel
```

It will ask you for your sudo permissions. Once it's set up, list
all services:

```bash
kubectl get service
```

Copy address from the `EXTERNAL-IP` column. Now you can perform requests
using it:

```bash
curl "http://<external-ip>/version"
```

If this doesn't look great to you, I agree. But we have to do this,
because we are not in a cloud environment, and we don't have
an external load balancer. If we really wanted to have a persistent
external communication, which doesn't rely on hard-coded IP addresses,
we certainly could use an `Ingress` resource to route external HTTP
traffic to our service.
