BINARY := gateway
IMAGE  ?= bkn-api-gateway

.PHONY: run build test vet lint docker docker-run compose-up compose-down tidy

run:
	go run ./cmd/gateway

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/$(BINARY) ./cmd/gateway

test:
	go test ./... -race -count=1

vet:
	go vet ./...

lint:
	gofmt -l . && go vet ./...

tidy:
	go mod tidy

docker:
	docker build -t $(IMAGE):latest .

docker-run:
	docker run --rm -p 8000:8000 --env-file .env $(IMAGE):latest

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down