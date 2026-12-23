.PHONY: help build test run pack-workspace docker-build clean

help:
	@echo "AccordBible Agents — Makefile targets:"
	@echo "  make build           Build accordbible-agent-server (with embedded Web/PWA UI)"
	@echo "  make test            Run Go unit & integration tests"
	@echo "  make run             Start accordbible-agent-server on port 33378"
	@echo "  make pack-workspace  Verify workspace Python scripts and rebuild accordbible-agentic-workspace.zip"
	@echo "  make docker-build    Build Docker image"
	@echo "  make clean           Remove compiled binaries"

build:
	cd server && go build -o bin/accordbible-agent-server ./cmd/accordbible-agent-server

test:
	cd server && go test -v ./...

run: build
	./server/bin/accordbible-agent-server --generate-token

pack-workspace:
	python3 scripts/adapt_and_pack_workspace.py --pack-only

docker-build:
	docker build -f docker/Dockerfile -t accordbible-agent-server:latest .

clean:
	rm -rf server/bin
