.PHONY: run-api run-scheduler run-controller run-logstreamer migrate test

DB_URL="postgres://postgres:password@localhost:5432/automation?sslmode=disable"

run-api:
	go run cmd/api/main.go

run-scheduler:
	go run cmd/scheduler/main.go

run-controller:
	go run cmd/controller/main.go

run-logstreamer:
	go run cmd/logstreamer/main.go

# Uses golang-migrate CLI
migrate:
	migrate -path migrations -database $(DB_URL) up

test:
	go test -v ./...
