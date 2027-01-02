// Web Worker for C64 emulation
// Runs emulation in a separate thread to avoid blocking the main thread

let _go = null;
let _wasmInstance = null;
let _wasmAudioInit = null;
let _wasmAudioSetRunning = null;
let _isRunning = false;
let _emulateFunction = null;
let _getSurfacePointerFunction = null;
let _getSurfaceLenFunction = null;
let _getDisplayWidthFunction = null;
let _getDisplayHeightFunction = null;
let _keyPressedFunction = null;
let _keyReleasedFunction = null;

let _isInitialized = false;
let _wasmSurfaceView = null;
let _lastSurfacePtr = 0;
let _lastSurfaceLen = 0;
let _lastAudioWasmBuffer = null;
const _audioViewsCache = new Map();

const _videoPool = [];
const _audioPool = [];

// Audio gating: the worker does not generate audio until the main thread
// confirms the AudioContext is in 'running' state (after user interaction).
let _audioEnabled = false;

self.onmessage = async function(e) {
    const { type, data } = e.data;

    if (type === 'init') {
        if (!_isInitialized) {
            await initWorker(data);
        }
        return;
    }

    // Single guard: ignore any command until WASM is ready
    if (!_isInitialized) {
        return;
    }

    switch (type) {
        case 'start':
            startEmulation();
            break;

        case 'stop':
            stopEmulation();
            break;

        case 'keyPressed':
            _keyPressedFunction(data);
            break;

        case 'keyReleased':
            _keyReleasedFunction(data);
            break;

        case 'getFrame': {
            const width = _getDisplayWidthFunction();
            const height = _getDisplayHeightFunction();
            const surfaceData = getWasmSurfaceView();

            // Reuse a recycled Uint8Array if available and of the same length
            let fc = _videoPool.pop();
            if (!fc || fc.length !== surfaceData.length) {
                fc = new Uint8Array(surfaceData.length);
            }

            fc.set(surfaceData);
            self.postMessage({ type: 'frameData', data: { surfaceData: fc, width, height } }, [fc.buffer]);
            break;
        }

        case 'recycleFrame':
            if (_videoPool.length < 4) {
                _videoPool.push(data);
            }
            break;

        case 'recycleAudio':
            if (_audioPool.length < 8) {
                _audioPool.push(data);
            }
            break;

        case 'audioReady':
            // Main thread confirms AudioContext is running: enable audio production
            _audioEnabled = true;
            if (_wasmAudioSetRunning) {
                _wasmAudioSetRunning(true);
            }
            break;
    }
};

function getWasmSurfaceView() {
    const ptr = _getSurfacePointerFunction();
    const len = _getSurfaceLenFunction();
    if (!_wasmSurfaceView || _wasmSurfaceView.buffer.byteLength === 0 || _lastSurfacePtr !== ptr || _lastSurfaceLen !== len) {
        _lastSurfacePtr = ptr;
        _lastSurfaceLen = len;
        _wasmSurfaceView = new Uint8Array(_wasmInstance.exports.mem.buffer, ptr, len);
    }
    return _wasmSurfaceView;
}

function getWasmAudioView(ptr, samples) {
    const currentBuffer = _wasmInstance.exports.mem.buffer;
    // If Go expanded memory (memory.grow), clear the cache
    if (_lastAudioWasmBuffer !== currentBuffer) {
        _lastAudioWasmBuffer = currentBuffer;
        _audioViewsCache.clear();
    }
    let view = _audioViewsCache.get(ptr);
    if (!view || view.length !== samples) {
        view = new Float32Array(currentBuffer, ptr, samples);
        _audioViewsCache.set(ptr, view);
    }
    return view;
}

async function initWorker(config) {
    try {
        // Load wasm_exec.js
        importScripts(config.wasmExecUrl);

        // Build the config read by the Go code (main/main.go does
        // js.Global().Get("symphonyConfig") and exits if undefined).
        // In the worker js.Global() is self, so it must be set before _go.run().
        const symphonyConfig = {
            useStub: false,
            cartridgeName: config.cartridgeName || 'mayhem.crt',
            cartridgeBuffer: undefined,
            // wasm.html has no console UI: by default the worker starts without VT100 shell
            noShell: config.noShell !== false,
            consoleAuth: config.consoleAuth === true,
            consoleUser: config.consoleUser || '',
            consolePass: config.consolePass || '',
        };

        // The worker downloads the cartridge buffer (fetch is available in workers).
        // main.go requires cartridgeBuffer non-null when cartridgeName is set.
        if (symphonyConfig.cartridgeName) {
            const cartResp = await fetch(symphonyConfig.cartridgeName);
            if (!cartResp.ok) {
                throw new Error('Unable to load cartridge "' + symphonyConfig.cartridgeName + '" (HTTP ' + cartResp.status + ')');
            }
            symphonyConfig.cartridgeBuffer = await cartResp.arrayBuffer();
        }

        self.symphonyConfig = symphonyConfig;

        _go = new Go();

        // Load and instantiate the WASM module
        const result = await WebAssembly.instantiateStreaming(
            fetch(config.wasmUrl),
            _go.importObject
        );

        _wasmInstance = result.instance;

        // Run the Go module
        _go.run(_wasmInstance).catch(err => {
            self.postMessage({ type: 'error', data: 'Go runtime error: ' + err.message });
        });

        // Wait for functions to be registered
        await waitForFunctions();

        // Configure audio: the worker reads samples from WASM memory and sends them to the main thread via postMessage
        setupAudioBridge();

        _isInitialized = true;

        self.postMessage({
            type: 'initComplete',
            data: {
                surfacePointer: _getSurfacePointerFunction(),
                surfaceLen: _getSurfaceLenFunction(),
                width: _getDisplayWidthFunction(),
                height: _getDisplayHeightFunction()
            }
        });
    } catch (error) {
        self.postMessage({ type: 'error', data: error.message });
        return;
    }

    // Automatically start emulation only if init succeeded
    startEmulation();
}

function waitForFunctions(maxAttempts = 50) {
    return new Promise((resolve, reject) => {
        let attempts = 0;

        function check() {
            const allReady = [
                _emulateFunction = self.emulate,
                _wasmAudioInit = self.wasmAudioInit,
                _wasmAudioSetRunning = self.wasmAudioSetRunning,
                _getSurfacePointerFunction = self.getSurfacePointer,
                _getSurfaceLenFunction = self.getSurfaceLen,
                _getDisplayWidthFunction = self.getDisplayWidth,
                _getDisplayHeightFunction = self.getDisplayHeight,
                _keyPressedFunction = self.keyPressed,
                _keyReleasedFunction = self.keyReleased,
            ].every(fn => typeof fn === 'function');

            if (allReady) {
                resolve();
                return;
            }

            if (++attempts >= maxAttempts) {
                reject(new Error('Timeout: WASM functions not registered'));
                return;
            }

            setTimeout(check, 10);
        }

        check();
    });
}

// onAudioSamplesReady callback invoked by the Go code: receives (ptr, samples)
// ptr is the address in WASM linear memory of the first float32 sample
function onAudioSamplesReady(ptr, samples) {
    // If audio is not enabled (main thread not ready), discard samples
    if (!_audioEnabled || samples <= 0) {
        return;
    }
    const samplesArray = getWasmAudioView(ptr, samples);
    // Reuse a recycled Float32Array if available and of the same length
    let copy = _audioPool.pop();
    if (!copy || copy.length !== samples) {
        copy = new Float32Array(samples);
    }
    copy.set(samplesArray);
    self.postMessage({ type: 'audio', data: { samples: copy } }, [copy.buffer]);
}

// Configure the audio bridge for the worker
// The Go code registers wasmAudioInit(ctx, sampleRate, onSamplesReady)
// In the worker there is no AudioContext, so we pass undefined and
// provide a callback that reads from WASM memory and sends to the main thread.
// Audio production stays disabled (_audioEnabled = false) until the
// main thread sends 'audioReady' (AudioContext running after user interaction).
function setupAudioBridge() {
    const sampleRate = 44100;
    // Initialize audio in the Go code
    // Pass undefined for audioCtx (not available in the worker)
    // The Go code stores the callback and uses it in Write()
    // undefined (not null): the Go code does audioCtx.Get("state") and would panic on null
    _wasmAudioInit(undefined, sampleRate, onAudioSamplesReady);
    // Audio disabled: the Go code will not generate samples until 'audioReady' arrives
    _wasmAudioSetRunning(false);
}

function startEmulation() {
    if (_isRunning) {
        return;
    }
    _isRunning = true;
    emulateLoop();
}

function stopEmulation() {
    _isRunning = false;
}

function emulateLoop() {
    if (!_isRunning) {
        return;
    }
    _emulateFunction()
    setTimeout(emulateLoop, 0);
}