.PHONY: up down detector dev migrate migrate\:fresh migrate\:status db\:seed test test-detector eval-security lint check

up: ; docker compose up -d --wait && docker compose exec -T postgres psql -U agentsrouter -d agentsrouter -v ON_ERROR_STOP=1 -q < database/roles.sql && docker compose exec -T postgres-test psql -U agentsrouter -d test -v ON_ERROR_STOP=1 -q < database/roles.sql
down: ; docker compose --profile detector down
detector: ; docker compose up -d --build detector && curl -sf --retry 60 --retry-delay 1 --retry-all-errors http://localhost:8090/health
dev: ; laravel dev
migrate: ; laravel migrate --database owner
migrate\:fresh: ; laravel migrate:fresh --database owner --seed
migrate\:status: ; laravel migrate:status --database owner
db\:seed: ; laravel db:seed
test: ; npm run build --silent >/dev/null && go test -race -count=1 ./...
test-detector: ; docker build --target test ./detector
eval-security: ; go test -tags eval -count=1 -timeout 1h -run TestEval -v ./internal/security
lint: ; golangci-lint run ./... && cd detector && golangci-lint run ./...
check: lint test ; npm run check && git diff --exit-code
