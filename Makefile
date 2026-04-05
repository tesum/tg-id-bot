.PHONY: build run test vet docker-build up down logs pull

build:
	go build -o bin/bot ./cmd/bot/

run:
	go run ./cmd/bot/

test:
	go test ./...

vet:
	go vet ./...

docker-build:
	docker compose build

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

pull:
	git pull
	docker compose build
	docker compose up -d
