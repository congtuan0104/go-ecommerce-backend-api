CONFIG ?= config/local.yaml
COMPOSE = docker compose -f deployments/compose.yaml

.PHONY: run test vet up down
run:
	go run ./cmd/server -config $(CONFIG)
test:
	go test ./...
vet:
	go vet ./...
up:
	$(COMPOSE) up -d --wait
down:
	$(COMPOSE) down

# Set GOOSE_DBSTRING to a PostgreSQL connection URL before running migrations.
GOOSE ?= goose
export GOOSE_DRIVER := postgres

.PHONY: migrate-create migrate-status migrate-up migrate-down
migrate-create:
	@test -n "$(NAME)" || (echo "Usage: make migrate-create NAME=create_users"; exit 1)
	$(GOOSE) -dir migrations create "$(NAME)" sql
migrate-status:
	@test -n "$$GOOSE_DBSTRING" || (echo "Set GOOSE_DBSTRING first"; exit 1)
	$(GOOSE) -dir migrations status
migrate-up:
	@test -n "$$GOOSE_DBSTRING" || (echo "Set GOOSE_DBSTRING first"; exit 1)
	$(GOOSE) -dir migrations up
migrate-down:
	@test -n "$$GOOSE_DBSTRING" || (echo "Set GOOSE_DBSTRING first"; exit 1)
	$(GOOSE) -dir migrations down
