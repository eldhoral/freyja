.PHONY: test run-local run-docker mock clean

# 1. Run unit tests
test:
	go test ./... -count=1

# 2. Build and run (without Docker)
run-local:
	go build -o bin/voca cmd/main.go
	./bin/voca

# 3. Build and run (with Docker)
run-docker:
	docker-compose up -d --build

# 4. Generate mocks with mockery
mock:
	mockery --dir=domain --output=domain/mocks --outpkg=mocks --all

# Stop docker containers
docker-stop:
	docker-compose down

# Clean build artifacts
clean:
	rm -rf bin/

# Run tests with coverage
test-cover:
	go test ./... -coverprofile=coverage.out -count=1
	go tool cover -func=coverage.out

# Run tests with race detector
test-race:
	go test ./... -race -count=1
