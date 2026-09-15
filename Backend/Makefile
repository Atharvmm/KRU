.PHONY: help tidy build run migrate migrate-status test vet fmt redis-up mysql-up

help:
	@echo "make tidy           - download dependencies"
	@echo "make migrate        - create database (if missing) and apply migrations/*.sql"
	@echo "make migrate-status - show applied migrations"
	@echo "make run            - run the API server (go run)"
	@echo "make build          - build binaries into ./bin"
	@echo "make test / vet / fmt"

tidy:
	go mod tidy

build:
	mkdir -p bin
	go build -o bin/kru-api ./cmd/api
	go build -o bin/kru-migrate ./cmd/migrate

run:
	go run ./cmd/api

migrate:
	go run ./cmd/migrate up

migrate-status:
	go run ./cmd/migrate status

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

# Local services via Homebrew
mysql-up:
	brew services start mysql

redis-up:
	brew services start redis
