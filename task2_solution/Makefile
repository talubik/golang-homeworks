.PHONY: all run build
run:
	docker compose up --build

build:
	go build ./...

fmt :
	go fmt ./...

lint:
	golangci-lint run ./...

test:
	go test ./...

all: run
