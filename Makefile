# Python is used only for portable development checks, never by the kernel.
PYTHON ?= python
ifeq ($(OS),Windows_NT)
export CGO_ENABLED := 1
endif

.PHONY: fmt docs vet lint test cover fuzz-short check
fmt:
	$(PYTHON) -m unittest discover -s tools -p "test_*.py"
	$(PYTHON) tools/check.py fmt
docs:
	$(PYTHON) tools/check_readme.py
vet:
	go vet ./...
lint:
	golangci-lint run
	staticcheck ./...
test:
	go test ./... -race -count=1
cover:
	$(PYTHON) tools/check.py cover
fuzz-short:
	$(PYTHON) tools/check.py fuzz-short
check: docs fmt vet lint test cover fuzz-short
	go build ./...

.PHONY: release-check
release-check:
	$(PYTHON) tools/release_check.py
