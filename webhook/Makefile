.PHONY: build docker-build docker-push deploy test clean

# Image settings
IMAGE_NAME ?= azure-otel-webhook
IMAGE_TAG ?= latest
REGISTRY ?= localhost:5555

# Build the binary
build:
	@echo "Building webhook binary..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -o bin/webhook cmd/webhook/main.go
	@echo "Build complete: bin/webhook"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .
	@echo "Docker image built: $(IMAGE_NAME):$(IMAGE_TAG)"

# Push Docker image
docker-push: docker-build
	@echo "Pushing Docker image to $(REGISTRY)..."
	docker tag $(IMAGE_NAME):$(IMAGE_TAG) $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)
	docker push $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)
	@echo "Docker image pushed: $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)"

# Generate TLS certificates
generate-certs:
	@echo "Generating TLS certificates..."
	./scripts/generate-cert.sh

# Deploy webhook to Kubernetes
deploy: docker-push
	@echo "Deploying webhook..."
	kubectl apply -f manifests/
	@echo "Webhook deployed"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run locally (for development)
run-local:
	@echo "Running webhook locally..."
	@echo "Note: Requires kubeconfig and TLS certificates"
	go run cmd/webhook/main.go \
		--port 8443 \
		--cert-file /tmp/tls.crt \
		--key-file /tmp/tls.key \
		--health-port 8080

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	@echo "Clean complete"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Help
help:
	@echo "Azure OTel Webhook - Makefile targets:"
	@echo ""
	@echo "  make build           - Build the webhook binary"
	@echo "  make docker-build    - Build Docker image"
	@echo "  make docker-push     - Push Docker image to registry"
	@echo "  make generate-certs  - Generate TLS certificates"
	@echo "  make deploy          - Deploy webhook to Kubernetes"
	@echo "  make test            - Run tests"
	@echo "  make run-local       - Run webhook locally"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make deps            - Install dependencies"
	@echo "  make fmt             - Format code"
	@echo "  make lint            - Lint code"
	@echo ""
	@echo "Environment variables:"
	@echo "  IMAGE_NAME  - Docker image name (default: azure-otel-webhook)"
	@echo "  IMAGE_TAG   - Docker image tag (default: latest)"
	@echo "  REGISTRY    - Docker registry (default: localhost:5555)"
