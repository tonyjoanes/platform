# Architecture

## Overview

This repository implements a minimal Internal Developer Platform (IDP) on local Kubernetes. It is designed as a learning resource: every component is a concrete example of a real platform engineering pattern.

## Component diagram

```
┌────────────────────────────────────────────────────────────────┐
│  tonyjoanes/platform (Git repository)                          │
│                                                                │
│  k8s/        ← Kubernetes manifests                           │
│  gitops/     ← ArgoCD Application CRDs                        │
│  services/   ← Go source code + Dockerfiles                   │
│  backstage/  ← IDP portal config                              │
└─────────────────────┬──────────────────────────────────────────┘
                      │  ArgoCD watches this repo (GitOps pull)
                      ▼
┌─────────────────────────────────────────────────────────────────┐
│  kind cluster  (3 nodes: 1 control-plane, 2 workers)            │
│                                                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────────────────┐  │
│  │  argocd ns   │  │  platform ns │  │  hello-service ns     │  │
│  │              │  │              │  │                       │  │
│  │  ArgoCD      │  │  Backstage   │  │  hello-service        │  │
│  │  (GitOps)    │  │  PostgreSQL  │  │  (Go HTTP service)    │  │
│  └──────────────┘  └──────────────┘  └───────────────────────┘  │
│                                                                  │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │  istio-system ns                                          │   │
│  │  Istiod (control plane)  Ingress Gateway  Kiali  Jaeger   │   │
│  └───────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Istio data plane: Envoy sidecar in EVERY pod                    │
│  - Handles mTLS between services transparently                   │
│  - Emits metrics and traces                                      │
└─────────────────────────────────────────────────────────────────┘
```

## Traffic flow

### External request to hello-service

```
Browser: http://hello.local/hello
  → kind port mapping (host:80 → container:80)
  → Istio Ingress Gateway pod
  → Gateway resource matches host "hello.local"
  → VirtualService routes to hello-service Service
  → hello-service Service selects pods
  → Envoy sidecar (mTLS termination)
  → hello-service container port 8080
```

### GitOps sync loop

```
Developer: git push origin main
  → ArgoCD polls repo every 3 minutes (or webhook triggers immediately)
  → Detects diff between Git state and cluster state
  → Applies changed manifests via kubectl
  → selfHeal: true reverts any manual kubectl changes
```

### Backstage catalog discovery

```
Backstage starts
  → Reads catalog locations from app-config.yaml
  → Fetches catalog-info.yaml from each service URL
  → Parses Component/System/Group entities
  → Displays in software catalog UI
```

## Key design decisions

| Decision | Rationale |
|----------|-----------|
| No web framework in Go | stdlib `net/http` exposes fundamentals; Go 1.22 routing is sufficient |
| Istio demo profile | Includes Kiali, Jaeger, Grafana — ideal for learning observability |
| App of Apps pattern | Single bootstrap command, ArgoCD manages everything after |
| Distroless container images | Minimal attack surface, forces you to think about what's in your image |
| Custom Prometheus registry | Avoids global state, enables clean unit testing |
| STRICT mTLS everywhere | All service-to-service traffic is encrypted; app code doesn't change |
| `imagePullPolicy: Never` | Required for kind — images loaded locally via `kind load docker-image` |

## Namespace strategy

| Namespace | Contents | Istio injection |
|-----------|----------|----------------|
| `platform` | Backstage, PostgreSQL | Enabled |
| `hello-service` | Go HTTP service | Enabled |
| `argocd` | ArgoCD | Disabled (ArgoCD manages itself) |
| `istio-system` | Istiod, Ingress Gateway, Kiali, Jaeger, Grafana | N/A (Istio itself) |
