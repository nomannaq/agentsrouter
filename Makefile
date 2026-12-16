-include .env
# Only what the relay and the tests need. The dashboard reads .env itself, and
# its tests read .env.testing, so DATABASE_URL must not be exported here.
export ROLE HTTP_ADDR CORE_DATABASE_URL TEST_DATABASE_URL DB_MAX_CONNS

.PHONY: up down migrate gen relay test lint check

up: ; docker compose up -d --wait
down: ; docker compose down
migrate: ; go run ./cmd/relay migrate && laravel migrate
gen: ; go tool sqlc generate -f db/sqlc.yaml && go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml
relay: ; go tool air -c .air.relay.toml
test: ; go test -race -count=1 ./...
lint: ; golangci-lint run ./...
check: gen lint test ; npm run check && git diff --exit-code
