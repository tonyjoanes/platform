# Local Setup Runbook

Step-by-step guide to get everything running on your machine from scratch.

## 1. Install prerequisites

```bash
# macOS (Homebrew)
brew install kind kubectl istioctl helm argocd go node docker

# Verify versions
kind version          # >= 0.23
kubectl version       # >= 1.30
istioctl version      # >= 1.22
helm version          # >= 3.15
go version            # >= 1.22
node --version        # >= 18
```

## 2. Clone and configure DNS

```bash
git clone https://github.com/tonyjoanes/platform
cd platform

# Add local DNS entries (required for Istio ingress routing)
echo "127.0.0.1  backstage.local" | sudo tee -a /etc/hosts
echo "127.0.0.1  hello.local"     | sudo tee -a /etc/hosts
```

## 3. Create the kind cluster

```bash
./bootstrap/01-create-cluster.sh
```

This creates a 3-node kind cluster named `platform` with:
- Port 80 and 443 mapped from host to control-plane node
- Port 30950 mapped for ArgoCD NodePort access

Verify: `kubectl get nodes` should show 3 nodes in Ready state.

## 4. Install Istio

```bash
./bootstrap/02-install-istio.sh
```

This installs Istio with the `demo` profile and labels the `platform` and `hello-service` namespaces for sidecar injection.

Verify: `kubectl get pods -n istio-system` — all pods should be Running.

## 5. Install ArgoCD

```bash
./bootstrap/03-install-argocd.sh
```

Verify:
```bash
kubectl get pods -n argocd
# All pods should be Running

# Get admin password
kubectl -n argocd get secret argocd-initial-admin-secret \
  -o jsonpath="{.data.password}" | base64 -d && echo
```

Open http://localhost:30950 and log in with `admin` / password from above.

## 6. Install PostgreSQL

```bash
./bootstrap/04-install-postgres.sh
```

Verify: `kubectl get pods -n platform` — postgres pod should be Running.

## 7. Build and load Docker images

```bash
make build-images
make load-images
```

This builds the Go service and Backstage Docker images, then loads them into kind using `kind load docker-image`. The `imagePullPolicy: Never` in the Deployments tells Kubernetes to only use locally loaded images.

## 8. Bootstrap GitOps

```bash
make deploy
```

This applies the ArgoCD AppProject and root Application. ArgoCD then discovers and syncs all other applications from `gitops/apps/`.

Watch progress in the ArgoCD UI or:
```bash
argocd app list
# Wait until all apps show "Synced" and "Healthy"
```

## 9. Access services

```bash
# Open Backstage IDP
open http://backstage.local

# Test hello-service API
curl http://hello.local/hello
curl http://hello.local/hello/world

# Open Istio dashboards
istioctl dashboard kiali    # Service mesh topology
istioctl dashboard grafana  # Metrics
istioctl dashboard jaeger   # Distributed tracing
```

## Teardown

```bash
make cluster-down
```

Deletes the entire kind cluster. All data is lost (PostgreSQL PVC included).
