// Web Worker per l'emulazione C64
// Esegue l'emulazione in un thread separato per non bloccare il main thread

let wasmInstance = null;
let go = null;
let isRunning = false;
let emulateFunction = null;
let getSurfacePointerFunction = null;
let getSurfaceLenFunction = null;
let getDisplayWidthFunction = null;
let getDisplayHeightFunction = null;
let keyPressedFunction = null;
let keyReleasedFunction = null;

// Message handler per comunicare con il main thread
self.onmessage = async function(e) {
    const { type, data } = e.data;
    
    switch (type) {
        case 'init':
            await initWorker(data);
            break;
            
        case 'start':
            startEmulation();
            break;
            
        case 'stop':
            stopEmulation();
            break;
            
        case 'keyPressed':
            if (keyPressedFunction) {
                keyPressedFunction(data);
            }
            break;
            
        case 'keyReleased':
            if (keyReleasedFunction) {
                keyReleasedFunction(data);
            }
            break;

        case 'getFrame':
            // Il main thread vuole il frame corrente
            if (!emulateFunction || !getSurfacePointerFunction) {
                self.postMessage({ type: 'frameData', data: null });
                return;
            }
            
            try {
                const surfacePtr = getSurfacePointerFunction();
                const surfaceLen = getSurfaceLenFunction();
                const width = getDisplayWidthFunction();
                const height = getDisplayHeightFunction();
                
                const memory = wasmInstance.exports.mem.buffer;
                const surfaceData = new Uint8Array(memory, surfacePtr, surfaceLen);
                
                self.postMessage({
                    type: 'frameData',
                    data: {
                        surfaceData: surfaceData.slice(),
                        width: width,
                        height: height
                    }
                }, [surfaceData.buffer]);
            } catch (error) {
                self.postMessage({ type: 'error', data: error.message });
            }
            break;
    }
};

async function initWorker(config) {
    try {
        // Carica wasm_exec.js
        importScripts(config.wasmExecUrl);
        
        // Crea istanza Go
        go = new Go();
        
        // Carica e istanzia il modulo WASM
        const result = await WebAssembly.instantiateStreaming(
            fetch(config.wasmUrl),
            go.importObject
        );
        
        wasmInstance = result.instance;
        
        // Esegui il modulo Go
        go.run(wasmInstance);
        
        // Aspetta che le funzioni siano registrate
        await waitForFunctions();
        
        // Salva riferimenti alle funzioni
        emulateFunction = self.emulate;
        getSurfacePointerFunction = self.getSurfacePointer;
        getSurfaceLenFunction = self.getSurfaceLen;
        getDisplayWidthFunction = self.getDisplayWidth;
        getDisplayHeightFunction = self.getDisplayHeight;
        keyPressedFunction = self.keyPressed;
        keyReleasedFunction = self.keyReleased;
        
        // Configura l'audio: il worker legge i samples dalla memoria WASM
        // e li invia al main thread tramite postMessage
        setupAudioBridge();
        
        self.postMessage({ type: 'initComplete', data: {
            surfacePointer: getSurfacePointerFunction(),
            surfaceLen: getSurfaceLenFunction(),
            width: getDisplayWidthFunction(),
            height: getDisplayHeightFunction()
        }});
        
        // Avvia automaticamente l'emulazione
        startEmulation();
        
    } catch (error) {
        self.postMessage({ type: 'error', data: error.message });
    }
}

function waitForFunctions(maxAttempts = 50) {
    return new Promise((resolve, reject) => {
        let attempts = 0;
        
        function check() {
            if (typeof self.emulate === 'function' && 
                typeof self.getSurfacePointer === 'function' &&
                typeof self.wasmAudioInit === 'function') {
                resolve();
                return;
            }
            
            attempts++;
            if (attempts >= maxAttempts) {
                reject(new Error('Timeout: WASM functions not registered'));
                return;
            }
            
            setTimeout(check, 10);
        }
        
        check();
    });
}

// Configura il bridge audio per il worker
// Il Go code registra wasmAudioInit(ctx, sampleRate, onSamplesReady)
// Nel worker non abbiamo AudioContext, quindi passiamo null e
// forniamo una callback che legge dalla memoria WASM e invia al main thread
function setupAudioBridge() {
    const sampleRate = 44100;
    
    // Callback invocata dal Go code: riceve (ptr, samples)
    // ptr è l'indirizzo nella memoria lineare WASM del primo sample float32
    const onSamplesReady = function(ptr, samples) {
        if (!wasmInstance || samples <= 0) return;
        
        try {
            const memory = wasmInstance.exports.mem.buffer;
            // Leggi i samples float32 dalla memoria WASM
            const samplesArray = new Float32Array(memory, ptr, samples);
            
            // Invia al main thread (copia i dati per il transfer)
            const copy = new Float32Array(samplesArray);
            self.postMessage({
                type: 'audio',
                data: { samples: copy }
            }, [copy.buffer]);
        } catch (error) {
            // Ignora errori di audio (non critici)
            console.error('Audio bridge error:', error);
        }
    };
    
    // Inizializza l'audio nel Go code
    // Passiamo null per audioCtx (non disponibile nel worker)
    // Il Go code memorizza la callback e la usa in Write()
    if (typeof self.wasmAudioInit === 'function') {
        self.wasmAudioInit(null, sampleRate, onSamplesReady);
        // Segna l'audio come "running" per permettere la scrittura
        if (typeof self.wasmAudioSetRunning === 'function') {
            self.wasmAudioSetRunning(true);
        }
    }
}

function startEmulation() {
    if (isRunning || !emulateFunction) return;
    
    isRunning = true;
    emulateLoop();
}

function stopEmulation() {
    isRunning = false;
}

function emulateLoop() {
    if (!isRunning || !emulateFunction) return;
    
    try {
        // Esegui 1 frame di emulazione
        // Il surface viene scritto nel buffer WASM, ma non viene inviato al main thread
        // Il main thread lo leggerà quando vuole (a 30 FPS)
        emulateFunction();
    } catch (error) {
        self.postMessage({ type: 'error', data: error.message });
    }
    
    // Pianifica il prossimo frame (massima velocità possibile)
    setTimeout(emulateLoop, 0);
}