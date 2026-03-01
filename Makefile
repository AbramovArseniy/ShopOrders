.PHONY: build
run:
	go run ./cmd/apiserver
build:
	go build -v ./cmd/apiserver
migrate:
	go run ./cmd/migrations
test:
	go test -v -race ./...
sqlc:
	docker run --rm -v "$(PWD):/src" -w /src sqlc/sqlc generate

.DEFAULT_GOAL := run