.PHONY: build run clean install test

# Build the application
build:
	go build -o jeannie-cli main.go

# Run the application
run:
	go run main.go

# Clean build artifacts
clean:
	rm -f jeannie-cli
	go clean

# Install dependencies
deps:
	go mod download
	go mod tidy

# Install the application
install: build
	go install

# Run tests
test:
	go test -v ./...

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Show help
help:
	@echo "Available targets:"
	@echo "  build    - Build the application"
	@echo "  run      - Run the application"
	@echo "  clean    - Clean build artifacts"
	@echo "  deps     - Download and tidy dependencies"
	@echo "  install  - Install the application"
	@echo "  test     - Run tests"
	@echo "  fmt      - Format code"
	@echo "  lint     - Lint code"
