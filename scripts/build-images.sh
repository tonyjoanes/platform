#!/usr/bin/env bash
# Builds all Docker images in the repository.
# Run this before load-images.sh.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "==> Building hello-service..."
docker build \
  -t hello-service:latest \
  "${REPO_ROOT}/services/hello-service"

echo ""
echo "Images built:"
docker images | grep -E "hello-service|backstage" | head -10

echo ""
echo "Next step: run ./scripts/load-images.sh to load into kind"
