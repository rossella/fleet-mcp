.PHONY: all build test clean docker-build docker-push install-deps vet fmt lint

# Variables
BINARY_NAME=fleet-mcp
IMAGE_NAME=rancher/fleet-mcp
IMAGE_TAG?=latest
PLATFORMS?=linux/amd64,linux/arm64

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt
GOMOD=$(GOCMD) mod
GOGET=$(GOCMD) get

# Build the binary
all: test build

build:
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -a -installsuffix cgo -o $(BINARY_NAME) .

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
test-coverage: test
	@echo "Generating coverage report..."
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Vet the code
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

# Format the code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...

# Install dependencies
install-deps:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

# Build Docker image
docker-build:
	@echo "Building Docker image $(IMAGE_NAME):$(IMAGE_TAG)..."
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) -f package/Dockerfile .

# Build multi-platform Docker image
docker-buildx:
	@echo "Building multi-platform Docker image $(IMAGE_NAME):$(IMAGE_TAG)..."
	docker buildx build --platform $(PLATFORMS) -t $(IMAGE_NAME):$(IMAGE_TAG) -f package/Dockerfile . --push

# Push Docker image
docker-push: docker-build
	@echo "Pushing Docker image $(IMAGE_NAME):$(IMAGE_TAG)..."
	docker push $(IMAGE_NAME):$(IMAGE_TAG)

# Run locally
run:
	@echo "Running $(BINARY_NAME)..."
	INSECURE_SKIP_TLS=true PORT=8080 ./$(BINARY_NAME)

# Deploy to Kubernetes
deploy:
	@echo "Deploying to Kubernetes..."
	kubectl apply -f package/fleet-mcp.yaml

# Remove from Kubernetes
undeploy:
	@echo "Removing from Kubernetes..."
	kubectl delete -f package/fleet-mcp.yaml

# Generate mocks (if using mockgen)
generate-mocks:
	@echo "Generating mocks..."
	go generate ./...

# Lint the code (requires golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run ./...

# Development build with debug info
dev-build:
	@echo "Building $(BINARY_NAME) with debug info..."
	$(GOBUILD) -gcflags="all=-N -l" -o $(BINARY_NAME) .

# Help target
help:
	@echo "Available targets:"
	@echo "  all            - Run tests and build"
	@echo "  build          - Build the binary"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  vet            - Run go vet"
	@echo "  fmt            - Format code"
	@echo "  install-deps   - Install/update dependencies"
	@echo "  clean          - Clean build artifacts"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-buildx  - Build multi-platform Docker image"
	@echo "  docker-push    - Build and push Docker image"
	@echo "  run            - Run the server locally"
	@echo "  deploy         - Deploy to Kubernetes"
	@echo "  undeploy       - Remove from Kubernetes"
	@echo "  lint           - Run linter"
	@echo "  help           - Show this help message"
