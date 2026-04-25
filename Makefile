.DEFAULT_GOAL := help
BINARY := kompass
PKG := ./...

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the kompass binary into ./bin
	@mkdir -p bin
	go build -o bin/$(BINARY) ./cmd/kompass

.PHONY: run
run: ## Run kompass locally
	go run ./cmd/kompass -config config.yaml

.PHONY: test
test: ## Run unit tests
	go test $(PKG)

.PHONY: test-integration
test-integration: ## Run all tests including Spanner emulator integration tests
	SPANNER_EMULATOR_HOST=$${SPANNER_EMULATOR_HOST:-localhost:9010} go test $(PKG)

.PHONY: cover
cover: ## Run tests with coverage report
	go test -coverprofile=coverage.out $(PKG)
	go tool cover -func=coverage.out

.PHONY: lint
lint: ## Run golangci-lint (requires golangci-lint installed)
	golangci-lint run

.PHONY: fmt
fmt: ## Format the code
	gofmt -s -w .
	go vet $(PKG)

.PHONY: tidy
tidy: ## Tidy go.mod / go.sum
	go mod tidy

.PHONY: clean
clean: ## Remove build and coverage artifacts
	rm -rf bin coverage.out coverage.html
