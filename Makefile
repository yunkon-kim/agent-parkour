.PHONY: all build test check-example clean install

BINARY_NAME=agent-parkour
CLI_NAME=parkour
ALIAS_NAME=pk
BIN_DIR=bin

all: test build

build:
	@mkdir -p $(BIN_DIR)
	@echo "Building $(CLI_NAME)..."
	@go build -o $(BIN_DIR)/$(CLI_NAME) ./cmd/parkour
	@ln -sf $(CLI_NAME) $(BIN_DIR)/$(BINARY_NAME)
	@ln -sf $(CLI_NAME) $(BIN_DIR)/$(ALIAS_NAME)
	@echo "Build complete: $(BIN_DIR)/$(CLI_NAME) (aliases: $(BINARY_NAME), $(ALIAS_NAME))"

test:
	@echo "Running unit & golden tests..."
	@go test -v ./...

check-example: build
	@echo "Running parkour check on cm-beetle-multi fixture..."
	@./$(BIN_DIR)/$(CLI_NAME) check test/fixtures/cm-beetle-multi || true

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BIN_DIR) test/output /tmp/parkour-*
	@echo "Clean complete."

install: build
	@echo "Installing $(CLI_NAME) to $(shell go env GOPATH)/bin/..."
	@cp $(BIN_DIR)/$(CLI_NAME) $(shell go env GOPATH)/bin/
	@cp $(BIN_DIR)/$(BINARY_NAME) $(shell go env GOPATH)/bin/
	@cp $(BIN_DIR)/$(ALIAS_NAME) $(shell go env GOPATH)/bin/
	@echo "Installed $(CLI_NAME) and $(ALIAS_NAME) to $(shell go env GOPATH)/bin/"
