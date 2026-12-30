const _graphicsVsSource = `
      attribute vec2 aVertexPosition;
      attribute vec2 aTextureCoord;
      varying highp vec2 vTextureCoord;
      void main(void) {
        gl_Position = vec4(aVertexPosition, 0.0, 1.0);
        vTextureCoord = aTextureCoord;
      }
    `;

const _graphicsFsSource = `
      precision mediump float;
      varying highp vec2 vTextureCoord;
      uniform sampler2D uSampler;
      void main(void) {
        gl_FragColor = texture2D(uSampler, vTextureCoord);
      }
    `;

// Exact PAL C64 frame duration: 63 cycles * 312 lines / 985,248 Hz ≈ 19.9501 ms (50.1245 Hz).
const PAL_FRAME_MS = (63 * 312) / 985.248;

function initShaderProgram(gl, vsSource, fsSource) {
    const vertexShader = loadShader(gl, gl.VERTEX_SHADER, vsSource);
    const fragmentShader = loadShader(gl, gl.FRAGMENT_SHADER, fsSource);
    if (!vertexShader || !fragmentShader) return null;

    const shaderProgram = gl.createProgram();
    gl.attachShader(shaderProgram, vertexShader);
    gl.attachShader(shaderProgram, fragmentShader);
    gl.linkProgram(shaderProgram);

    if (!gl.getProgramParameter(shaderProgram, gl.LINK_STATUS)) {
        console.error("can't initialize shader: " + gl.getProgramInfoLog(shaderProgram));
        return null;
    }
    return shaderProgram;
}

function loadShader(gl, type, source) {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);

    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
        console.error(
            "error while compiling shader (" +
            (type === gl.VERTEX_SHADER ? "Vertex" : "Fragment") +
            "): " + gl.getShaderInfoLog(shader)
        );
        gl.deleteShader(shader);
        return null;
    }
    return shader;
}

function createAndSetupTexture(gl, width, height) {
    const texture = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, texture);

    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false);

    // Allocate GPU texture storage once; per-frame updates use texSubImage2D.
    gl.texImage2D(
        gl.TEXTURE_2D, 0, gl.RGBA,
        width, height, 0,
        gl.RGBA, gl.UNSIGNED_BYTE, null
    );
    return texture;
}

function initBuffers(gl) {
    const positions = new Float32Array([
        -1.0, -1.0,  1.0, -1.0, -1.0,  1.0, // Triangle 1
        -1.0,  1.0,  1.0, -1.0,  1.0,  1.0, // Triangle 2
    ]);
    const positionBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, positionBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, positions, gl.STATIC_DRAW);

    // Flip V (top row 0 -> v=0.0 at y=+1.0, bottom row -> v=1.0 at y=-1.0) in the GPU vertex UVs
    // instead of forcing a 417 KB CPU row-reversal via UNPACK_FLIP_Y_WEBGL on every frame.
    const textureCoordinates = new Float32Array([
        0.0, 1.0, // Bottom-left
        1.0, 1.0, // Bottom-right
        0.0, 0.0, // Top-left
        0.0, 0.0, // Top-left
        1.0, 1.0, // Bottom-right
        1.0, 0.0, // Top-right
    ]);
    const textureCoordBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, textureCoordBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, textureCoordinates, gl.STATIC_DRAW);
    return {
        position: positionBuffer,
        textureCoord: textureCoordBuffer,
        vertexCount: 6,
    };
}

function setupScene(gl, programInfo, buffers, graphicsTexture) {
    gl.useProgram(programInfo.program);

    gl.bindBuffer(gl.ARRAY_BUFFER, buffers.position);
    gl.vertexAttribPointer(programInfo.attribLocations.vertexPosition, 2, gl.FLOAT, false, 0, 0);
    gl.enableVertexAttribArray(programInfo.attribLocations.vertexPosition);

    gl.bindBuffer(gl.ARRAY_BUFFER, buffers.textureCoord);
    gl.vertexAttribPointer(programInfo.attribLocations.textureCoord, 2, gl.FLOAT, false, 0, 0);
    gl.enableVertexAttribArray(programInfo.attribLocations.textureCoord);

    gl.disable(gl.DEPTH_TEST);
    gl.disable(gl.BLEND);

    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, graphicsTexture);
    gl.uniform1i(programInfo.uniformLocations.uSampler, 0);
}

function setupGraphics(wasmInstance) {
    const canvas = document.getElementById("canvas");
    const graphicsGL = canvas.getContext("webgl", {
        alpha: false,
        depth: false,
        stencil: false,
        antialias: false,
        premultipliedAlpha: false,
        preserveDrawingBuffer: false,
    });

    if (!graphicsGL) {
        alert("WebGL not supported or disabled");
        return;
    }

    const shaderProgram = initShaderProgram(graphicsGL, _graphicsVsSource, _graphicsFsSource);
    if (!shaderProgram) return;

    const graphicsShaderProgramInfo = {
        program: shaderProgram,
        attribLocations: {
            vertexPosition: graphicsGL.getAttribLocation(shaderProgram, "aVertexPosition"),
            textureCoord: graphicsGL.getAttribLocation(shaderProgram, "aTextureCoord"),
        },
        uniformLocations: {
            uSampler: graphicsGL.getUniformLocation(shaderProgram, "uSampler"),
        },
    };

    const graphicsImageWidth = getDisplayWidth();
    const graphicsImageHeight = getDisplayHeight();
    const graphicsBuffers = initBuffers(graphicsGL);
    const graphicsTexture = createAndSetupTexture(graphicsGL, graphicsImageWidth, graphicsImageHeight);
    const initialSurfacePtr = getSurfacePointer();
    const initialSurfaceLen = getSurfaceLen();
    let surfaceViewFromWasm = new Uint8Array(wasmInstance.exports.mem.buffer, initialSurfacePtr, initialSurfaceLen);

    setupScene(graphicsGL, graphicsShaderProgramInfo, graphicsBuffers, graphicsTexture);

    let lastTimestamp = performance.now();
    let accumulator = PAL_FRAME_MS; // Render the initial frame immediately.

    function onAnimationFrame(now) {
        const dt = now - lastTimestamp;
        lastTimestamp = now;
        // Cap accumulated delta after tab backgrounding to prevent spiral-of-death catch-up.
        accumulator += dt > 50.0 ? 50.0 : (dt > 0.0 ? dt : 0.0);

        if (accumulator >= PAL_FRAME_MS) {
            let steps = 0;
            while (accumulator >= PAL_FRAME_MS && steps < 2) {
                accumulator -= PAL_FRAME_MS;
                steps++;
            }
            if (accumulator >= PAL_FRAME_MS) {
                accumulator = 0.0;
            }

            if (emulate(steps)) {
                const currentWasmMemoryBuffer = wasmInstance.exports.mem.buffer;
                if (surfaceViewFromWasm.buffer !== currentWasmMemoryBuffer || surfaceViewFromWasm.byteLength === 0) {
                    surfaceViewFromWasm = new Uint8Array(currentWasmMemoryBuffer, initialSurfacePtr, initialSurfaceLen);
                }
                graphicsGL.texSubImage2D(
                    graphicsGL.TEXTURE_2D, 0, 0, 0,
                    graphicsImageWidth, graphicsImageHeight,
                    graphicsGL.RGBA, graphicsGL.UNSIGNED_BYTE,
                    surfaceViewFromWasm
                );
                graphicsGL.drawArrays(graphicsGL.TRIANGLES, 0, 6);
            }
        }

        requestAnimationFrame(onAnimationFrame);
    }

    requestAnimationFrame(onAnimationFrame);
}
