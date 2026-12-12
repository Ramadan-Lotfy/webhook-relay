DB_URL ?= postgres://webhook:webhook@localhost:5433/webhook?sslmode=disable

.PHONY: up down migrate-up migrate-down run

up:
	docker compose up -d

down:
	docker compose down

migrate-up:
	goose -dir migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DB_URL)" down

run:
	go run ./cmd/server