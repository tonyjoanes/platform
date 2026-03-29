#!/usr/bin/env bash
# Starts port-forwards for all services, as an alternative to using the
# Istio ingress gateway (useful if you don't want to configure /etc/hosts).
#
# Usage: ./scripts/port-forward.sh
# Press Ctrl-C to stop all port-forwards.
set -euo pipefail

echo "Starting port-forwards..."
echo "  Backstage:     http://localhost:7007"
echo "  hello-service: http://localhost:8080"
echo ""
echo "Press Ctrl-C to stop."

# Run port-forwards in the background and track their PIDs.
kubectl port-forward svc/backstage   7007:7007 -n platform      &
kubectl port-forward svc/hello-service 8080:80 -n hello-service &

# Wait for Ctrl-C and clean up background processes.
trap "kill 0" SIGINT SIGTERM EXIT
wait
