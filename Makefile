.PHONY: help cluster-up cluster-down build-images load-images deploy port-forward test-go

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

cluster-up: ## Create kind cluster and install Istio, ArgoCD, PostgreSQL
	./bootstrap/01-create-cluster.sh
	./bootstrap/02-install-istio.sh
	./bootstrap/03-install-argocd.sh
	./bootstrap/04-install-postgres.sh

cluster-down: ## Delete the kind cluster
	kind delete cluster --name platform

build-images: ## Build all Docker images
	./scripts/build-images.sh

load-images: ## Load images into kind (must run after build-images)
	./scripts/load-images.sh

deploy: ## Bootstrap ArgoCD app-of-apps (run once after cluster-up)
	kubectl apply -f gitops/projects/platform-project.yaml -n argocd
	kubectl apply -f gitops/apps/root-app.yaml -n argocd

port-forward: ## Start port-forwards for local browser access
	./scripts/port-forward.sh

test-go: ## Run Go unit tests for all services
	cd services/hello-service && go test -v ./...

lint-go: ## Run Go linter
	cd services/hello-service && go vet ./...
