# Troubleshooting

## Pods stuck in Init or Pending state

```bash
kubectl describe pod <pod-name> -n <namespace>
# Look at Events section at the bottom
```

Common causes:
- **`kind load docker-image` not run** — check `imagePullPolicy: Never` and that the image exists in kind
- **Resource limits too tight** — check node capacity with `kubectl describe nodes`
- **Istio sidecar injection failed** — namespace missing `istio-injection: enabled` label

## Istio sidecar not injecting

```bash
kubectl get namespace hello-service --show-labels
# Should show: istio-injection=enabled
```

If missing:
```bash
kubectl label namespace hello-service istio-injection=enabled --overwrite
# Then restart pods to get sidecars injected
kubectl rollout restart deployment/hello-service -n hello-service
```

## ArgoCD shows "OutOfSync"

```bash
argocd app diff hello-service
```

Shows the diff between Git and cluster state. Common causes:
- Image tag changed locally — rebuild and reload: `make build-images && make load-images`
- Applied a manifest directly — ArgoCD will revert it on the next sync cycle (by design)

Force a sync:
```bash
argocd app sync hello-service
```

## Cannot access backstage.local or hello.local

1. Check `/etc/hosts` has the entries
2. Check the Istio ingress gateway is running:
   ```bash
   kubectl get pods -n istio-system -l istio=ingressgateway
   ```
3. Check kind port mappings work:
   ```bash
   curl -v http://localhost/hello
   # Should reach the Istio gateway
   ```
4. Check the VirtualService is applied:
   ```bash
   kubectl get virtualservice -A
   ```

## hello-service returning 503

Likely Istio mTLS issue or service endpoint not ready.

```bash
# Check endpoints
kubectl get endpoints hello-service -n hello-service

# Check if pods are ready
kubectl get pods -n hello-service

# Check Istio proxy logs
kubectl logs <pod> -n hello-service -c istio-proxy | grep -i error
```

## Backstage cannot connect to PostgreSQL

```bash
kubectl get pods -n platform
# Check postgres pod is Running

kubectl logs deployment/backstage -n platform
# Look for connection errors
```

Verify the Secret exists:
```bash
kubectl get secret postgres-credentials -n platform
```

## Checking mTLS is actually working

```bash
# Get a pod name
POD=$(kubectl get pod -n hello-service -l app=hello-service -o jsonpath='{.items[0].metadata.name}')

# Check TLS configuration on the inbound listener
istioctl proxy-config listener $POD -n hello-service --port 8080

# Check the certificate
istioctl proxy-config secret $POD -n hello-service
```

## Useful debug commands

```bash
# Get all events across a namespace (sorted by time)
kubectl get events -n hello-service --sort-by='.lastTimestamp'

# Exec into a pod for network debugging
# Note: distroless images have no shell — use a debug container
kubectl debug -it <pod> --image=curlimages/curl -n hello-service -- sh

# Check resource usage
kubectl top pods -n hello-service
kubectl top nodes

# Describe a deployment
kubectl describe deployment hello-service -n hello-service
```
