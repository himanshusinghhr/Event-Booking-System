.PHONY: build run test docker-up docker-down

build:
	go build -o build/api ./cmd/api/

run: build
	./build/api

test:
	go test -race -cover ./...

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down -v
