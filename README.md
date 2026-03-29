# Platform Engineering IDP

A hands-on learning repository for platform engineering concepts using Backstage, Go, Kubernetes, ArgoCD, and Istio. Built alongside CNPA exam preparation.

## What's in here

| Directory | What it is |
|-----------|------------|
| `services/hello-service` | Go microservice — learn idiomatic Go HTTP patterns |
| `backstage/` | Internal developer portal — catalog, templates, TechDocs |
| `k8s/` | Kubernetes manifests for all services |
| `gitops/` | ArgoCD app-of-apps configuration |
| `bootstrap/` | One-time cluster setup scripts |
| `docs/` | Architecture notes and CNPA study material |

## Prerequisites

| Tool | Purpose | Install |
|------|---------|---------|
| [kind](https://kind.sigs.k8s.io/) | Local Kubernetes cluster | `brew install kind` |
| [kubectl](https://kubernetes.io/docs/tasks/tools/) | K8s CLI | `brew install kubectl` |
| [istioctl](https://istio.io/latest/docs/setup/getting-started/) | Istio CLI | `brew install istioctl` |
| [helm](https://helm.sh/) | Package manager for K8s | `brew install helm` |
| [argocd](https://argo-cd.readthedocs.io/en/stable/cli_installation/) | ArgoCD CLI | `brew install argocd` |
| [Go 1.22+](https://go.dev/dl/) | Go toolchain | `brew install go` |
| [Docker](https://docs.docker.com/get-docker/) | Container runtime | Docker Desktop |
| [Node.js 18+](https://nodejs.org/) | Backstage runtime | `brew install node` |

## Quick start

### 1. Add local DNS entries

```bash
echo "127.0.0.1  backstage.local" | sudo tee -a /etc/hosts
echo "127.0.0.1  hello.local"     | sudo tee -a /etc/hosts
```

### 2. Bootstrap the cluster

```bash
make cluster-up
```

This runs four scripts in order:
1. Creates a 3-node kind cluster with port mappings for 80/443
2. Installs Istio (demo profile — includes Kiali, Jaeger, Grafana)
3. Installs ArgoCD and patches it to NodePort 30950
4. Deploys PostgreSQL for Backstage

### 3. Build and load images

```bash
make build-images
make load-images
```

### 4. Bootstrap GitOps

```bash
make deploy
```

This applies `gitops/apps/root-app.yaml` once. ArgoCD then takes over and syncs all other resources from this repository automatically.

### 5. Access services

| Service | URL |
|---------|-----|
| Backstage | http://backstage.local |
| hello-service | http://hello.local/hello |
| ArgoCD UI | http://localhost:30950 |
| Kiali (service mesh) | `istioctl dashboard kiali` |
| Grafana | `istioctl dashboard grafana` |
| Jaeger (tracing) | `istioctl dashboard jaeger` |

Get the ArgoCD admin password:
```bash
kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath="{.data.password}" | base64 -d
```

## Day-to-day development

```bash
make test-go        # Run Go unit tests
make build-images   # Rebuild Docker images
make load-images    # Push new images into kind
make port-forward   # Start port-forwards (alternative to Istio ingress)
```

After any change, `git push` to the `main` branch and ArgoCD will automatically sync within ~3 minutes (or immediately if you configured a webhook).

## Architecture

```
Git push → ArgoCD syncs k8s/ manifests
                ↓
        Istio sidecar in every pod
        mTLS between services (transparent to app code)
        Envoy metrics → Prometheus → Grafana
                ↓
        Istio Gateway routes external traffic:
          backstage.local → platform/backstage:7007
          hello.local     → hello-service/hello-svc:80
                ↓
        Backstage reads catalog-info.yaml files
        → hello-service appears in the software catalog
```

See `docs/architecture.md` for a detailed diagram.

## CNPA study topics covered

- **GitOps**: ArgoCD app-of-apps, drift detection, self-heal
- **Service Mesh**: Istio mTLS, VirtualService traffic routing, fault injection
- **Platform Engineering**: IDP with Backstage, software catalog, self-service templates
- **Kubernetes**: Deployments, health probes, resource limits, RBAC, namespaces
- **Observability**: Prometheus metrics in Go, Kiali mesh topology, Jaeger traces

See `docs/cnpa-study-notes/` for topic-specific notes.

## Repo layout decisions

- **Monorepo**: Everything in one repo makes GitOps simple — one source of truth.
- **No framework in Go**: Uses stdlib `net/http` so you see exactly what's happening.
- **Distroless containers**: Minimal attack surface — no shell, no package manager.
- **Custom Prometheus registry**: Avoids global state, makes tests reliable.
