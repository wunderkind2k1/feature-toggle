# Feature Toggle System

A comprehensive feature toggle solution written in Go, supporting Server-side usage, Browser (WASM), and Universal Runtimes (WASI/Node.js).

## Architecture

1.  **Core**: `pkg/toggle` contains the logic for fetching configuration and managing state.
2.  **Server**: `cmd/server` serves the `features.json` config and static files.
3.  **Browser WASM**: `cmd/wasm` compiles to `main.wasm` to run in browsers, fetching config via HTTP.
4.  **WASI**: `cmd/wasi` compiles to a WASI module that runs in compatible runtimes (e.g., Node.js), fetching config via Filesystem (or HTTP if supported).

## Requirements

- Go 1.25+
- Node.js 20+ (for WASI test)
- Make (optional)

## Quick Start

The project provides a `Makefile` to build everything with one command:

```bash
make all
```

### 1. Run the Server
The server hosts `features.json` and the web demo.
```bash
make run-server
```
Server runs at `http://localhost:8085`.

### 2. Browser Demo
1.  Ensure the server is running.
2.  Open [http://localhost:8085/web/index.html](http://localhost:8085/web/index.html).
3.  Modify `features.json` on the server (the file in the root) and observe changes in the browser automatically (every 2-5 seconds).

### 3. WASI Demo (Node.js)
The WASI module demonstrates using the same Go logic in a non-Go environment.
```bash
make run-wasi-test
```
or manually:
```bash
node cmd/wasi/runner.js
```
This runs the WASI module which reads `features.json` from the current directory and allows interactive querying via commands (simulated in the runner).

## API Usage

### Browser (JavaScript)
The WASM exposes a global `window.featureToggle` object:
```javascript
window.featureToggle.start(intervalMs); // Start fetching
let val = window.featureToggle.get("feature_key"); // Get value
```

### WASI (CLI/Stdio)
The WASI module operates in interactive mode via Stdin:
```
get dark_mode
> VALUE dark_mode: true
```

## Structure
- `pkg/toggle`: Go library.
- `web`: HTML assets and WASM binary.
- `cmd/server`: HTTP server source.
- `cmd/wasm`: Browser WASM source.
- `cmd/wasi`: WASI source & Node runner.
