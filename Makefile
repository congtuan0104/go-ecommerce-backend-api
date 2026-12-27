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
