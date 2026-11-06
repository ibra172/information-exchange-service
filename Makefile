.PHONY: generate test vet build migrate-create migrate-up migrate-down migrate-action

generate:
	go tool oapi-codegen -config internal/api/codegen.yaml internal/api/openapi.yaml

test:
	go test ./...

vet:
	go vet ./...

build:
	go build -o bin/server ./cmd/server

# Пример создания миграции: make migrate-create seq=add_threat_field
migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Укажите имя миграции: make migrate-create seq=add_threat_field"; \
		exit 1; \
	fi
	docker compose run --rm --no-deps --user "$$(id -u):$$(id -g)" --entrypoint migrate postgres-migrate \
		create -ext sql -dir /migrations -seq "$(seq)"

migrate-up:
	@$(MAKE) migrate-action action=up

migrate-down:
	@$(MAKE) migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Укажите действие: make migrate-action action=up"; \
		exit 1; \
	fi
	docker compose run --rm postgres-migrate "$(action)"
