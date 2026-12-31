// Pure-JS Canvas 2D VT100 Terminal Emulator & Symphony Web Console Controller.
// Zero external dependencies; tailored to Symphony's VT100 driver, TUI Window Manager,
// rounded box-drawing borders, plotter charts, xvi editor, and terminal games.

(function () {
    "use strict";

    const DEFAULT_BG = "#0c1017";
    const DEFAULT_FG = "#e6edf3";

    // High-contrast 16-color ANSI palette (0..7 normal, 8..15 bright) + xterm 256-color table.
    const PALETTE_256 = (function buildPalette() {
        const base16 = [
            "#111622", // 0 Black
            "#e05252", // 1 Red
            "#4cc38a", // 2 Green
            "#e5b567", // 3 Yellow
            "#4c9aff", // 4 Blue
            "#c678dd", // 5 Magenta
            "#56b6c2", // 6 Cyan
            "#d7dae0", // 7 White
            "#5c677d", // 8 Bright Black (Gray)
            "#ff7b72", // 9 Bright Red
            "#7ee787", // 10 Bright Green
            "#ffd866", // 11 Bright Yellow
            "#79c0ff", // 12 Bright Blue
            "#d2a8ff", // 13 Bright Magenta
            "#76e4f7", // 14 Bright Cyan
            "#ffffff", // 15 Bright White
        ];
        const pal = base16.slice();
        const steps = [0x00, 0x5f, 0x87, 0xaf, 0xd7, 0xff];
        for (let r = 0; r < 6; r++) {
            for (let g = 0; g < 6; g++) {
                for (let b = 0; b < 6; b++) {
                    const rr = steps[r].toString(16).padStart(2, "0");
                    const gg = steps[g].toString(16).padStart(2, "0");
                    const bb = steps[b].toString(16).padStart(2, "0");
                    pal.push("#" + rr + gg + bb);
                }
            }
        }
        for (let i = 0; i < 24; i++) {
            const v = (8 + i * 10).toString(16).padStart(2, "0");
            pal.push("#" + v + v + v);
        }
        return pal;
    })();

    const STATE_NORMAL = 0;
    const STATE_ESC = 1;
    const STATE_CSI = 2;
    const STATE_OSC = 3;
    const STATE_OSC_ESC = 4;

    function createCell(ch, fg, bg, bold) {
        return {
            ch: ch || " ",
            fg: fg || null,
            bg: bg || null,
            bold: Boolean(bold),
        };
    }

    class VT100Terminal {
        constructor(options) {
            this.viewport = options.viewport;
            this.canvas = options.canvas;
            this.inputEl = options.inputEl;
            this.onSend = options.onSend || function () {};
            this.onResize = options.onResize || function () {};
            this.onFocusChange = options.onFocusChange || function () {};
            this.onWMModeToggle = options.onWMModeToggle || function () {};

            this.ctx = this.canvas.getContext("2d", { alpha: false });
            this.fontFamily = 'ui-monospace, "SF Mono", Menlo, Monaco, Consolas, "Liberation Mono", monospace';
            this.fontSize = 13.5;
            this.cellW = 8;
            this.cellH = 17;
            this.baselineOffset = 13;

            this.cols = 80;
            this.rows = 24;
            this.grid = [];

            this.cursorRow = 0;
            this.cursorCol = 0;
            this.cursorVisible = true;
            this.savedCursor = { row: 0, col: 0, fg: null, bg: null, bold: false, inverse: false };

            this.attrFg = null;
            this.attrBg = null;
            this.attrBold = false;
            this.attrInverse = false;

            this.parseState = STATE_NORMAL;
            this.csiPrivate = "";
            this.csiParams = "";

            this.decoder = new TextDecoder("utf-8");
            this.focused = false;
            this.dirty = true;
            this.rafScheduled = false;
            this.composing = false;

            this.selection = null;
            this.selecting = false;

            this._measureMetrics();
            this._initGrid(this.cols, this.rows);
            this._bindEvents();
            this.fit();
        }

        _measureMetrics() {
            const ctx = this.ctx;
            ctx.font = `${this.fontSize}px ${this.fontFamily}`;
            const m = ctx.measureText("MMMMMMMMMM");
            this.cellW = Math.max(6, m.width / 10);
            this.cellH = Math.ceil(this.fontSize * 1.32);
            this.baselineOffset = Math.round(this.fontSize * 1.02);
        }

        _initGrid(cols, rows) {
            const nextGrid = new Array(rows);
            for (let r = 0; r < rows; r++) {
                const rowArr = new Array(cols);
                const oldRow = this.grid[r];
                for (let c = 0; c < cols; c++) {
                    if (oldRow && oldRow[c]) {
                        rowArr[c] = oldRow[c];
                    } else {
                        rowArr[c] = createCell(" ", null, null, false);
                    }
                }
                nextGrid[r] = rowArr;
            }
            this.cols = cols;
            this.rows = rows;
            this.grid = nextGrid;
            this.cursorRow = Math.min(Math.max(0, this.cursorRow), rows - 1);
            this.cursorCol = Math.min(Math.max(0, this.cursorCol), cols - 1);
            this._requestPaint();
        }

        reset() {
            this.parseState = STATE_NORMAL;
            this.csiPrivate = "";
            this.csiParams = "";
            this.attrFg = null;
            this.attrBg = null;
            this.attrBold = false;
            this.attrInverse = false;
            this.cursorRow = 0;
            this.cursorCol = 0;
            this.cursorVisible = true;
            this.selection = null;
            this.decoder = new TextDecoder("utf-8");
            for (let r = 0; r < this.rows; r++) {
                for (let c = 0; c < this.cols; c++) {
                    this._clearCell(this.grid[r][c]);
                }
            }
            this._requestPaint();
        }

        _clearCell(cell) {
            cell.ch = " ";
            cell.fg = null;
            cell.bg = null;
            cell.bold = false;
        }

        fit() {
            const rect = this.viewport.getBoundingClientRect();
            const padX = 16;
            const padY = 12;
            const availW = Math.max(120, rect.width - padX);
            const availH = Math.max(80, rect.height - padY);
            if (rect.width <= 0 || rect.height <= 0) {
                return false;
            }

            this._measureMetrics();
            const nextCols = Math.max(40, Math.floor(availW / this.cellW));
            const nextRows = Math.max(10, Math.floor(availH / this.cellH));

            const dpr = window.devicePixelRatio || 1;
            const cssW = Math.floor(availW);
            const cssH = Math.floor(availH);
            const pxW = Math.max(1, Math.floor(cssW * dpr));
            const pxH = Math.max(1, Math.floor(cssH * dpr));

            let sizeChanged = false;
            if (this.canvas.width !== pxW || this.canvas.height !== pxH) {
                this.canvas.width = pxW;
                this.canvas.height = pxH;
                this.canvas.style.width = cssW + "px";
                this.canvas.style.height = cssH + "px";
                this.dirty = true;
            }

            if (nextCols !== this.cols || nextRows !== this.rows) {
                this._initGrid(nextCols, nextRows);
                sizeChanged = true;
                this.onResize(this.cols, this.rows);
            }
            this._requestPaint();
            return sizeChanged;
        }

        focus() {
            this.inputEl.focus({ preventScroll: true });
        }

        isFocused() {
            return this.focused || document.activeElement === this.inputEl;
        }

        writeBytes(uint8Array) {
            const text = this.decoder.decode(uint8Array, { stream: true });
            if (text.length > 0) {
                this.writeText(text);
            }
        }

        writeText(str) {
            for (let i = 0; i < str.length; i++) {
                let ch = str[i];
                const code = str.codePointAt(i);
                if (code > 0xffff) {
                    ch = String.fromCodePoint(code);
                    i++;
                }
                this._feedChar(ch, code);
            }
            this._requestPaint();
        }

        _feedChar(ch, code) {
            switch (this.parseState) {
                case STATE_NORMAL:
                    if (code === 0x1b) {
                        this.parseState = STATE_ESC;
                    } else if (code === 0x0d) {
                        this.cursorCol = 0;
                    } else if (code === 0x0a) {
                        this._lineFeed();
                    } else if (code === 0x08) {
                        if (this.cursorCol > 0) {
                            this.cursorCol--;
                        }
                    } else if (code === 0x09) {
                        const nextStop = (Math.floor(this.cursorCol / 8) + 1) * 8;
                        this.cursorCol = Math.min(this.cols - 1, nextStop);
                    } else if (code >= 0x20) {
                        this._putChar(ch);
                    }
                    break;

                case STATE_ESC:
                    if (ch === "[") {
                        this.parseState = STATE_CSI;
                        this.csiPrivate = "";
                        this.csiParams = "";
                    } else if (ch === "]") {
                        this.parseState = STATE_OSC;
                    } else if (ch === "7") {
                        this.savedCursor = {
                            row: this.cursorRow,
                            col: this.cursorCol,
                            fg: this.attrFg,
                            bg: this.attrBg,
                            bold: this.attrBold,
                            inverse: this.attrInverse,
                        };
                        this.parseState = STATE_NORMAL;
                    } else if (ch === "8") {
                        this.cursorRow = Math.min(this.rows - 1, Math.max(0, this.savedCursor.row));
                        this.cursorCol = Math.min(this.cols - 1, Math.max(0, this.savedCursor.col));
                        this.attrFg = this.savedCursor.fg;
                        this.attrBg = this.savedCursor.bg;
                        this.attrBold = this.savedCursor.bold;
                        this.attrInverse = this.savedCursor.inverse;
                        this.parseState = STATE_NORMAL;
                    } else if (ch === "c") {
                        this.reset();
                    } else {
                        this.parseState = STATE_NORMAL;
                    }
                    break;

                case STATE_CSI:
                    if ((ch === "?" || ch === ">") && this.csiParams.length === 0 && this.csiPrivate.length === 0) {
                        this.csiPrivate = ch;
                    } else if (code >= 0x30 && code <= 0x3f) {
                        this.csiParams += ch;
                    } else if (code >= 0x20 && code <= 0x2f) {
                        // Intermediate bytes
                    } else if (code >= 0x40 && code <= 0x7e) {
                        this._dispatchCSI(ch);
                        this.parseState = STATE_NORMAL;
                    } else {
                        this.parseState = STATE_NORMAL;
                    }
                    break;

                case STATE_OSC:
                    if (code === 0x07) {
                        this.parseState = STATE_NORMAL;
                    } else if (code === 0x1b) {
                        this.parseState = STATE_OSC_ESC;
                    }
                    break;

                case STATE_OSC_ESC:
                    this.parseState = STATE_NORMAL;
                    break;
            }
        }

        _putChar(ch) {
            if (this.cursorCol >= this.cols) {
                this.cursorCol = 0;
                this._lineFeed();
            }
            const cell = this.grid[this.cursorRow][this.cursorCol];
            let fg = this.attrFg;
            let bg = this.attrBg;
            if (this.attrInverse) {
                const effFg = fg || DEFAULT_FG;
                const effBg = bg || DEFAULT_BG;
                fg = effBg;
                bg = effFg;
            }
            cell.ch = ch;
            cell.fg = fg;
            cell.bg = bg;
            cell.bold = this.attrBold;
            this.cursorCol++;
        }

        _lineFeed() {
            if (this.cursorRow + 1 < this.rows) {
                this.cursorRow++;
                return;
            }
            // Scroll grid up 1 row
            const recycled = this.grid.shift();
            for (let c = 0; c < this.cols; c++) {
                this._clearCell(recycled[c]);
            }
            this.grid.push(recycled);
        }

        _parseCSIParams() {
            if (!this.csiParams) {
                return [];
            }
            return this.csiParams.split(/[;:]/).map((s) => (s === "" ? 0 : parseInt(s, 10) || 0));
        }

        _dispatchCSI(finalCh) {
            const p = this._parseCSIParams();
            if (this.csiPrivate === "?") {
                if (p[0] === 25) {
                    if (finalCh === "l") this.cursorVisible = false;
                    if (finalCh === "h") this.cursorVisible = true;
                }
                return;
            }

            switch (finalCh) {
                case "H":
                case "f": {
                    const r = (p[0] || 1) - 1;
                    const c = (p[1] || 1) - 1;
                    this.cursorRow = Math.min(this.rows - 1, Math.max(0, r));
                    this.cursorCol = Math.min(this.cols - 1, Math.max(0, c));
                    break;
                }
                case "A":
                    this.cursorRow = Math.max(0, this.cursorRow - (p[0] || 1));
                    break;
                case "B":
                    this.cursorRow = Math.min(this.rows - 1, this.cursorRow + (p[0] || 1));
                    break;
                case "C":
                    this.cursorCol = Math.min(this.cols - 1, this.cursorCol + (p[0] || 1));
                    break;
                case "D":
                    this.cursorCol = Math.max(0, this.cursorCol - (p[0] || 1));
                    break;
                case "G":
                    this.cursorCol = Math.min(this.cols - 1, Math.max(0, (p[0] || 1) - 1));
                    break;
                case "d":
                    this.cursorRow = Math.min(this.rows - 1, Math.max(0, (p[0] || 1) - 1));
                    break;
                case "J": {
                    const mode = p[0] || 0;
                    if (mode === 2 || mode === 3) {
                        for (let r = 0; r < this.rows; r++) {
                            for (let c = 0; c < this.cols; c++) {
                                this._clearCell(this.grid[r][c]);
                            }
                        }
                        this.cursorRow = 0;
                        this.cursorCol = 0;
                    } else if (mode === 0) {
                        for (let c = this.cursorCol; c < this.cols; c++) {
                            this._clearCell(this.grid[this.cursorRow][c]);
                        }
                        for (let r = this.cursorRow + 1; r < this.rows; r++) {
                            for (let c = 0; c < this.cols; c++) {
                                this._clearCell(this.grid[r][c]);
                            }
                        }
                    } else if (mode === 1) {
                        for (let r = 0; r < this.cursorRow; r++) {
                            for (let c = 0; c < this.cols; c++) {
                                this._clearCell(this.grid[r][c]);
                            }
                        }
                        for (let c = 0; c <= Math.min(this.cursorCol, this.cols - 1); c++) {
                            this._clearCell(this.grid[this.cursorRow][c]);
                        }
                    }
                    break;
                }
                case "K": {
                    const mode = p[0] || 0;
                    const row = this.grid[this.cursorRow];
                    if (mode === 0) {
                        for (let c = Math.min(this.cursorCol, this.cols); c < this.cols; c++) {
                            this._clearCell(row[c]);
                        }
                    } else if (mode === 1) {
                        for (let c = 0; c <= Math.min(this.cursorCol, this.cols - 1); c++) {
                            this._clearCell(row[c]);
                        }
                    } else if (mode === 2) {
                        for (let c = 0; c < this.cols; c++) {
                            this._clearCell(row[c]);
                        }
                    }
                    break;
                }
                case "m":
                    this._applySGR(p);
                    break;
            }
        }

        _applySGR(params) {
            if (params.length === 0) {
                params = [0];
            }
            // Symphony colors.go idiom: \x1b[3X;1m -> bright fg (8+X), \x1b[4X;1m -> bright bg (8+X).
            if (params.length === 2 && params[1] === 1) {
                if (params[0] >= 30 && params[0] <= 37) {
                    this.attrFg = PALETTE_256[params[0] - 30 + 8];
                    this.attrBold = true;
                    return;
                }
                if (params[0] >= 40 && params[0] <= 47) {
                    this.attrBg = PALETTE_256[params[0] - 40 + 8];
                    return;
                }
            }

            for (let i = 0; i < params.length; i++) {
                const code = params[i];
                if (code === 0) {
                    this.attrFg = null;
                    this.attrBg = null;
                    this.attrBold = false;
                    this.attrInverse = false;
                } else if (code === 1) {
                    this.attrBold = true;
                } else if (code === 22) {
                    this.attrBold = false;
                } else if (code === 7) {
                    this.attrInverse = true;
                } else if (code === 27) {
                    this.attrInverse = false;
                } else if (code >= 30 && code <= 37) {
                    this.attrFg = PALETTE_256[code - 30 + (this.attrBold ? 8 : 0)];
                } else if (code === 39) {
                    this.attrFg = null;
                } else if (code >= 40 && code <= 47) {
                    this.attrBg = PALETTE_256[code - 40];
                } else if (code === 49) {
                    this.attrBg = null;
                } else if (code >= 90 && code <= 97) {
                    this.attrFg = PALETTE_256[code - 90 + 8];
                } else if (code >= 100 && code <= 107) {
                    this.attrBg = PALETTE_256[code - 100 + 8];
                } else if (code === 38 || code === 48) {
                    const isFg = code === 38;
                    const mode = params[i + 1];
                    if (mode === 5 && i + 2 < params.length) {
                        const idx = Math.max(0, Math.min(255, params[i + 2]));
                        if (isFg) this.attrFg = PALETTE_256[idx];
                        else this.attrBg = PALETTE_256[idx];
                        i += 2;
                    } else if (mode === 2 && i + 4 < params.length) {
                        const r = Math.max(0, Math.min(255, params[i + 2]));
                        const g = Math.max(0, Math.min(255, params[i + 3]));
                        const b = Math.max(0, Math.min(255, params[i + 4]));
                        const rgb = `rgb(${r},${g},${b})`;
                        if (isFg) this.attrFg = rgb;
                        else this.attrBg = rgb;
                        i += 4;
                    }
                }
            }
        }

        _requestPaint() {
            this.dirty = true;
            if (!this.rafScheduled) {
                this.rafScheduled = true;
                requestAnimationFrame(() => {
                    this.rafScheduled = false;
                    if (this.dirty) {
                        this.dirty = false;
                        this._paint();
                    }
                });
            }
        }

        _isCellSelected(r, c) {
            if (!this.selection) return false;
            let { r1, c1, r2, c2 } = this.selection;
            if (r1 > r2 || (r1 === r2 && c1 > c2)) {
                [r1, c1, r2, c2] = [r2, c2, r1, c1];
            }
            if (r < r1 || r > r2) return false;
            if (r1 === r2) return c >= c1 && c <= c2;
            if (r === r1) return c >= c1;
            if (r === r2) return c <= c2;
            return true;
        }

        getSelectedText() {
            if (!this.selection) return "";
            let { r1, c1, r2, c2 } = this.selection;
            if (r1 > r2 || (r1 === r2 && c1 > c2)) {
                [r1, c1, r2, c2] = [r2, c2, r1, c1];
            }
            if (r1 === r2 && c1 === c2) return "";
            const lines = [];
            for (let r = r1; r <= r2 && r < this.rows; r++) {
                const startC = r === r1 ? c1 : 0;
                const endC = r === r2 ? c2 : this.cols - 1;
                let line = "";
                for (let c = startC; c <= endC && c < this.cols; c++) {
                    line += this.grid[r][c].ch;
                }
                lines.push(line.replace(/\s+$/, ""));
            }
            return lines.join("\n");
        }

        _drawSpecialGlyph(ctx, ch, x, y, w, h, color) {
            const cx = x + w * 0.5;
            const cy = y + h * 0.5;
            ctx.strokeStyle = color;
            ctx.fillStyle = color;
            ctx.lineWidth = Math.max(1.25, Math.min(2.0, w * 0.16));
            ctx.lineCap = "butt";

            switch (ch) {
                case "─":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    ctx.lineTo(x + w, cy);
                    ctx.stroke();
                    return true;
                case "│":
                    ctx.beginPath();
                    ctx.moveTo(cx, y);
                    ctx.lineTo(cx, y + h);
                    ctx.stroke();
                    return true;
                case "╭":
                case "┌":
                    ctx.beginPath();
                    ctx.moveTo(cx, y + h);
                    if (ch === "╭") {
                        ctx.quadraticCurveTo(cx, cy, x + w, cy);
                    } else {
                        ctx.lineTo(cx, cy);
                        ctx.lineTo(x + w, cy);
                    }
                    ctx.stroke();
                    return true;
                case "╮":
                case "┐":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    if (ch === "╮") {
                        ctx.quadraticCurveTo(cx, cy, cx, y + h);
                    } else {
                        ctx.lineTo(cx, cy);
                        ctx.lineTo(cx, y + h);
                    }
                    ctx.stroke();
                    return true;
                case "╰":
                case "└":
                    ctx.beginPath();
                    ctx.moveTo(cx, y);
                    if (ch === "╰") {
                        ctx.quadraticCurveTo(cx, cy, x + w, cy);
                    } else {
                        ctx.lineTo(cx, cy);
                        ctx.lineTo(x + w, cy);
                    }
                    ctx.stroke();
                    return true;
                case "╯":
                case "┘":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    if (ch === "╯") {
                        ctx.quadraticCurveTo(cx, cy, cx, y);
                    } else {
                        ctx.lineTo(cx, cy);
                        ctx.lineTo(cx, y);
                    }
                    ctx.stroke();
                    return true;
                case "┼":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    ctx.lineTo(x + w, cy);
                    ctx.moveTo(cx, y);
                    ctx.lineTo(cx, y + h);
                    ctx.stroke();
                    return true;
                case "┤":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    ctx.lineTo(cx, cy);
                    ctx.moveTo(cx, y);
                    ctx.lineTo(cx, y + h);
                    ctx.stroke();
                    return true;
                case "├":
                    ctx.beginPath();
                    ctx.moveTo(cx, cy);
                    ctx.lineTo(x + w, cy);
                    ctx.moveTo(cx, y);
                    ctx.lineTo(cx, y + h);
                    ctx.stroke();
                    return true;
                case "┬":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    ctx.lineTo(x + w, cy);
                    ctx.moveTo(cx, cy);
                    ctx.lineTo(cx, y + h);
                    ctx.stroke();
                    return true;
                case "┴":
                    ctx.beginPath();
                    ctx.moveTo(x, cy);
                    ctx.lineTo(x + w, cy);
                    ctx.moveTo(cx, y);
                    ctx.lineTo(cx, cy);
                    ctx.stroke();
                    return true;
                case "█":
                    ctx.fillRect(x, y, Math.ceil(w), Math.ceil(h));
                    return true;
                case "▓":
                    ctx.save();
                    ctx.globalAlpha = 0.76;
                    ctx.fillRect(x, y, Math.ceil(w), Math.ceil(h));
                    ctx.restore();
                    return true;
                case "▒":
                    ctx.save();
                    ctx.globalAlpha = 0.48;
                    ctx.fillRect(x, y, Math.ceil(w), Math.ceil(h));
                    ctx.restore();
                    return true;
                case "░":
                    ctx.save();
                    ctx.globalAlpha = 0.24;
                    ctx.fillRect(x, y, Math.ceil(w), Math.ceil(h));
                    ctx.restore();
                    return true;
                default:
                    return false;
            }
        }

        _paint() {
            const ctx = this.ctx;
            const dpr = window.devicePixelRatio || 1;
            ctx.save();
            ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

            const cssW = this.canvas.width / dpr;
            const cssH = this.canvas.height / dpr;
            ctx.fillStyle = DEFAULT_BG;
            ctx.fillRect(0, 0, cssW, cssH);

            const cw = this.cellW;
            const ch = this.cellH;
            const normalFont = `${this.fontSize}px ${this.fontFamily}`;
            const boldFont = `600 ${this.fontSize}px ${this.fontFamily}`;

            // Pass 1: Cell backgrounds & text selection highlight
            for (let r = 0; r < this.rows; r++) {
                const y = r * ch;
                const row = this.grid[r];
                for (let c = 0; c < this.cols; c++) {
                    const cell = row[c];
                    const x = c * cw;
                    if (cell.bg) {
                        ctx.fillStyle = cell.bg;
                        ctx.fillRect(x, y, Math.ceil(cw + 0.5), Math.ceil(ch + 0.5));
                    }
                    if (this._isCellSelected(r, c)) {
                        ctx.fillStyle = "rgba(56, 189, 248, 0.32)";
                        ctx.fillRect(x, y, Math.ceil(cw + 0.5), Math.ceil(ch + 0.5));
                    }
                }
            }

            // Pass 2: Glyphs
            ctx.textBaseline = "alphabetic";
            let currentBold = false;
            ctx.font = normalFont;

            for (let r = 0; r < this.rows; r++) {
                const y = r * ch;
                const row = this.grid[r];
                for (let c = 0; c < this.cols; c++) {
                    const cell = row[c];
                    if (cell.ch === " ") continue;
                    const x = c * cw;
                    const fg = cell.fg || DEFAULT_FG;
                    if (this._drawSpecialGlyph(ctx, cell.ch, x, y, cw, ch, fg)) {
                        continue;
                    }
                    if (cell.bold !== currentBold) {
                        currentBold = cell.bold;
                        ctx.font = currentBold ? boldFont : normalFont;
                    }
                    ctx.fillStyle = fg;
                    ctx.fillText(cell.ch, x, y + this.baselineOffset);
                }
            }

            // Pass 3: Cursor
            if (this.cursorVisible && this.cursorRow < this.rows && this.cursorCol < this.cols) {
                const cx = this.cursorCol * cw;
                const cy = this.cursorRow * ch;
                if (this.focused) {
                    ctx.fillStyle = "rgba(52, 211, 153, 0.78)";
                    ctx.fillRect(cx, cy, Math.ceil(cw), Math.ceil(ch));
                    const under = this.grid[this.cursorRow][this.cursorCol];
                    if (under && under.ch !== " ") {
                        ctx.font = under.bold ? boldFont : normalFont;
                        ctx.fillStyle = "#081018";
                        if (!this._drawSpecialGlyph(ctx, under.ch, cx, cy, cw, ch, "#081018")) {
                            ctx.fillText(under.ch, cx, cy + this.baselineOffset);
                        }
                    }
                } else {
                    ctx.strokeStyle = "rgba(139, 155, 180, 0.75)";
                    ctx.lineWidth = 1.2;
                    ctx.strokeRect(cx + 0.6, cy + 0.6, Math.max(1, cw - 1.2), Math.max(1, ch - 1.2));
                }
            }

            ctx.restore();
        }

        _coordsToCell(clientX, clientY) {
            const rect = this.canvas.getBoundingClientRect();
            const c = Math.max(0, Math.min(this.cols - 1, Math.floor((clientX - rect.left) / this.cellW)));
            const r = Math.max(0, Math.min(this.rows - 1, Math.floor((clientY - rect.top) / this.cellH)));
            return { r, c };
        }

        _bindEvents() {
            this.viewport.addEventListener("mousedown", (e) => {
                if (e.button !== 0) return;
                this.focus();
                const pos = this._coordsToCell(e.clientX, e.clientY);
                this.selecting = true;
                this.selection = { r1: pos.r, c1: pos.c, r2: pos.r, c2: pos.c };
                this._requestPaint();
            });

            window.addEventListener("mousemove", (e) => {
                if (!this.selecting || !this.selection) return;
                const pos = this._coordsToCell(e.clientX, e.clientY);
                this.selection.r2 = pos.r;
                this.selection.c2 = pos.c;
                this._requestPaint();
            });

            window.addEventListener("mouseup", () => {
                if (!this.selecting) return;
                this.selecting = false;
                if (this.selection && this.selection.r1 === this.selection.r2 && this.selection.c1 === this.selection.c2) {
                    this.selection = null;
                    this._requestPaint();
                }
            });

            this.inputEl.addEventListener("focus", () => {
                this.focused = true;
                this.onFocusChange(true);
                this._requestPaint();
            });

            this.inputEl.addEventListener("blur", () => {
                this.focused = false;
                this.onFocusChange(false);
                this._requestPaint();
            });

            this.inputEl.addEventListener("compositionstart", () => {
                this.composing = true;
            });

            this.inputEl.addEventListener("compositionend", (e) => {
                this.composing = false;
                if (e.data) {
                    this.onSend(e.data);
                }
                this.inputEl.value = "";
            });

            this.inputEl.addEventListener("input", () => {
                if (this.composing) return;
                const val = this.inputEl.value;
                if (val) {
                    this.inputEl.value = "";
                    this.onSend(val.replace(/\r?\n/g, "\r"));
                }
            });

            this.inputEl.addEventListener("paste", (e) => {
                e.preventDefault();
                e.stopPropagation();
                const text = (e.clipboardData || window.clipboardData).getData("text");
                if (text) {
                    this.onSend(text.replace(/\r?\n/g, "\r"));
                }
            });

            this.inputEl.addEventListener("keydown", (e) => {
                // Global toggle shortcut Ctrl+` / Cmd+`
                if ((e.ctrlKey || e.metaKey) && e.key === "`") {
                    return;
                }
                // Shift+Escape leaves the terminal focus back to the Toggle button for keyboard accessibility
                if (e.shiftKey && e.key === "Escape") {
                    e.preventDefault();
                    e.stopPropagation();
                    const toggleBtn = document.getElementById("btn-toggle-console");
                    if (toggleBtn) toggleBtn.focus();
                    return;
                }

                const selected = this.getSelectedText();
                if ((e.metaKey || e.ctrlKey) && (e.key === "c" || e.key === "C") && selected.length > 0) {
                    e.preventDefault();
                    e.stopPropagation();
                    if (navigator.clipboard && navigator.clipboard.writeText) {
                        navigator.clipboard.writeText(selected);
                    }
                    this.selection = null;
                    this._requestPaint();
                    return;
                }

                // Allow browser paste (Cmd+V / Ctrl+V) to trigger the paste event cleanly
                if ((e.metaKey || e.ctrlKey) && (e.key === "v" || e.key === "V")) {
                    e.stopPropagation();
                    return;
                }

                // Allow standard browser shortcuts with Cmd on macOS (Cmd+R, Cmd+L, Cmd+T, etc.)
                if (e.metaKey) {
                    return;
                }

                e.stopPropagation();

                if (e.ctrlKey && !e.altKey) {
                    const k = e.key.toLowerCase();
                    if (k.length === 1 && k >= "a" && k <= "z") {
                        e.preventDefault();
                        const ctrlByte = k.charCodeAt(0) - 96;
                        if (ctrlByte === 4) {
                            this.onWMModeToggle();
                        } else if (ctrlByte === 3) {
                            this.onWMModeToggle(false);
                        }
                        this.onSend(String.fromCharCode(ctrlByte));
                        return;
                    }
                }

                let seq = null;
                switch (e.key) {
                    case "Enter":
                        seq = "\r";
                        break;
                    case "Backspace":
                        seq = "\x7f";
                        break;
                    case "Delete":
                        seq = "\x1b[3~";
                        break;
                    case "Tab":
                        seq = "\t";
                        break;
                    case "Escape":
                        seq = "\x1b";
                        break;
                    case "ArrowUp":
                        seq = "\x1b[A";
                        break;
                    case "ArrowDown":
                        seq = "\x1b[B";
                        break;
                    case "ArrowRight":
                        seq = "\x1b[C";
                        break;
                    case "ArrowLeft":
                        seq = "\x1b[D";
                        break;
                    case "Home":
                        seq = "\x1b[H";
                        break;
                    case "End":
                        seq = "\x1b[F";
                        break;
                    default:
                        if (e.key.length === 1 && !e.isComposing) {
                            seq = e.key;
                        }
                        break;
                }

                if (seq !== null) {
                    e.preventDefault();
                    this.selection = null;
                    this.inputEl.value = "";
                    this.onSend(seq);
                }
            });

            if (typeof ResizeObserver !== "undefined") {
                this._resizeObserver = new ResizeObserver(() => {
                    this.fit();
                });
                this._resizeObserver.observe(this.viewport);
            } else {
                window.addEventListener("resize", () => this.fit());
            }
        }
    }

    function setupConsole() {
        const workspace = document.getElementById("workspace");
        const c64Stage = document.getElementById("c64-stage");
        const resizer = document.getElementById("split-resizer");
        const panel = document.getElementById("console-panel");
        const viewport = document.getElementById("vt100-viewport");
        const termCanvas = document.getElementById("vt100-canvas");
        const termInput = document.getElementById("vt100-input");
        const dimsEl = document.getElementById("console-dims");
        const focusPill = document.getElementById("focus-pill");
        const wmStrip = document.getElementById("wm-help-strip");

        const btnToggle = document.getElementById("btn-toggle-console");
        const btnWM = document.getElementById("btn-console-wm");
        const btnCtrlC = document.getElementById("btn-console-ctrlc");
        const btnEsc = document.getElementById("btn-console-esc");
        const btnClear = document.getElementById("btn-console-clear");
        const btnReconnect = document.getElementById("btn-console-reconnect");
        const btnMaximize = document.getElementById("btn-console-maximize");
        const btnClose = document.getElementById("btn-console-close");

        if (!panel || !viewport || !termCanvas || !termInput) {
            return;
        }

        let sessionActive = false;
        let consoleOpen = false;
        let fullConsole = false;
        let wmMode = false;

        function setWMModeUI(next) {
            wmMode = typeof next === "boolean" ? next : !wmMode;
            if (btnWM) {
                btnWM.dataset.active = wmMode ? "true" : "false";
                btnWM.setAttribute("aria-pressed", wmMode ? "true" : "false");
            }
            if (wmStrip) {
                wmStrip.hidden = !wmMode;
            }
        }

        function updateFocusBadge(consoleFocused) {
            panel.dataset.focused = consoleFocused ? "true" : "false";
            if (c64Stage) {
                c64Stage.dataset.focused = consoleFocused ? "false" : "true";
            }
            if (focusPill) {
                focusPill.dataset.target = consoleFocused ? "vt100" : "c64";
                focusPill.textContent = consoleFocused ? "Input: VT100" : "Input: C64";
            }
            if (consoleFocused && typeof window.symphonyReleaseAllC64Keys === "function") {
                window.symphonyReleaseAllC64Keys();
            }
        }

        const term = new VT100Terminal({
            viewport: viewport,
            canvas: termCanvas,
            inputEl: termInput,
            onSend: (data) => {
                if (!sessionActive) {
                    if (data === "\r" || data === "\n") {
                        connectSession();
                    }
                    return;
                }
                if (typeof wasmTermWrite === "function") {
                    wasmTermWrite(data);
                }
            },
            onResize: (cols, rows) => {
                if (dimsEl) {
                    dimsEl.textContent = `${cols}x${rows}`;
                }
                if (sessionActive && typeof wasmTermResize === "function") {
                    wasmTermResize(cols, rows);
                }
            },
            onFocusChange: (focused) => {
                updateFocusBadge(focused);
            },
            onWMModeToggle: (explicitState) => {
                setWMModeUI(explicitState);
            },
        });

        function connectSession() {
            if (typeof wasmTermOpen !== "function") {
                term.writeText("\r\n\x1b[31m[VT100 bridge unavailable in WASM build]\x1b[0m\r\n");
                return;
            }
            term.reset();
            term.fit();
            if (dimsEl) {
                dimsEl.textContent = `${term.cols}x${term.rows}`;
            }
            setWMModeUI(false);
            sessionActive = true;
            wasmTermOpen(
                term.cols,
                term.rows,
                (uint8Chunk) => {
                    term.writeBytes(uint8Chunk);
                },
                () => {
                    sessionActive = false;
                    setWMModeUI(false);
                    term.writeText("\r\n\x1b[33m[Session closed — press Enter or click Reconnect to start a new VT100 session]\x1b[0m\r\n");
                }
            );
        }

        function setConsoleOpen(open) {
            consoleOpen = open;
            panel.hidden = !open;
            if (resizer) {
                resizer.hidden = !open || fullConsole;
            }
            if (btnToggle) {
                btnToggle.setAttribute("aria-expanded", open ? "true" : "false");
            }
            if (!open && fullConsole) {
                fullConsole = false;
                workspace.dataset.layout = "split";
                if (btnMaximize) {
                    btnMaximize.setAttribute("aria-pressed", "false");
                    btnMaximize.textContent = "Full";
                }
            }
            if (open) {
                requestAnimationFrame(() => {
                    term.fit();
                    if (!sessionActive) {
                        connectSession();
                    }
                    term.focus();
                });
            } else {
                updateFocusBadge(false);
            }
        }

        window.symphonyToggleConsole = function () {
            setConsoleOpen(!consoleOpen);
        };

        window.symphonyIsConsoleFocused = function (event) {
            if (!consoleOpen) return false;
            if (term.isFocused()) return true;
            if (event && event.target && panel.contains(event.target)) return true;
            return false;
        };

        if (btnToggle) {
            btnToggle.addEventListener("click", () => setConsoleOpen(!consoleOpen));
        }
        if (btnClose) {
            btnClose.addEventListener("click", () => setConsoleOpen(false));
        }
        if (btnMaximize) {
            btnMaximize.addEventListener("click", () => {
                fullConsole = !fullConsole;
                workspace.dataset.layout = fullConsole ? "full-console" : "split";
                if (resizer) {
                    resizer.hidden = !consoleOpen || fullConsole;
                }
                btnMaximize.setAttribute("aria-pressed", fullConsole ? "true" : "false");
                btnMaximize.textContent = fullConsole ? "Split" : "Full";
                requestAnimationFrame(() => {
                    term.fit();
                    term.focus();
                });
            });
        }
        if (btnWM) {
            btnWM.addEventListener("click", () => {
                if (!sessionActive) connectSession();
                setWMModeUI();
                if (typeof wasmTermWrite === "function") {
                    wasmTermWrite("\x04");
                }
                term.focus();
            });
        }
        if (btnCtrlC) {
            btnCtrlC.addEventListener("click", () => {
                setWMModeUI(false);
                if (sessionActive && typeof wasmTermWrite === "function") {
                    wasmTermWrite("\x03");
                }
                term.focus();
            });
        }
        if (btnEsc) {
            btnEsc.addEventListener("click", () => {
                if (sessionActive && typeof wasmTermWrite === "function") {
                    wasmTermWrite("\x1b");
                }
                term.focus();
            });
        }
        if (btnClear) {
            btnClear.addEventListener("click", () => {
                term.reset();
                if (sessionActive && typeof wasmTermWrite === "function") {
                    wasmTermWrite("\r");
                }
                term.focus();
            });
        }
        if (btnReconnect) {
            btnReconnect.addEventListener("click", () => {
                connectSession();
                term.focus();
            });
        }
        if (c64Stage) {
            c64Stage.addEventListener("mousedown", () => {
                if (document.activeElement === termInput) {
                    termInput.blur();
                }
                updateFocusBadge(false);
            });
        }

        // Draggable split-pane divider
        if (resizer) {
            let dragging = false;
            resizer.addEventListener("mousedown", (e) => {
                e.preventDefault();
                dragging = true;
                resizer.dataset.dragging = "true";
            });
            window.addEventListener("mousemove", (e) => {
                if (!dragging) return;
                const rect = workspace.getBoundingClientRect();
                if (rect.width <= 0) return;
                const rightWidthPct = ((rect.right - e.clientX) / rect.width) * 100;
                const clamped = Math.max(26, Math.min(78, rightWidthPct));
                document.documentElement.style.setProperty("--split-console-width", clamped.toFixed(2) + "%");
                term.fit();
            });
            window.addEventListener("mouseup", () => {
                if (!dragging) return;
                dragging = false;
                resizer.dataset.dragging = "false";
                term.fit();
            });
        }

        updateFocusBadge(false);

        if (window.symphonyConfig && window.symphonyConfig.openConsoleOnBoot) {
            setConsoleOpen(true);
        }
    }

    window.setupConsole = setupConsole;
})();
