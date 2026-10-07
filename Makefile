.PHONY: build vet lint run buff buf

build:
	go build ./...

vet:
	go vet ./...

# требует golangci-lint: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
lint:
	golangci-lint run ./...

run:
	go run ./cmd/sso/

buff:
	buf format -w ./proto

buf:
	buf generate