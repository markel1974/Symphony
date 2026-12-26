# MOS 6522 Versatile Interface Adapter (VIA) — Cycle-Accurate Component

## 1. Overview

This package provides a $\Phi_2$ cycle-accurate hardware emulation of the **MOS 6522 Versatile Interface Adapter (VIA)** IC (used in dual-VIA configuration on the Commodore 1541 disk drive, VIC-20, PET/CBM, etc.).

Like all ICs in Symphony, the `VIA` models only the 40-pin silicon itself and delegates board-specific wiring through the `IMos6522Socket` contract.

## 2. Internal Subcircuits

- **Port I/O & Transparent Input Latches (`handshake.go`, `mos6522.go`)**:
  - Separate output registers (`ORA`/`ORB`: `pra`, `prb`), direction registers (`DDRA`/`DDRB`), and transparent 8-bit input latches (`iraLatch`, `irbLatch`).
  - Hardware-faithful Port A vs. Port B read asymmetry: Port A latches and reads the 8 physical pad levels (frozen while `ACR[0]=1` and `IFR[CA1]=1`), whereas Port B always reads output bits directly from `ORB` (`prb & ddrb`) and latches/reads external pins on input bits (`~ddrb`), with bit 7 overridden by Timer 1's `PB7` flip-flop when `ACR[7]=1`.
  - Distinct `$01` (`ORA`/`IRA` with handshake) vs. `$0F` (`ORA_NH`/`IRA_NH` without handshake).
- **Control & Handshake Logic (`CA1`, `CA2`, `CB1`, `CB2` via `PCR`)**:
  - Full 8-mode `PCR` decoding for both `CA2` (`PCR[3:1]`, `IFR[0]`) and `CB2` (`PCR[7:5]`, `IFR[3]` when `SR` is disabled): negative/positive input edges, standard vs. independent interrupts, automatic read/write handshake (`CA2` on `$01` R/W; `CB2` on `$00` W only, restored on active `CA1`/`CB1` edge), 1-cycle $\Phi_2$ pulse output, and manual LOW/HIGH outputs.
- **Timers 1 & 2 (`timer.go`)**:
  - Exact `N + 2` $\Phi_2$ cycle countdown and continuous reload period (with `0xFFFF` visible on the underflow cycle before reload), and exact `N + 1` negative `PB6` edges in Timer 2 pulse-counting mode (`ACR[5]=1`).
  - One-shot `armed` flip-flops preventing spurious re-triggers on subsequent 65,536-cycle wraps, `T1L-H` (`$07`) write clearing `IFR[6]`, and Timer 1 `PB7` one-shot low pulse / free-running square-wave output (`ACR[7]=1`).
- **Shift Register & Serial Clock Generator (`shift_register.go`)**:
  - All 8 `ACR[4:2]` modes (`0..7`): disabled, shift-in (`T2`, $\Phi_2 / 2$, external `CB1`), free-running shift-out at `T2` rate (Mode 4, continuous `MSB -> LSB` recirculation without `IFR[2]`), and shift-out (`T2`, $\Phi_2 / 2$, external `CB1`).
  - Internal `CB1` shift clock output (`WriteCB1`), 8-bit `T2L-L` low-counter reload (`2 * (T2L-L + 2)` $\Phi_2$ cycles per bit), and re-arming + `IFR[2]` clear on `$0A` read/write.
- **Centralized Interrupt Controller (`mos6522.go`)**:
  - `/IRQ` open-drain output strictly tracks `(IFR & IER & 0x7F) != 0` across every register access and internal event, notifying `IRQTrigger()` / `IRQClearTrigger()` on transitions.
