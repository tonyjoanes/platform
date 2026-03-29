# GitOps Study Notes

## What is GitOps?

GitOps is an operational model where:
- **Git is the single source of truth** for the desired state of your system
- A **reconciliation loop** continuously compares desired state (Git) with actual state (cluster) and corrects drift
- Changes are made by **pull request, not by running kubectl**

The key principle: the cluster state should always match what is in Git. If someone runs `kubectl edit` directly, the reconciler (ArgoCD) reverts it.

## ArgoCD concepts in this repo

### App of Apps pattern

```
gitops/apps/root-app.yaml    ← You apply this ONCE manually
  └── watches gitops/apps/   ← ArgoCD discovers and manages:
        ├── platform-app.yaml        → k8s/backstage/
        ├── hello-service-app.yaml   → k8s/hello-service/
        └── istio-config-app.yaml    → k8s/istio/
```

Why use this pattern?
- Single bootstrap command (`make deploy`)
- Adding a new service = add one YAML file to `gitops/apps/`
- ArgoCD picks it up on the next sync

### Application resource anatomy

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
spec:
  source:
    repoURL: https://github.com/yourorg/platform  # Which repo to watch
    targetRevision: HEAD                           # Which branch/tag/commit
    path: k8s/hello-service                        # Which directory in the repo
  destination:
    server: https://kubernetes.default.svc         # Which cluster
    namespace: hello-service                        # Which namespace
  syncPolicy:
    automated:
      prune: true      # Delete K8s resources removed from Git
      selfHeal: true   # Revert manual kubectl changes
```

### AppProject (RBAC)

`gitops/projects/platform-project.yaml` restricts:
- **Source repos**: Only this repository can be used
- **Destinations**: Only specific namespaces on the local cluster
- **Resource types**: Which cluster-scoped resources (Namespaces, AppProjects) can be managed

This prevents an Application from accidentally (or maliciously) deploying to the wrong namespace or cluster.

## Observing GitOps in action

### See all apps and their sync status

```bash
argocd app list
# or
kubectl get applications -n argocd
```

### Trigger a manual sync

```bash
argocd app sync hello-service
```

### Watch ArgoCD detect drift

1. Change something directly in the cluster:
   ```bash
   kubectl scale deployment hello-service -n hello-service --replicas=0
   ```
2. Within ~30 seconds, ArgoCD detects the drift
3. With `selfHeal: true`, it scales back to 2 replicas automatically
4. Check the ArgoCD UI at http://localhost:30950 to see the event

### Check sync history

```bash
argocd app history hello-service
```

## Pull model vs push model

| | Push (traditional CI/CD) | Pull (GitOps) |
|-|--------------------------|---------------|
| How changes reach cluster | CI pipeline runs `kubectl apply` | Agent in cluster polls Git |
| Cluster credentials | Stored in CI system | Never leave the cluster |
| Drift detection | None | Continuous |
| Audit trail | CI logs | Git history |
| Example tools | Jenkins, GitHub Actions (direct) | ArgoCD, Flux |

## CNPA exam key points

- GitOps uses **pull-based** reconciliation (the agent runs inside the cluster)
- The reconciliation loop runs continuously — not just on push
- `prune: true` means resources deleted from Git are deleted from the cluster
- `selfHeal: true` means manual changes are reverted (Git is authoritative)
- **App of Apps** is the ArgoCD pattern for managing many applications declaratively
- AppProject provides RBAC scoping for ArgoCD Applications
