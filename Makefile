SHELL := /bin/sh

.PHONY: run test build

run:
	docker compose up --build

test:
	go test ./... -v

build:
	go build ./...
