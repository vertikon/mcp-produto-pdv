.PHONY: dev build test clean

# Development
dev:
	go run cmd/main.go

# Build
build:
	go build -o bin/app cmd/main.go

# Test
test:
	go test ./...

test-coverage:
	go test -cover ./...

# Docker
docker-build:
	docker build -t mcp-produto-pdv .

docker-run:
	docker run -p 8080:8080 mcp-produto-pdv

# Clean
clean:
	rm -rf bin/
	go clean

# Database
db-migrate:
	@echo "Run database migrations here"

# Lint
lint:
	golangci-lint run
