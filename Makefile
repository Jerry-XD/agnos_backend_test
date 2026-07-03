.PHONY: run build test test-cover lint tidy migrate migrate-down migrate-status seed docker

run:
	go run . --environment local

build:
	go build -o bin/agnos_backend_test .

test:
	go test ./...

test-cover:
	go test -cover ./...

lint:
	go vet ./...
	gofmt -l .

tidy:
	go mod tidy

# Apply pending SQL migrations via the app binary.
migrate:
	go run . --environment local --migrate

# Roll back the most recent migration.
migrate-down:
	go run . --environment local --migrate-down 1

# Insert sample test data (idempotent). Run after migrate.
seed:
	go run . --environment local --seed

# Show migration status via the sql-migrate CLI (reads dbconfig.yml + env).
migrate-status:
	go run github.com/rubenv/sql-migrate/sql-migrate@latest status -env=local

docker:
	docker build -t agnos_backend_test .
