# Local development. The API reads DATABASE_URL from the environment.
DATABASE_URL ?= postgres://gochirp:gochirp@localhost:5432/gochirp?sslmode=disable&connect_timeout=5
export DATABASE_URL

.PHONY: up down run test seed

up:
	docker compose up -d --wait

down:
	docker compose down

run:
	go build -o bin/api ./cmd/api
	./bin/api

test:
	go test -race ./...

# fill the database with a graph of 100,000 users (it empties it first)
seed:
	go run ./cmd/seed --users 100000 --seed 1
