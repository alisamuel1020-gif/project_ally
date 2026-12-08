.PHONY: run build db-up db-down db-logs tidy

run:
	go run cmd/server/main.go

build:
	go build -o bin/ally cmd/server/main.go

db-up:
	docker compose up -d

db-down:
	docker compose down

db-logs:
	docker compose logs -f db

tidy:
	go mod tidy

DB_URL=postgres://ally_user:ally_pass@localhost:5433/ally_db?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

test:
	go test ./... -v

test-unit:
	go test ./internal/auth/... ./pkg/response/... -v

test-integration:
	go test ./internal/handler/... -v
