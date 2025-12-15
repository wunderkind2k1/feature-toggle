const fs = require('fs');
const { WASI } = require('wasi');
const { argv, env } = require('process');
const { setTimeout } = require('timers/promises');

async function run() {
    // Create a temporary file for reading stdout (pipe simulation in Node WASI is tricky without proper stream handling)
    // Actually Node WASI allows passing custom Stdin/Stdout.

    // We'll use a simple approach: We will replace process.stdin/out? 
    // No, new WASI() options: stdin, stdout.

    // We need to communicate.
    // Let's use a temporary file for output to read? Or just capture console logs?
    // Node WASI writes stdout to the fd passed. default is 1 (process.stdout).
    // So we can capture process.stdout?
    // But verify: "outputs the fetched json".

    // To make it a "Test Setup", we want to send input and see output.
    // But Node WASI implementation writing to a pipe might be hard if we want to read it *while* it runs (blocking).

    // Wait, if execution blocks, we can't write to stdin dynamically unless we use a Worker or pre-fill stdin.
    // Pre-filling stdin is easiest for a test.

    const input = `get dark_mode
get beta_features
get max_items
exit
`;
    // Write input to a file
    fs.writeFileSync('wasi_input.txt', input);

    const wasi = new WASI({
        version: 'preview1',
        args: argv,
        env: { ...env, PWD: '/' }, // Set PWD for Go
        stdin: fs.openSync('wasi_input.txt', 'r'),
        stdout: 1,
        stderr: 2,
        preopens: {
            '/': '.', // Host current dir mapped to root
            '.': '.'  // Host current dir mapped to . for relative access
        }
    });

    const importObject = { wasi_snapshot_preview1: wasi.wasiImport };

    const wasm = await WebAssembly.compile(fs.readFileSync('./cmd/wasi/main.wasm'));
    const instance = await WebAssembly.instantiate(wasm, importObject);

    console.log("Running WASI...");
    wasi.start(instance);
    console.log("WASI Finished.");
}

run();
