GOBIN_DIR ?= $(shell go env GOBIN)
GOPATH_DIR ?= $(shell go env GOPATH)

WAILS := $(shell if [ -n "$(GOBIN_DIR)" ] && [ -x "$(GOBIN_DIR)/wails" ]; then echo "$(GOBIN_DIR)/wails"; elif [ -x "$(GOPATH_DIR)/bin/wails" ]; then echo "$(GOPATH_DIR)/bin/wails"; else echo "wails"; fi)

.PHONY: build
build:
	@echo "Using Wails binary: $(WAILS)"
	$(WAILS) build -m

.PHONY: dev
dev:
	@echo "Using Wails binary: $(WAILS)"
	$(WAILS) dev
