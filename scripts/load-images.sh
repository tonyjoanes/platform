#!/usr/bin/env bash
# Loads locally built Docker images into the kind cluster.
#
# Why is this needed?
# kind runs Kubernetes inside Docker containers. The cluster nodes cannot
# access your host's Docker daemon directly. "kind load docker-image" copies
# the image tar from Docker into the kind node's container image store.
#
# After loading, the Deployment's "imagePullPolicy: Never" tells Kubernetes
# to only use the locally loaded image and never try to pull from a registry.
set -euo pipefail

CLUSTER_NAME="platform"

echo "==> Loading hello-service:latest into kind cluster '${CLUSTER_NAME}'..."
kind load docker-image hello-service:latest --name "$CLUSTER_NAME"

echo ""
echo "All images loaded. Kubernetes can now pull them with imagePullPolicy: Never."
echo ""
echo "Restart deployments to pick up new images:"
echo "  kubectl rollout restart deployment/hello-service -n hello-service"
