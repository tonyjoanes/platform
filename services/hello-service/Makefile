.PHONY: run build test lint docker-build

run: ## Run the service locally
	go run ./cmd/server

build: ## Build the binary
	CGO_ENABLED=0 go build -o bin/hello-service ./cmd/server

test: ## Run tests
	go test -v -race ./...

lint: ## Run Go vet
	go vet ./...

docker-build: ## Build Docker image
	docker build -t hello-service:latest .
