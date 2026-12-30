let _audioCtx = null;
let _audioWasmInstance = null;
let _audioSampleRate = 0;
let _audioNextStartTime = 0;

const AUDIO_INITIAL_CUSHION_SEC = 0.030;
const AUDIO_MAX_DRIFT_AHEAD_SEC = 0.120;

function setupAudio(wasmInstance, sampleRate) {
    try {
        _audioWasmInstance = wasmInstance;
        _audioCtx = new (window.AudioContext || window.webkitAudioContext)({ sampleRate: sampleRate });
        _audioSampleRate = _audioCtx.sampleRate;

        wasmAudioInit(_audioCtx, _audioSampleRate, samplesReadyCallback);

        const syncRunningState = () => {
            const running = Boolean(_audioCtx && _audioCtx.state === "running");
            if (typeof wasmAudioSetRunning === "function") {
                wasmAudioSetRunning(running);
            }
            if (!running) {
                _audioNextStartTime = 0;
            }
        };
        _audioCtx.addEventListener("statechange", syncRunningState);
        syncRunningState();

        const unlockAudio = async () => {
            if (_audioCtx && _audioCtx.state === "suspended") {
                try {
                    await _audioCtx.resume();
                    _audioNextStartTime = 0;
                    syncRunningState();
                } catch (e) {
                    console.error("JS: Error resuming AudioContext on gesture", e);
                }
            }
            if (_audioCtx && _audioCtx.state === "running") {
                document.removeEventListener("click", unlockAudio);
                document.removeEventListener("keydown", unlockAudio);
            }
        };

        document.addEventListener("click", unlockAudio);
        document.addEventListener("keydown", unlockAudio);
    } catch (e) {
        console.error("Web Audio API is not supported in this browser", e);
    }
}

function samplesReadyCallback(samplePtr, sampleCount) {
    if (!_audioCtx || _audioCtx.state !== "running" || !_audioWasmInstance || sampleCount <= 0) {
        return;
    }

    const wasmBytes = _audioWasmInstance.exports.mem.buffer;
    const samplesView = new Float32Array(wasmBytes, samplePtr, sampleCount);

    // Create an exact-length AudioBuffer for this ~20 ms PAL frame so finished source nodes
    // terminate after 20 ms instead of overlapping 50 1-second buffers in the WebAudio mixer.
    const frameBuffer = _audioCtx.createBuffer(1, sampleCount, _audioSampleRate);
    if (typeof frameBuffer.copyToChannel === "function") {
        frameBuffer.copyToChannel(samplesView, 0);
    } else {
        frameBuffer.getChannelData(0).set(samplesView);
    }

    const currentTime = _audioCtx.currentTime;
    let startTime = _audioNextStartTime;
    if (startTime < currentTime || startTime > currentTime + AUDIO_MAX_DRIFT_AHEAD_SEC) {
        startTime = currentTime + AUDIO_INITIAL_CUSHION_SEC;
    }

    const source = _audioCtx.createBufferSource();
    source.buffer = frameBuffer;
    source.connect(_audioCtx.destination);
    source.start(startTime);

    _audioNextStartTime = startTime + frameBuffer.duration;
}
