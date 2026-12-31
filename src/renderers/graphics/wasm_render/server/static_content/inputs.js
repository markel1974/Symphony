let _c64PressedKeys = new Set();

function releaseAllC64Keys() {
    if (_c64PressedKeys.size === 0) {
        return;
    }
    for (const key of _c64PressedKeys) {
        if (typeof keyReleased === "function") {
            keyReleased(key);
        }
    }
    _c64PressedKeys.clear();
}

window.symphonyReleaseAllC64Keys = releaseAllC64Keys;

function shouldIgnoreForC64(event) {
    if (typeof window.symphonyIsConsoleFocused === "function" && window.symphonyIsConsoleFocused(event)) {
        return true;
    }
    const target = event.target;
    if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT" || target.tagName === "BUTTON")) {
        return true;
    }
    if ((event.ctrlKey || event.metaKey) && event.key === "`") {
        return true;
    }
    return false;
}

function setupInputs(wasmInstance) {
    document.addEventListener("keydown", (event) => {
        if ((event.ctrlKey || event.metaKey) && event.key === "`") {
            event.preventDefault();
            if (typeof window.symphonyToggleConsole === "function") {
                window.symphonyToggleConsole();
            }
            return;
        }
        if (shouldIgnoreForC64(event)) {
            return;
        }
        if (event.key.startsWith("Arrow") || event.key === " ") {
            event.preventDefault();
        }
        if (event.repeat) {
            return;
        }
        _c64PressedKeys.add(event.key);
        keyPressed(event.key);
    });

    document.addEventListener("keyup", (event) => {
        if (shouldIgnoreForC64(event)) {
            if (_c64PressedKeys.has(event.key)) {
                _c64PressedKeys.delete(event.key);
                keyReleased(event.key);
            }
            return;
        }
        if (event.key.startsWith("Arrow") || event.key === " ") {
            event.preventDefault();
        }
        _c64PressedKeys.delete(event.key);
        keyReleased(event.key);
    });

    window.addEventListener("blur", () => {
        releaseAllC64Keys();
    });
}
