.PHONY: all build test test-verbose test-integration vet fmt lint tidy clean security check-all clean-all doctor try csql docker-down

# Default target
all: build test

## Build
build:
	go build ./...

## Unit tests (no CUBRID server required)
test:
	go test -race -count=1 ./...

test-verbose:
	go test -v -race -count=1 ./...

## Integration tests (requires CUBRID 11.4, as CI, or 11.2 on localhost:33000)
## Set CUBRID_DSN to override the default connection string.
CUBRID_DSN ?= cubrid://dba:@localhost:33000/demodb
test-integration:
	cd integration && CUBRID_DSN="$(CUBRID_DSN)" go test -tags integration -race -count=1 ./...

## Coverage report (opens in browser on macOS/Linux)
coverage:
	go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

## Code quality
vet:
	go vet ./...

fmt:
	gofmt -w .

lint: vet

## Dependency management
tidy:
	go mod tidy

## Clean generated files
clean:
	rm -f coverage.out

# Security scan
security:
	@which govulncheck > /dev/null 2>&1 && govulncheck ./... || echo "govulncheck not installed, skipping"

# Full check (all quality gates)
check-all: fmt vet lint security test

# Clean all artifacts
clean-all: clean
	rm -rf dist/ bin/

# Doctor check (verify tool availability)
doctor:
	@echo "=== Go Environment ==="
	@go version
	@echo ""
	@echo "=== Tools ==="
	@which golangci-lint > /dev/null 2>&1 && echo "✓ golangci-lint" || echo "✗ golangci-lint (optional)"
	@which govulncheck > /dev/null 2>&1 && echo "✓ govulncheck" || echo "✗ govulncheck (optional: go install golang.org/x/vuln/cmd/govulncheck@latest)"

# Local CUBRID in Docker. CUBRID_TEST_PORT and CUBRID_VERSION choose the port and the image.
CUBRID_TEST_PORT ?= 33000
LAB_COMPOSE = CUBRID_TEST_PORT=$(CUBRID_TEST_PORT) docker compose
CSQL = $(LAB_COMPOSE) exec -T --user cubrid cubrid csql -u dba demodb
# Pass SQL on as typed: without $(value) and unexport, Make would expand "$(...)" in the
# statement and could run it as a command on this machine.
export LAB_SQL = $(value SQL)
unexport SQL

try: ## Start CUBRID in Docker, wait until it answers and run a first query
	$(LAB_COMPOSE) up -d --wait
	@$(CSQL) -c "SELECT VERSION()"

csql: ## Open CUBRID's own SQL shell, or run one statement with SQL="..."
ifdef SQL
	@$(CSQL) -c "$$LAB_SQL"
else
	@$(LAB_COMPOSE) exec --user cubrid cubrid csql -u dba demodb
endif

docker-down: ## Stop CUBRID and keep the data
	$(LAB_COMPOSE) down
