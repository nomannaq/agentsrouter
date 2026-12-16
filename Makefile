.PHONY: up down migrate test lint check

up: ; docker compose up -d --wait
down: ; docker compose down
migrate: ; laravel migrate
test: ; go test -race -count=1 ./...
lint: ; golangci-lint run ./...
check: lint test ; npm run check && git diff --exit-code
