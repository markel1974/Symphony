# Z80 cycle-accurate rewrite (mos6510_rev1 style)

## Goal

Make the Z80 CPU (`src/hardware/z80`) cycle-accurate so a full ZX Spectrum
can run, following the exact design pattern of
`src/hardware/mos6510_rev1`.

## Chosen model: literal mos6510

One micro-op == one machine cycle == one bus access. Each opcode is a chain
of closures stored in `cpu.next`; `Emulate()` executes exactly one closure
(one bus cycle) per call. Interrupts (`NMI`/`IRQ`) overwrite `cpu.next` and
run immediately, preempting at any machine-cycle boundary. T-state cost of
each micro-op is charged from the opcode's documented cycle breakdown.

## Structure

- `z80.go` — `Z80` struct (flat fields: `a`, `f`, `aP`, `fP`, `bc`, `de`, `hl`, etc.), `Emulate()`, `NMI()`, `IRQ()`, `Reset()`, register helpers (`GetB`, `GetC`, `GetBC`, `SetB`, etc.), flag helpers (`SetFlagValue`, `GetFlag`, etc.).
- `microop.go` — `microop{tstates, bytes}` struct, `opTables` array (3×256 for main/CB/ED), table initializers.
- `microops.go` — complete instruction set: flag helpers (`setXY`, `logicFlags`, `addFlags`, `subFlags`, `incDecFlags`), condition evaluation (`condTrue`), ALU dispatch (`aluOp`), decoder (`instOpINI`), executors (`execMain`, `execCB`, `execED`, `execIndexPrefix`), instruction helpers (`incReg`, `addHL`, `fetchByte`, `fetchWord`, etc.).
- `tables.go` — opcode tables with T-states and operand byte counts for all main/CB/ED opcodes.
- `interrupts.go` — NMI/IRQ request lines (`TriggerNMI`/`TriggerIRQ`/`ClearIRQ`), interrupt sampling (`compute()`), acknowledge sequences (`instOpNMI`, `instOpIRQ0/1/2`), stack operations (`pushStack`/`popStack`), `serviceNMI`/`serviceIRQ`.

## Public API

Keep `IZ80`, `IZ80Bus`, `IZ80Socket`, `IdIZ80` in `src/references/iz80.go`
intact. Do NOT add methods to the `IZ80Bus` interface; the concrete
`*Bus` implements extra optional interfaces (e.g. wait / interrupt-ack
signaling) via interface assertion inside the CPU package.

## Faithful emulation checklist

- T-state timing charged per instruction (via `cpu.charge(n)` subtracting from `cpu.cycleCost`).
- Interrupts sampled only at instruction boundaries (inside `instOpINI`).
- R register refreshed on every fetch (incremented in `fetchByte`).
- IM0/IM1/IM2 acknowledge sequences exact:
  - IM0: data bus byte (NOP 0x00 for ZX Spectrum compatibility)
  - IM1: fixed vector 0x0038
  - IM2: vector `cpu.i<<8 | acknowledge_byte` from bus
- Delayed EI: `iff2=iff1` then `iff1=0` semantics; interrupts disabled for the instruction after EI (`eiDelay` flop).
- HALT behaves like NOP internally but suppresses the fetch loop (parks at `instOpHalt`).
- NMI preempts immediately (replaces `cpu.next`, runs on next `Emulate()`).
- IRQ latches in `irqPending`, sampled at instruction boundary via `compute()`.