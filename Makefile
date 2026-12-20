.PHONY: fmt vet test

fmt vet test:
	@packages=$$(go list ./...) || exit 1; \
	if [ -n "$$packages" ]; then \
		go $@ ./...; \
	else \
		echo "make $@: в модуле пока нет Go-пакетов"; \
	fi
