# Country Info API Makefile

BIN_DIR := bin
APP_NAME := country-info
MAIN_FILE := main.go

# Build flags for compression
LDFLAGS := -ldflags "-s -w"

.PHONY: build clean run test help

# Default target
all: build

# Build the application
build: $(BIN_DIR)/$(APP_NAME)

# Create bin directory and build
$(BIN_DIR)/$(APP_NAME): $(MAIN_FILE) go.mod
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	go build $(LDFLAGS) -o $(BIN_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "Built $(APP_NAME) successfully in $(BIN_DIR)/"

# Run the application
run: build
	@echo "Running $(APP_NAME)..."
	./$(BIN_DIR)/$(APP_NAME)

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BIN_DIR)
	@echo "Clean completed"

# Test the application
test:
	@echo "Running tests..."
	go test -v ./...

# Check code formatting and vet
check:
	@echo "Checking code format..."
	go fmt ./...
	go vet ./...
	@echo "Check completed"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  build   - Build the application to $(BIN_DIR)/$(APP_NAME)"
	@echo "  run     - Build and run the application"
	@echo "  clean   - Remove build artifacts"
	@echo "  test    - Run tests"
	@echo "  check   - Check code format and vet"
	@echo "  deps    - Install dependencies"
	@echo "  help    - Show this help message"