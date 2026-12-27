let _audioCtx;
let _audioHasUserInteracted = false;
let _audioSampleRate = 0;
let _audioNextStartTime = 0;

// Pre-allocated AudioBuffer (1 second @ sampleRate) to avoid repeated createBuffer calls
let _audioBuffer = null;
let _audioBufferLength = 0; // Actual samples written in the buffer

function setupAudio(wasmInstance, sampleRate) {
    try {
        _audioCtx = new (window.AudioContext || window.webkitAudioContext)({ sampleRate: sampleRate })
        //audioCtx = new (window.AudioContext || window.webkitAudioContext)();
        _audioSampleRate = _audioCtx.sampleRate;

        // Pre-allocate AudioBuffer: 1 second of audio
        _audioBuffer = _audioCtx.createBuffer(1, _audioSampleRate, _audioSampleRate);
        _audioBufferLength = 0;

        wasmAudioInit(_audioCtx, _audioSampleRate, samplesReadyCallback);

        document.body.addEventListener('click', async () => {
            if (!_audioHasUserInteracted && _audioCtx && _audioCtx.state === 'suspended') {
                try {
                    await _audioCtx.resume();
                    console.log("JS: AudioContext resumed by user gesture. State:", _audioCtx.state);
                    wasmAudioFlush();
                    _audioHasUserInteracted = true;
                    //const resumedTime = audioCtx.currentTime;
                    _audioNextStartTime = 0 //resumedTime + 0.020;
                } catch (e) { console.error("JS: Error resuming AudioContext on gesture", e); }
            }
        }, { once: true });
        //document.body.addEventListener('click', onUserAudioInteraction, { once: true });
    } catch (e) {
        console.error("Web Audio API is not supported in this browser", e);
        alert("Web Audio API is not supported in this browser");
    }
}

function samplesReadyCallback(jsFloat32Array)  {
    if (!_audioCtx) {
        console.error("JS samplesReadyCallback: AudioContext isn't initialized.");
        return;
    }
    if (_audioCtx.state !== 'running') {
        return;
    }
    if (!jsFloat32Array || jsFloat32Array.length === 0) {
        return;
    }

    // Copy samples into pre-allocated buffer
    const samplesToWrite = Math.min(jsFloat32Array.length, _audioBuffer.duration * _audioSampleRate);
    _audioBuffer.getChannelData(0).set(jsFloat32Array.subarray(0, samplesToWrite));
    _audioBufferLength = samplesToWrite;

    const source = _audioCtx.createBufferSource();
    source.buffer = _audioBuffer;
    source.connect(_audioCtx.destination);

    const currentTime = _audioCtx.currentTime;
    let startTime = _audioNextStartTime;
    if (startTime === 0) {
        startTime = currentTime;
    } else if (startTime < currentTime - 0.1) {
        // Major lag: reset timing and start from now
        _audioNextStartTime = 0;
        return;
    }
    source.start(startTime);
    _audioNextStartTime = startTime + (samplesToWrite / _audioSampleRate);
}