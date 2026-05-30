.PHONY: up down run test test-integration test-coverage migrate lint fmt vet

up:
	docker compose up -d

down:
	docker compose down

run:
	go run ./cmd/api

test:
	go test ./... -v -count=1

test-integration:
	go test -tags=integration ./... -count=1 -v

test-coverage:
	go test ./... -coverprofile=coverage.out && go tool cover -html=coverage.out

migrate:
	docker compose exec postgres psql -U user -d mundoinvest -f /docker-entrypoint-initdb.d/001_init.sql

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	golangci-lint run ./...
