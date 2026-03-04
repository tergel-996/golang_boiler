.PHONY: run build test clean migrate-up migrate-down sqlc help dev

run:
	go run cmd/main.go

dev:
	air

build:
	go build -o geni-core cmd/main.go

test:
	go test -v ./...

clean:
	rm -f geni-core
	rm -rf tmp/

sqlc:
	sqlc generate

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir internal/db/migrations -seq $$name

migrate-up:
	migrate -path internal/db/migrations -database "postgres://postgres:postgres@localhost:5432/asset?sslmode=disable" up

migrate-down:
	migrate -path internal/db/migrations -database "postgres://postgres:postgres@localhost:5432/asset?sslmode=disable" down

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

lint:
	golangci-lint run

lint-fix:
	golangci-lint run --fix

help:
	@echo "Available commands:"
	@echo "  make run           - Run the application"
	@echo "  make dev           - Run with hot reload (air)"
	@echo "  make build         - Build the application"
	@echo "  make test          - Run tests"
	@echo "  make clean         - Clean build artifacts"
	@echo "  make sqlc          - Generate sqlc code"
	@echo "  make migrate-create- Create a new migration"
	@echo "  make migrate-up    - Run migrations"
	@echo "  make migrate-down  - Rollback migrations"
	@echo "  make lint          - Run golangci-lint"
	@echo "  make lint-fix      - Run golangci-lint with auto-fix"
	@echo "  make docker-up     - Start docker containers"
	@echo "  make docker-down   - Stop docker containers"
	@echo "  make docker-logs   - View docker logs"
