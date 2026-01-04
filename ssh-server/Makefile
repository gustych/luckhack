.PHONY: build run test migrate clean

# Database connection (set via environment or .env)
DB_URL ?= $(DATABASE_URL)

build:
	go build -o bin/luckhack-ssh ./cmd/server

run: build
	./bin/luckhack-ssh

test:
	go test -v ./...

# Run database migrations
migrate:
ifndef DB_URL
	$(error DB_URL or DATABASE_URL is not set)
endif
	psql "$(DB_URL)" -f pkg/db/schema.sql
	@echo "Migration complete"

# Check if database is ready
db-ready:
ifndef DB_URL
	$(error DB_URL or DATABASE_URL is not set)
endif
	@psql "$(DB_URL)" -c "SELECT 1" > /dev/null 2>&1 && echo "Database is ready" || echo "Database not ready"

db-auto-migrate: db-ready migrate

clean:
	rm -rf bin/
