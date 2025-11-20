.PHONY: build test clean docker-build docker-run compose-up compose-down

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty)
COMMIT ?= $(shell git rev-parse HEAD)
DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go build
build:
	@echo "Building application..."
	CGO_ENABLED=0 go build -ldflags="-w -s -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)" -o bin/server .

test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	@echo "Running linters..."
	golangci-lint run

# Docker
docker-build:
	@echo "Building Docker image..."
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg DATE=$(DATE) \
		-t go-ci-cd-demo:$(VERSION) .

docker-run:
	docker run -p 8080:8080 -e ENV=development go-ci-cd-demo:$(VERSION)

# Docker Compose
compose-up:
	CURRENT_DATE=$$(date -u +"%Y-%m-%dT%H:%M:%SZ") docker-compose up -d --build

compose-down:
	docker-compose down

compose-logs:
	docker-compose logs -f

# Kubernetes
k8s-deploy:
	kubectl apply -f k8s/

k8s-delete:
	kubectl delete -f k8s/

# Development
dev:
	ENV=development go run -ldflags="-X main.version=dev -X main.commit=local -X main.date=local" .

clean:
	rm -rf bin/ coverage.out coverage.html

# Security
security-scan:
	trivy image go-ci-cd-demo:$(VERSION)

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  test          - Run tests with coverage"
	@echo "  lint          - Run linters"
	@echo "  docker-build  - Build Docker image"
	@echo "  compose-up    - Start with Docker Compose"
	@echo "  compose-down  - Stop Docker Compose"
	@echo "  dev           - Run in development mode"
	@echo "  clean         - Clean build artifacts"