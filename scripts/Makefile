DOCKER_IMAGE := mws
DOCKER_TAG := latest
DOCKERFILE := .docker/Dockerfile

BINARY_NAME := mws
BUILD_DIR := build
CMD_PATH := ./cmd/mws
GO := go

LDFLAGS := -s -w

.PHONY: all build build-all build-linux build-darwin build-windows clean run test fmt vet tidy help docker-quick-start docker-build docker-run docker-logs docker-stop docker-clean

all: build

docker-quick-start: docker-build docker-run docker-interactive

docker-build:
	@echo "Building Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker build -f $(DOCKERFILE) -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run: docker-build
	@echo "Running container..."
	docker run -d --name $(DOCKER_IMAGE) $(DOCKER_IMAGE):$(DOCKER_TAG)

docker-logs:
	docker logs -f $(DOCKER_IMAGE)

docker-interactive:
	@echo "Connecting container..."
	docker exec -it $(DOCKER_IMAGE) sh

docker-stop:
	-docker stop $(DOCKER_IMAGE)
	-docker rm $(DOCKER_IMAGE)

docker-clean: docker-stop
	-docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG)

build:
	@mkdir -p $(BUILD_DIR)
	@echo "Building $(BINARY_NAME)..."
	$(GO) build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)
	@echo "Done: $(BUILD_DIR)/$(BINARY_NAME)"

build-all: build-linux build-darwin build-windows

build-linux:
	@mkdir -p $(BUILD_DIR)
	@echo "Building for Linux amd64..."
	GOOS=linux GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_PATH)

build-darwin:
	@mkdir -p $(BUILD_DIR)
	@echo "Building for macOS amd64..."
	GOOS=darwin GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_PATH)
	@echo "Building for macOS arm64..."
	GOOS=darwin GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(CMD_PATH)

build-windows:
	@mkdir -p $(BUILD_DIR)
	@echo "Building for Windows amd64..."
	GOOS=windows GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_PATH)

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

tidy:
	$(GO) mod tidy

clean:
	@echo "Removing $(BUILD_DIR)..."
	@rm -rf $(BUILD_DIR)

help:
	@echo "Available targets:"
	@echo ""
	@echo "  Build:"
	@echo "    make build           	- Build binary for current platform"
	@echo "    make build-all       	- Build binaries for all platforms (linux, darwin, windows)"
	@echo "    make build-linux     	- Build binary for Linux amd64"
	@echo "    make build-darwin    	- Build binaries for macOS (amd64 and arm64)"
	@echo "    make build-windows   	- Build binary for Windows amd64"
	@echo ""
	@echo "  Run & Test:"
	@echo "    make run             	- Build and run the application"
	@echo "    make test            	- Run all tests"
	@echo ""
	@echo "  Code quality:"
	@echo "    make fmt             	- Format Go source code"
	@echo "    make vet             	- Run go vet"
	@echo "    make tidy            	- Tidy go.mod dependencies"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-quick-start  - Build image, run container, and connect"
	@echo "    make docker-build    	- Build Docker image"
	@echo "    make docker-run      	- Build image and run container in detached mode"
	@echo "    make docker-logs     	- Follow container logs"
	@echo "    make docker-stop     	- Stop and remove container"
	@echo "    make docker-clean    	- Stop container and remove Docker image"
	@echo ""
	@echo "  Misc:"
	@echo "    make clean           	- Remove build directory"
	@echo "    make help            	- Show this help message"