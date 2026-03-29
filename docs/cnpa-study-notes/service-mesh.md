# Service Mesh Study Notes

## What is a service mesh?

A service mesh adds a **sidecar proxy** (Envoy) to every pod. The proxies form the **data plane** — they intercept all network traffic. A central **control plane** (Istiod) configures the proxies.

Benefits:
- **mTLS** between services — without changing application code
- **Traffic management** — canary, A/B, circuit breaking
- **Observability** — metrics, traces, and topology automatically
- **Policy enforcement** — AuthorizationPolicy for service-to-service access control

## Istio architecture

```
┌───────────────────────────────────────────────────────┐
│  Control Plane (istio-system namespace)                │
│                                                        │
│  Istiod: Pilot (config) + Citadel (certs) + Galley    │
└─────────────────────────┬─────────────────────────────┘
                          │ xDS protocol (config push)
           ┌──────────────▼──────────────┐
           │  Data Plane                  │
           │                              │
           │  Pod A              Pod B    │
           │  ┌──────────┐  ┌──────────┐  │
           │  │ app      │  │ app      │  │
           │  ├──────────┤  ├──────────┤  │
           │  │ envoy    │──│ envoy    │  │  ← mTLS here
           │  └──────────┘  └──────────┘  │
           └──────────────────────────────┘
```

## Key Istio resources in this repo

### Gateway (`k8s/istio/gateway.yaml`)

Configures the **Istio Ingress Gateway** (a dedicated Envoy pod at the cluster edge).
Defines which hostnames and ports to accept traffic on.

```yaml
spec:
  selector:
    istio: ingressgateway   # Targets the gateway pod
  servers:
    - port:
        number: 80
        protocol: HTTP
      hosts:
        - "backstage.local"
        - "hello.local"
```

### VirtualService (`k8s/istio/virtual-services.yaml`)

Defines **routing rules** for traffic going to a service.
Can do path matching, header matching, weight-based splitting, fault injection.

```yaml
spec:
  hosts:
    - "hello.local"
  gateways:
    - istio-system/platform-gateway   # External traffic
    - mesh                            # Internal pod-to-pod traffic
  http:
    - route:
        - destination:
            host: hello-service
            port:
              number: 80
          weight: 100
```

**`gateways: [mesh]`** means the routing rules also apply to traffic between pods inside the cluster — not just external traffic.

### PeerAuthentication (`k8s/istio/peer-authentication.yaml`)

Enforces **mTLS mode** for a namespace.

```yaml
spec:
  mtls:
    mode: STRICT   # All traffic in this namespace MUST use mTLS
                   # Plaintext connections are rejected
```

With `STRICT` mode, if you try to send plain HTTP between two pods in the namespace, Istio rejects the connection.

## Observing mTLS in action

### Check that a pod has a sidecar

```bash
kubectl get pod -n hello-service -o jsonpath='{.items[0].spec.containers[*].name}'
# Should show: hello-service istio-proxy
```

### Verify TLS on the listener

```bash
HELLO_POD=$(kubectl get pod -n hello-service -l app=hello-service -o jsonpath='{.items[0].metadata.name}')
istioctl proxy-config listener $HELLO_POD -n hello-service
# Look for "tls_context" or "MUTUAL_TLS" in the output
```

### Check certificate issued by Istio CA

```bash
istioctl proxy-config secret $HELLO_POD -n hello-service
# Shows the SPIFFE identity: spiffe://cluster.local/ns/hello-service/sa/default
```

### Kiali mesh graph

```bash
istioctl dashboard kiali
```
Open the Graph view. Green lock icons between services mean mTLS is active.

## Traffic management experiments

### Fault injection (try this after setup)

Uncomment the fault injection block in `k8s/istio/virtual-services.yaml`:

```yaml
fault:
  delay:
    percentage:
      value: 10      # 10% of requests
    fixedDelay: 5s   # will be delayed by 5 seconds
```

Apply: `kubectl apply -f k8s/istio/virtual-services.yaml`

Then watch the Jaeger traces to see the delay.

### Traffic splitting (canary example)

If you deploy a `v2` version of hello-service with label `version: v2`:

```yaml
http:
  - route:
      - destination:
          host: hello-service
          subset: v1
        weight: 90
      - destination:
          host: hello-service
          subset: v2
        weight: 10
```

This sends 90% of traffic to v1 and 10% to v2 — a canary release.

## CNPA exam key points

- The sidecar proxy (**Envoy**) is injected automatically when the namespace has `istio-injection: enabled`
- **STRICT mTLS** rejects all plaintext traffic between pods in the namespace
- The application code does NOT change to get mTLS — it is handled by the sidecar
- **VirtualService** controls routing rules; **DestinationRule** controls connection policies (subsets, circuit breaking)
- **Gateway** is an edge proxy; it is separate from the VirtualService
- `gateways: [mesh]` in a VirtualService applies rules to east-west (pod-to-pod) traffic
- Istio uses **SPIFFE** for workload identity (certificate SANs contain the service account URI)
- **Kiali** provides a real-time topology graph of the service mesh
