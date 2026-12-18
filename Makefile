.PHONY: up down dev migrate migrate\:fresh migrate\:status db\:seed test lint check

up: ; docker compose up -d --wait && docker compose exec -T postgres psql -U agentsrouter -d agentsrouter -v ON_ERROR_STOP=1 -q < database/roles.sql && docker compose exec -T postgres-test psql -U agentsrouter -d test -v ON_ERROR_STOP=1 -q < database/roles.sql
down: ; docker compose down
dev: ; laravel dev
migrate: ; laravel migrate --database owner
migrate\:fresh: ; laravel migrate:fresh --database owner --seed
migrate\:status: ; laravel migrate:status --database owner
db\:seed: ; laravel db:seed
test: ; npm run build --silent >/dev/null && go test -race -count=1 ./...
lint: ; golangci-lint run ./...
check: lint test ; npm run check && git diff --exit-code
