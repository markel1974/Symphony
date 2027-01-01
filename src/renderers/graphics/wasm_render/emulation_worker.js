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
            if (emulateFunction) {
                // Forward key press all'worker
                self.postMessage({ type: 'keyPressed', data: data });
            }
            break;
            
        case 'keyReleased':
            if (emulateFunction) {
                // Forward key release all'worker
                self.postMessage({ type: 'keyReleased', data: data });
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
        
        self.postMessage({ type: 'initComplete', data: {
            surfacePointer: getSurfacePointerFunction(),
            surfaceLen: getSurfaceLenFunction(),
            width: getDisplayWidthFunction(),
            height: getDisplayHeightFunction()
        }});
        
    } catch (error) {
        self.postMessage({ type: 'error', data: error.message });
    }
}

function waitForFunctions(maxAttempts = 50) {
    return new Promise((resolve, reject) => {
        let attempts = 0;
        
        function check() {
            if (typeof self.emulate === 'function' && 
                typeof self.getSurfacePointer === 'function') {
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
        const result = emulateFunction();
        
        // Invia i dati del surface al main thread
        if (result) {
            const surfacePtr = getSurfacePointerFunction();
            const surfaceLen = getSurfaceLenFunction();
            const width = getDisplayWidthFunction();
            const height = getDisplayHeightFunction();
            
            // Crea una vista sulla memoria WASM
            const memory = wasmInstance.exports.mem.buffer;
            const surfaceData = new Uint8Array(memory, surfacePtr, surfaceLen);
            
            // Invia una copia dei dati al main thread
            self.postMessage({
                type: 'frame',
                data: {
                    surfaceData: surfaceData.slice(), // Copia per evitare problemi di shared memory
                    width: width,
                    height: height
                }
            }, [surfaceData.buffer]); // Transfer ownership della memoria
        }
    } catch (error) {
        self.postMessage({ type: 'error', data: error.message });
    }
    
    // Pianifica il prossimo frame
    setTimeout(emulateLoop, 16); // ~60 FPS
}