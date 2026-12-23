.PHONY: fmt vet test test-integration run-store run-analysis run-gateway

fmt vet test:
	go $@ ./...

test-integration:
	go test -count=1 ./tests/integration

run-store:
	go run ./cmd/store

run-analysis:
	go run ./cmd/analysis

run-gateway:
	go run ./cmd/gateway
