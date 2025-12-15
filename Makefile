.PHONY: all build-server build-wasm build-wasi clean run-server run-wasm-demo run-wasi-test

all: build-server build-wasm build-wasi

build-server:
	@echo "Building Server..."
	go build -o bin/server ./cmd/server/main.go

build-wasm:
	@echo "Building Browser WASM..."
	GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/wasm/main.go
	# Ensure wasm_exec.js is present (assuming it was copied previously or use go env)
	cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" web/wasm_exec.js || cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js || echo "Warning: wasm_exec.js not found, please copy manually."

build-wasi:
	@echo "Building WASI Module..."
	GOOS=wasip1 GOARCH=wasm go build -o cmd/wasi/main.wasm ./cmd/wasi/main.go

clean:
	rm -rf bin/ web/main.wasm cmd/wasi/main.wasm

run-server: build-server
	@echo "Running Server on port 8085..."
	./bin/server

run-wasm-demo: build-wasm
	@echo "Open http://localhost:8085/web/index.html after starting the server."

run-wasi-test: build-wasi
	@echo "Running WASI test with Node.js..."
	node cmd/wasi/runner.js
