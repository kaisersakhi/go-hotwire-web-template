# Load .env (local development only) and export its variables.
-include .env
export

.PHONY: help dev run worker build test e2e e2e-install generate migrate fmt vet tidy clean

help: ## List the targets
	@grep -hE '^[a-z0-9-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

# template:new:start
.PHONY: new
new: ## Turn the template into your project: make new MODULE=github.com/you/blog [NAME=blog] [TITLE="Blog"]
	@go run scripts/new.go -module "$(MODULE)" -name "$(NAME)" -title "$(TITLE)"

# template:new:end

dev: ## Run with live reload (rebuilds on .go, .templ, .css and .js changes)
	go tool air

run: generate migrate ## Generate, migrate and start the server once
	go run ./cmd/app serve

worker: generate migrate ## Start only the job workers (pair with MODE=web on the server)
	MODE=worker go run ./cmd/app serve

build: generate ## Build the production binary into bin/app
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/app ./cmd/app

test: generate ## Run the tests (no browser)
	go test ./...

e2e: generate ## Run the browser tests with Playwright (HEADED=1 to watch)
	go test -tags e2e -count=1 ./internal/web/e2e/... $(if $(HEADED),-args -headed)

e2e-install: ## Install Chromium for the browser tests (once per machine)
	go tool playwright install chromium

generate: ## Compile templ templates to Go
	go tool templ generate

migrate: ## Apply database migrations
	go run ./cmd/app migrate

fmt: ## Format Go and templ code
	go fmt ./...
	go tool templ fmt .

vet: ## Run go vet, browser tests included
	go vet -tags e2e ./...

tidy: ## Tidy go.mod
	go mod tidy

clean: ## Remove build output and the development database
	rm -rf bin tmp storage/*.db*
