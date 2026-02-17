.PHONY: fmt vet test test-race run

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

run:
	go run ./cmd/api
