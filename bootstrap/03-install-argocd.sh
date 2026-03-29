#!/usr/bin/env bash
# Installs ArgoCD into the "argocd" namespace.
#
# After installation:
#   - ArgoCD server is patched to use NodePort 30950 so it is reachable
#     at http://localhost:30950 via the kind port mapping in kind-config.yaml
#   - The initial admin password is printed
#
# Sidecar injection is intentionally NOT enabled on the argocd namespace.
# ArgoCD manages the cluster and injects a lot of resources; adding Istio
# sidecars there creates circular dependencies. Keep it out of the mesh.
set -euo pipefail

ARGOCD_VERSION="v2.12.0"

echo "==> Creating argocd namespace..."
kubectl create namespace argocd 2>/dev/null || true

echo "==> Installing ArgoCD ${ARGOCD_VERSION}..."
kubectl apply -n argocd -f \
  "https://raw.githubusercontent.com/argoproj/argo-cd/${ARGOCD_VERSION}/manifests/install.yaml"

echo "==> Waiting for ArgoCD server to be ready..."
kubectl rollout status deployment/argocd-server -n argocd --timeout=300s

echo "==> Patching ArgoCD server to NodePort 30950..."
# By default ArgoCD uses ClusterIP. We patch it to NodePort so it is accessible
# from the host via the kind port mapping (host:30950 → container:30950).
kubectl patch svc argocd-server -n argocd \
  -p '{"spec":{"type":"NodePort","ports":[{"port":443,"targetPort":8080,"nodePort":30950,"name":"https"}]}}'

echo ""
echo "ArgoCD is ready at: http://localhost:30950"
echo ""
echo "Admin password:"
kubectl -n argocd get secret argocd-initial-admin-secret \
  -o jsonpath="{.data.password}" | base64 -d
echo ""
echo ""
echo "Login with: argocd login localhost:30950 --username admin --insecure"
