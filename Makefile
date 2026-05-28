# Kiro macOS Sandbox Power - Build Tooling
# Builds and tests both components: agent/ and mcp-power/

GO ?= go

.PHONY: all build test vet clean lint agent-build agent-test mcp-build mcp-test

all: build test vet

# Build both components
build: agent-build mcp-build

# Test both components
test: agent-test mcp-test

# Run go vet on both components
vet:
	cd agent && $(GO) vet ./...
	cd mcp-power && $(GO) vet ./...

# Clean build artifacts
clean:
	rm -f agent/agent
	rm -f mcp-power/mcp-power

# Lint: vet + build (basic lint)
lint: vet build

# Agent targets
agent-build:
	cd agent && $(GO) build -o agent .

agent-test:
	cd agent && $(GO) test ./...

# MCP Power targets
mcp-build:
	cd mcp-power && $(GO) build -o mcp-power .

mcp-test:
	cd mcp-power && $(GO) test ./...
