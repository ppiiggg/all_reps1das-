.PHONY: run build test dev up down

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v -cover

dev:
	docker compose up -d

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f api

db-migrate:
	migrate -path migrations -database "$$DB_DSN" up
