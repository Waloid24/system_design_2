.PHONY: fmt vet test run-store run-analysis run-gateway

fmt vet test:
	go $@ ./...

run-store:
	go run ./cmd/store

run-analysis:
	go run ./cmd/analysis

run-gateway:
	go run ./cmd/gateway
