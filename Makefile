.PHONY: build vet lint run buff buf smoke

build:
	go build ./...

vet:
	go vet ./...

# требует golangci-lint: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
lint:
	go fmt ./...
	golangci-lint run ./...

run:
	go run ./cmd/sso/

smoke:
	bash ./scripts/smoke.sh

buff:
	buf format -w ./proto

buf:
	buf generate