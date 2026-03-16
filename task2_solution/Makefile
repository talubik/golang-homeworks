.PHONY: all run build open down
run:
	docker compose up --build -d

build:
	go build ./...

fmt :
	go fmt ./...

lint:
	golangci-lint run ./...

test:
	go test ./...

down:
	docker compose down --rmi local -v

open:
	xdg-open http://localhost:8080/swagger/index.html

all: run
