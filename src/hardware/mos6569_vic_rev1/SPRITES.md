# VIC-II Sprite Rendering: A Pipelined Approach

This document details the cycle-accurate, pipelined sprite rendering model of the MOS 6569 (VIC-II) chip and its specific implementation within this Go package. This architecture is a direct result of the "Structure Precedes Function" philosophy outlined in the main `README.md`, ensuring that complex hardware behaviors emerge naturally from a faithful software model.

## The Hardware Pipeline: A One-Line Delay

A common simplification in emulators is to assume that the data for a sprite on scanline `N` is fetched, prepared, and drawn entirely within the lifecycle of scanline `N`. On real hardware, this is not the case. The VIC-II is a highly efficient pipeline processor that works ahead.

The key principle is that the **preparation of sprite data for scanline `N+1` occurs during the execution of scanline `N`**. This creates a one-line delay that is crucial for correctly emulating timing-sensitive graphical effects.

The process is divided into two logical phases that overlap in time:

### 1. Preparation Phase (Scanline `N`)

While the raster beam is drawing the visible pixels of scanline `N`, the VIC-II is already using the horizontal and vertical blanking periods to prepare for the *next* line, `N+1`. This involves:

* **Y-Coordinate Check:** At the end of scanline `N`, the VIC-II checks which sprites' Y-coordinates match scanline `N+1`. This determines which sprites will be active and require data fetching.
* **DMA:** During the horizontal blanking period, the VIC-II performs DMA for each of the 8 sprites. Each sprite has its own time slot in which it fetches its data pointer and the three bytes of graphics data for the line. **Only these three data bytes are latched** (into the sprite shift register). X position, color, multicolor registers, multicolor/expansion/priority bits are *not* latched: they are read from the registers while the pixels are generated.

### 2. Drawing Phase (Scanline `N+1`)

While the beam draws the visible part of the line, each displayed sprite compares its X register with the beam position. When they match, the shift register starts and outputs 24 pixels (48 with X expansion). Color and priority are applied pixel by pixel, with the register values of that moment. This is why a program can change the color or the priority of a sprite in the middle of a line ("color split"), or move a sprite before the beam reaches it and see it at the new position on the same line. Once a sprite has started, it runs until its shift register is empty even if X changes; an X moved ahead of the beam starts it again only if the sprite DMA has refilled the shift register in the meantime.

Collisions are detected pixel by pixel as well: $D01E/$D01F and the collision IRQ flags are set in the cycle in which the overlapping pixels are generated. The IRQ flag is set only when a collision register goes from 0 to non-zero.

## The Software Implementation

### Sprite DMA and Shift Register

The three s-accesses write the sprite data registers (`SpriteLatch`, one set of 3 bytes). The `Sequencer` marks the DMA cycles of each sprite in the column of that cycle (`SpritesUnit.DMAPointerCycle`, `DMADataCycle`), and `Sprite.drawRange` applies them at the pixels of VICE `draw_sprites8`: from pixel 3 of the p-access cycle the shift register is halted (it keeps outputting its pixel register); in the cycle of the second and third s-access the sprite is deactivated at pixel 2, the shift register is loaded from the data registers at pixel 4 and the halt ends before pixel 7. On lines without pixel generation the data cycle is applied at once (`Sprite.dmaLoad`).

A sprite has two signals, as on the chip: `active` (the X comparator matched, the pixel generator outputs the shift register) and `halted`. The shift register shifts zeros in: the sprite ends when the register and its pixel register are both empty.

### Per-Cycle Drawing

In every drawn cycle the `Sequencer` draws 8 graphics pixels and then calls `SpritesUnit.DrawColumn(x0)`, which generates the sprite pixels of the same 8-pixel beam column (`Sprite.drawRange`). The background collision mask of the column is already complete at that point, because the graphics of the column have just been drawn. The collisions found in the column are committed at the start of the next cycle.

Inside every cycle the chip latches the sprite priority ($D01B) and X expansion ($D01D) bits before pixel 6, and the multicolor bits ($D01C, 6569) before pixel 7 (VICE `vicii-draw-cycle.c`, `draw_sprites8`): a CPU write to them is visible from pixel 6/7 of the cycle of the write. Since the CPU writes after the VIC has drawn the cycle, `DrawColumn` generates pixels 0-3 of the column immediately and keeps pixels 4-7 pending (`spriteColumnTail`, split at the same pixel as the graphics, `graphicsTailPixel`): they are generated at the start of the next drawing call (or of the next line, `Prepare`), latching the bits at pixel 6/7 together with the DMA cycles of that column, and their collisions are committed right away, so they become visible to the CPU in the same cycle as before.

Each sprite has a real shift register, `SpriteShiftRegister`, which does not know the latch: `Sprite` loads it (`LoadData`) with the 24 bits of the data registers during the DMA. In the register a pixel is loaded when the X-expansion flip-flop is set (a multicolor bit pair only when the multicolor flip-flop is set too), the register shifts when the X-expansion flip-flop is set, and the flip-flop toggles with X expansion. A $D01C toggle resets the multicolor flip-flop. So changing expansion or multicolor in the middle of a sprite continues from the current bit, and an unaligned last multicolor pair stays out for 1 more pixel (2 expanded), as on the chip (VICE `spritesplit`, all 17 cases).

The set of sprites displayed on a line (`lineFlags`) is taken at cycle 1. A sprite still running past cycle 63 continues into cycle 1.

### Known simplifications

* The border is still painted once at the end of the line (`BordersUnit.Draw`), over the graphics and sprites. Its color is sampled in every cycle and its flip-flops at the start of each segment, so the result is the same as painting it cycle by cycle.
* Color registers ($D020–$D02E) written by the CPU take effect inside the cycle of the write, from its second pixel (`colorWriteDelay`, 6569), as on the chip: the VIC draws the 8 pixels of the cycle before the CPU writes, and the write corrects the pixels that come from that register (`RasterBeam.Patch`, which knows the source of every pixel; the border keeps a color per pixel). Verified with the VICE testprogs (`spritesplit`, `greydot`, `vicii_reg_timing`; see `src/testbench`).
* X position and enable are still applied at the granularity of one cycle: a write affects the column of the following cycle. Expansion, priority and multicolor bits are latched inside the cycle (see above), as are the graphics mode bits of $D011/$D016 (`GraphicsModeLatch`, see `VIDEOMODE_ANALISI.md`).
* When XSCROLL increases in the middle of a line, the pixels between the end of the previous column and the start of the shifted one show the background color ($D021).
* Sprite pixels with priority behind the foreground ($D01B) are hidden only behind foreground pixels while still participating in sprite-sprite priority arbitration and collisions.
