ifneq (,$(wildcard .env))
include .env
export
endif

DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= app
DB_SSLMODE ?= disable

MIGRATIONS_DIR := ./migrations
DB_DSN := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)
GOOSE := GOTOOLCHAIN=auto go run github.com/pressly/goose/v3/cmd/goose@v3.26.0

.PHONY: run migrate-up migrate-down migrate-status

run:
	go run ./...

migrate-up:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" up

migrate-down:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" down

migrate-status:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" status
