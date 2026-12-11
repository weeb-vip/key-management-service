.PHONY: gql generate create-migration migrate migrate-create test mocks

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
	go test ./...

mocks:
	go run go.uber.org/mock/mockgen -destination=./mocks/mock_key_repository.go -package=mocks github.com/weeb-vip/key-management-service/internal/db/repositories/key KeyRepositoryImpl
	go run go.uber.org/mock/mockgen -destination=./mocks/mock_key_service.go -package=mocks github.com/weeb-vip/key-management-service/internal/services/key KeyServiceImpl
