APP_NAME=gin-practice-app
BINARY_NAME=app
MAIN_PATH=./main.go

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(BINARY_NAME) $(MAIN_PATH)

# Run the application
run:
	@echo "Running $(APP_NAME)"
	@go run $(MAIN_PATH)

# Run with live reload (require air: go install github.com/cosmtrek/air@latest)
dev:
	@echo "Running $(APP_NAME) with live reload..."
	@air

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -cover ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@go mod download

.PHONY: build run dev test test-coverage deps