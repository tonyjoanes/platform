#!/usr/bin/env bash
# Installs Istio into the kind cluster using the "demo" profile.
#
# The "demo" profile is ideal for learning because it enables:
#   - Kiali   — service mesh topology graph
#   - Jaeger  — distributed tracing
#   - Grafana — Prometheus metrics dashboards
#   - Prometheus — metrics scraping
#
# After installation, the "platform" and "hello-service" namespaces are
# labelled for automatic sidecar injection. Every pod created in those
# namespaces will get an Envoy proxy injected automatically.
set -euo pipefail

echo "==> Checking prerequisites..."
command -v istioctl >/dev/null 2>&1 || { echo "ERROR: istioctl not found. See https://istio.io/latest/docs/setup/getting-started/"; exit 1; }

echo "==> Installing Istio with demo profile..."
istioctl install --set profile=demo -y

echo "==> Waiting for Istio control plane to be ready..."
kubectl rollout status deployment/istiod -n istio-system --timeout=180s

echo "==> Creating and labelling namespaces for sidecar injection..."
kubectl create namespace platform      2>/dev/null || true
kubectl create namespace hello-service 2>/dev/null || true

# The label "istio-injection=enabled" tells the Istio mutating admission webhook
# to inject the Envoy sidecar into every pod in these namespaces.
kubectl label namespace platform       istio-injection=enabled --overwrite
kubectl label namespace hello-service  istio-injection=enabled --overwrite

echo "==> Verifying Istio installation..."
kubectl get pods -n istio-system

echo ""
echo "Istio installed successfully."
echo "Access Kiali:   istioctl dashboard kiali"
echo "Access Grafana: istioctl dashboard grafana"
echo "Access Jaeger:  istioctl dashboard jaeger"
