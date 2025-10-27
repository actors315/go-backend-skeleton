.PHONY: build run test clean docker-up docker-down

# Build the application
build:
	go build -o bin/main ./cmd/main.go

# Run the application
run:
	go run ./cmd/main.go

# Run tests
test:
	go test ./... -v

# Clean build artifacts
clean:
	rm -rf bin/

# Start docker services
docker-up:
	docker-compose up --build

# Stop docker services
docker-down:
	docker-compose down