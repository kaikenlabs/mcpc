ROOT_DIR := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
GOBIN := ${ROOT_DIR}/bin
PROJECT_NAME := mcpc
COMMIT_HASH := $(shell git rev-parse HEAD)
DATE := $(shell date)
# make `go install` use this as the installation path
export GOBIN

# Define tools with their import paths and versions (format: tool:path:version)
# Version can be a specific version (v1.61.0), 'latest', or empty (defaults to latest)
define TOOLS
    gojq:github.com/itchyny/gojq/cmd/gojq:latest
    gofumpt:mvdan.cc/gofumpt:v0.7.0
    gotest:github.com/rakyll/gotest:latest
    godepgraph:github.com/kisielk/godepgraph:latest
    goimports:golang.org/x/tools/cmd/goimports:latest
endef

# Convert the TOOLS definition into variables
# Extracts tool name, path, and version (defaults to 'latest' if not specified)
$(foreach tool,$(shell echo '$(TOOLS)' | tr ' ' '\n' | grep .:),\
    $(eval TOOL_NAME := $(word 1,$(subst :, ,$(tool))))\
    $(eval TOOL_PATH := $(word 2,$(subst :, ,$(tool))))\
    $(eval TOOL_VERSION := $(or $(word 3,$(subst :, ,$(tool))),latest))\
    $(eval INSTALL_$(TOOL_NAME) := go install $(TOOL_PATH)@$(TOOL_VERSION))\
    $(eval $(TOOL_NAME) := ${GOBIN}/$(lastword $(subst /, ,$(TOOL_PATH)))))

ARGS ?=

DEPGRAPH_FLAGS := -p go.uber.org,github.com,google.golang.org -novendor -nostdlib -s

default: build

.PHONY: tidy
tidy: ## Runs go mod tidy
	@go mod tidy

.PHONY: tools
tools: ## Installs all tools
	@$(foreach tool,$(shell echo '$(TOOLS)' | tr ' ' '\n' | grep .:),\
		$(INSTALL_$(word 1,$(subst :, ,$(tool)))) && ) true
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b ${GOBIN} v2.6.2

.PHONY: test
test: ## runs all go tests
	@echo "\033[92mRunning tests...\033[0m"
	@${gotest} -v -short -cover ./...

.PHONY: race
race: ## run all tests using RACE detector
	@echo "\033[92mRunning tests with RACE detector...\033[0m"
	@${gotest} -race -v ./...

lint: ## Lint the files
	@echo "\033[92mRunning linters...\033[0m"
	@${gofumpt} -l -w .
	@bin/golangci-lint run

build: tidy ## Build the binary file
	@echo "\033[92mBuilding project binary\033[0m"
	@go build -v -o $(GOBIN)/$(PROJECT_NAME) main.go

.PHONY: clean
clean: ## removes build artifacts and tools
	@echo "\033[92mCleaning up build artifacts\033[0m"
	@rm -rf $(GOBIN)

dependency-graph: ## Creates a dependency graph
	@$(foreach comp,$(COMPONENTS),\
		$(godepgraph) $(DEPGRAPH_FLAGS) ./cmd/$(comp) | dot -Tpng -o docs/images/dep-graph-$(comp).png;)

help: ## Display this help screen
	  @grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
