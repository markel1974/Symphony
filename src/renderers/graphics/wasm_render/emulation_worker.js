// Web Worker per l'emulazione C64
// Esegue l'emulazione in un thread separato per non bloccare il main thread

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

self.onmessage = async function(e) {
    const { type, data } = e.data;

    if (type === 'init') {
        if (!_isInitialized) {
            await initWorker(data);
        }
        return;
    }

    // Guardia unica: ignora qualsiasi comando finché WASM non è pronto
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

            // Prende un Uint8Array riciclato se disponibile e della stessa lunghezza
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
    // Se Go ha espanso la memoria (memory.grow), svuota la cache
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
        // Carica wasm_exec.js
        importScripts(config.wasmExecUrl);

        _go = new Go();

        // Carica e istanzia il modulo WASM
        const result = await WebAssembly.instantiateStreaming(
            fetch(config.wasmUrl),
            _go.importObject
        );

        _wasmInstance = result.instance;

        // Esegui il modulo Go
        _go.run(_wasmInstance).catch(err => {
            self.postMessage({ type: 'error', data: 'Go runtime error: ' + err.message });
        });

        // Aspetta che le funzioni siano registrate
        await waitForFunctions();

        // Configura l'audio: il worker legge i samples dalla memoria WASM e li invia al main thread tramite postMessage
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

    // Avvia automaticamente l'emulazione solo se l'init è andato a buon fine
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

// onAudioSamplesReady Callback invocata dal Go code: riceve (ptr, samples)
// ptr è l'indirizzo nella memoria lineare WASM del primo sample float32
function onAudioSamplesReady(ptr, samples) {
    if (samples <= 0) {
        return;
    }
    const samplesArray = getWasmAudioView(ptr, samples);
    // Prende un Float32Array riciclato se disponibile e della stessa lunghezza
    let copy = _audioPool.pop();
    if (!copy || copy.length !== samples) {
        copy = new Float32Array(samples);
    }
    copy.set(samplesArray);
    self.postMessage({ type: 'audio', data: { samples: copy } }, [copy.buffer]);
}

// Configura il bridge audio per il worker
// Il Go code registra wasmAudioInit(ctx, sampleRate, onSamplesReady)
// Nel worker non abbiamo AudioContext, quindi passiamo null e
// forniamo una callback che legge dalla memoria WASM e invia al main thread
function setupAudioBridge() {
    const sampleRate = 44100;
    // Inizializza l'audio nel Go code
    // Passiamo null per audioCtx (non disponibile nel worker)
    // Il Go code memorizza la callback e la usa in Write()
    _wasmAudioInit(null, sampleRate, onAudioSamplesReady);
    // Segna l'audio come "running" per permettere la scrittura
    _wasmAudioSetRunning(true);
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