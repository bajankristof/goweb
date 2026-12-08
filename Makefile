VERSION ?= 0.0.0-dev

build: sqlc
	go build -ldflags "-X github.com/bajankristof/goweb.Version=$(VERSION)" -o ./bin/goweb ./cmd/goweb

fmt:
	go fmt ./...

vet:
	go mod tidy
	go mod verify
	go vet ./...

lint:
	golangci-lint run

dev:
	air

sqlc:
	sqlc generate

migration:
	(cd sqlstore/schema && goose create new sql)

# install: build
# 	@sudo ln -s $(shell pwd)/bin/goweb /usr/local/bin/goweb
