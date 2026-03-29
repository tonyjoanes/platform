#!/usr/bin/env bash
# Creates a local kind cluster named "platform" using the configuration in
# bootstrap/kind-config.yaml.
#
# What this does:
#   1. Checks that kind is installed
#   2. Deletes any existing "platform" cluster (idempotent re-runs)
#   3. Creates the cluster with 1 control-plane + 2 worker nodes
#   4. Waits until all nodes are Ready
set -euo pipefail

CLUSTER_NAME="platform"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "==> Checking prerequisites..."
command -v kind   >/dev/null 2>&1 || { echo "ERROR: kind not found. Install from https://kind.sigs.k8s.io/"; exit 1; }
command -v kubectl >/dev/null 2>&1 || { echo "ERROR: kubectl not found."; exit 1; }

echo "==> Removing existing cluster (if any)..."
kind delete cluster --name "$CLUSTER_NAME" 2>/dev/null || true

echo "==> Creating kind cluster '${CLUSTER_NAME}'..."
kind create cluster \
  --name "$CLUSTER_NAME" \
  --config "${SCRIPT_DIR}/kind-config.yaml" \
  --wait 120s

echo "==> Verifying cluster nodes..."
kubectl get nodes

echo ""
echo "Cluster '${CLUSTER_NAME}' is ready."
echo "kubectl context is now: $(kubectl config current-context)"
