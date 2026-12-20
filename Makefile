.PHONY: fmt vet test run-store

fmt vet test:
	go $@ ./...

run-store:
	go run ./cmd/store
