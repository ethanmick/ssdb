.PHONY: build install clean test help

# Build the binary
build:
	go build -o ssdb cmd/ssdb/main.go

# Install the binary to $GOPATH/bin
install:
	go install ./cmd/ssdb

# Clean build artifacts
clean:
	rm -f ssdb
	go clean

# Run tests
test:
	go test -v ./...

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run with example local storage
run-local:
	go run cmd/ssdb/main.go \
		--db-host=localhost \
		--db-username=postgres \
		--db-database=mydb \
		--storage-type=local \
		--storage-path=./backups

# Show help
help:
	@echo "Available targets:"
	@echo "  build      - Build the ssdb binary"
	@echo "  install    - Install ssdb to \$$GOPATH/bin"
	@echo "  clean      - Remove build artifacts"
	@echo "  test       - Run tests"
	@echo "  deps       - Download and tidy dependencies"
	@echo "  run-local  - Run with example local storage configuration"
	@echo "  help       - Show this help message"
