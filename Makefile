.PHONY: gql generate create-migration migrate migrate-create test test-integration mocks

gql:
	go run github.com/99designs/gqlgen generate

generate: mocks gql

create-migration:
	go run github.com/golang-migrate/migrate/v4/cmd/migrate create -ext sql -dir db/migrations $(name)

migrate:
	go run cmd/main.go migrate up

migrate-create:
	migrate create -ext sql -dir db/migrations -seq $(name)

test:
	go test -count=1 ./...

# Needs a Postgres the DatabaseConfig__* variables point at (defaults:
# localhost:5432, postgres/postgres, e.g. `docker compose up -d postgres`).
# Each test creates and drops its own database.
test-integration:
	go test -tags integration -count=1 -v ./integration-tests/...

mocks:
	go run go.uber.org/mock/mockgen -destination=./mocks/mock_key_repository.go -package=mocks github.com/weeb-vip/key-management-service/internal/db/repositories/key KeyRepositoryImpl
	go run go.uber.org/mock/mockgen -destination=./mocks/mock_key_service.go -package=mocks github.com/weeb-vip/key-management-service/internal/services/key KeyServiceImpl
