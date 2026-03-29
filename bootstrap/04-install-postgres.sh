#!/usr/bin/env bash
# Deploys PostgreSQL into the "platform" namespace for Backstage.
#
# This is a simple single-instance deployment suitable for local development.
# It is intentionally NOT managed by ArgoCD on first boot because Backstage
# needs a running DB before it can start.
#
# The database credentials are stored in a Kubernetes Secret named
# "postgres-credentials" in the platform namespace.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"

echo "==> Ensuring platform namespace exists..."
kubectl create namespace platform 2>/dev/null || true

echo "==> Creating postgres-credentials Secret..."
# In a real environment you would use a secrets manager (Vault, AWS Secrets Manager).
# For local development, creating the secret directly is fine.
# The Secret is NOT stored in Git (see .gitignore).
kubectl create secret generic postgres-credentials \
  --namespace platform \
  --from-literal=username=backstage \
  --from-literal=password=backstage-dev-password \
  --dry-run=client -o yaml | kubectl apply -f -

echo "==> Deploying PostgreSQL..."
kubectl apply -f "${REPO_ROOT}/k8s/postgres/"

echo "==> Waiting for PostgreSQL to be ready..."
kubectl rollout status statefulset/postgres -n platform --timeout=120s

echo ""
echo "PostgreSQL is running in the platform namespace."
kubectl get pods -n platform -l app=postgres
