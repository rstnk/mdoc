PROJECT := mdoc
BIN_DIR := bin
INSTALL_DIR := $(HOME)/.local/bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the project
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(PROJECT) ./cmd/mdoc

.PHONY: run
run: ## Run the CLI from source (make run ARGS="notes.md --theme dark")
	go run ./cmd/mdoc $(ARGS)

.PHONY: version
version: ## Show the version used for builds
	@echo $(VERSION)

.PHONY: test
test: ## Run tests
	go test -v ./...

.PHONY: lint
lint: ## Run static checks
	go vet ./...

.PHONY: fmt
fmt: ## Format Go files
	go fmt ./...

.PHONY: modernize
modernize: ## Apply Go modernization fixes
	go fix ./...

.PHONY: tidy
tidy: ## Tidy Go modules
	go mod tidy

.PHONY: install
install: build ## Install mdoc to ~/.local/bin
	@mkdir -p $(INSTALL_DIR)
	install $(BIN_DIR)/$(PROJECT) $(INSTALL_DIR)/$(PROJECT)
	rm -rf $(BIN_DIR)

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BIN_DIR)
