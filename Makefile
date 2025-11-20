.PHONY: all client server test-client clean test bench run-client run-server run-test-client help

# Default target
all: client server test-client

# Build client executable
client:
	@echo "Building client..."
	@go build -o bin/ecclient cmd/client/main.go
	@echo "Client built: bin/ecclient"

# Build server executable
server:
	@echo "Building server..."
	@go build -o bin/ecserver cmd/server/main.go
	@echo "Server built: bin/ecserver"

# Build test client executable
test-client:
	@echo "Building test client..."
	@go build -o bin/test-client cmd/testclient/main.go
	@echo "Test client built: bin/test-client"

# Run client
run-client: client
	@echo "Running client..."
	@./bin/ecclient

# Run server
run-server: server
	@echo "Running server..."
	@./bin/ecserver

# Run test client
run-test-client: test-client
	@echo "Running test client..."
	@./bin/test-client

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@go clean
	@echo "Clean complete"

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./pkg/shared/physics/

# Show help
help:
	@echo "Available targets:"
	@echo "  make all         - Build both client and server"
	@echo "  make client      - Build client only"
	@echo "  make server      - Build server only"
	@echo "  make run-client  - Build and run client"
	@echo "  make run-server  - Build and run server"
	@echo "  make test        - Run all tests"
	@echo "  make bench       - Run benchmarks"
	@echo "  make clean       - Remove build artifacts"
