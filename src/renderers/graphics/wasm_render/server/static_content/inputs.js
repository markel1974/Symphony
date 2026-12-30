function setupInputs(wasmInstance) {
    document.addEventListener("keydown", (event) => {
        if (event.key.startsWith("Arrow") || event.key === " ") {
            event.preventDefault();
        }
        if (event.repeat) {
            return;
        }
        keyPressed(event.key);
    });
    document.addEventListener("keyup", (event) => {
        if (event.key.startsWith("Arrow") || event.key === " ") {
            event.preventDefault();
        }
        keyReleased(event.key);
    });
}
