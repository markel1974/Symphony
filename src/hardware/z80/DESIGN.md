# Z80 cycle-accurate rewrite (mos6510_rev1 style)

## Goal

Make the Z80 CPU (`src/hardware/z80`) cycle-accurate so a full ZX Spectrum
can run, following the exact design pattern of
`src/hardware/mos6510_rev1`.

## Chosen model: literal mos6510

One micro-op == one machine cycle == one T-state. Each opcode is a chain
of micro-op closures stored in `cpu.next`; `Emulate()` executes exactly
one closure (one T-state) per call. Interrupts (`NMI`/`IRQ`) overwrite 
`cpu.next` and run immediately, preempting at any T-state boundary.

### Current implementation status

**Bulk accounting phase (current):** The emulator uses mechanical `cpu.cycleCost -= N` 
statements at instruction start/end points instead of true per-T-state micro-op chains. 
This is a transitional approach that maintains correct total T-state counts for the SST 
test harness while the full micro-op chain infrastructure is being built out.

**Per-T-state chains (target):** Each instruction will be decomposed into a chain of 
individual micro-ops (one per T-state), with real work (bus reads/writes, register updates) 
occurring in the first few micro-ops and idle T-states represented as pass-through operations.

## Structure

- `z80.go` — `Z80` struct (flat fields: `a`, `f`, `aP`, `fP`, `bc`, `de`, `hl`, etc.), `Emulate()`, `NMI()`, `IRQ()`, `Reset()`, register helpers (`GetB`, `GetC`, `GetBC`, `SetB`, etc.), flag helpers (`SetFlagValue`, `GetFlag`, etc.), `atInstructionBoundary` flag.
- `control_unit.go` — `ControlUnit` struct with mode tables, op-id registry, accessor methods (`GetInstOp*`), instruction dispatch (`ReturnToDispatcher`).
- `accessors.go` — Typed closure wrappers for `*ControlUnit` methods.
- `inst.go` — Main instruction implementations: `InstOpINI` (dispatcher), `InstOpNOP`, `InstOpHalt`, `InstOpCBPrefix`, `InstOpEDPrefix`, `InstOpIXPrefix`, `InstOpFDPrefix`.
- `alu.go`, `alu_extra.go`, `arith16.go`, `load.go`, `shift.go`, `jump.go`, `block.go`, `edops.go` — Instruction implementations by category.
- `interrupts.go` — NMI/IRQ request lines (`TriggerNMI`/`TriggerIRQ`/`ClearIRQ`), interrupt sampling (`compute()`), acknowledge sequences, stack operations.
- `microops.go` — Helper functions: `fetchByte`, `fetchWord`, `indexReg`, `readEffHL`, `writeEffHL`, ALU helpers, flag helpers. Deprecated executors (`execCBDeprecated`, `execEDDeprecated`).
- `instops_stubs.go`, `instops_missing.go` — Remaining instruction implementations (TODOs).

## Public API

Keep `IZ80`, `IZ80Bus`, `IZ80Socket`, `IdIZ80` in `src/references/iz80.go`
intact. Do NOT add methods to the `IZ80Bus` interface; the concrete
`*Bus` implements extra optional interfaces (e.g. wait / interrupt-ack
signaling) via interface assertion inside the CPU package.

## Faithful emulation checklist

- [x] T-state timing via `cpu.cycleCost` accumulation (currently bulk, transitioning to per-micro-op).
- [ ] Per-T-state micro-op chains where each op consumes exactly one T-state.
- [x] Interrupts sampled only at instruction boundaries (inside `InstOpINI`).
- [x] R register refreshed on every fetch (incremented in `fetchByte`).
- [x] IM0/IM1/IM2 acknowledge sequences exact:
  - IM0: data bus byte (NOP 0x00 for ZX Spectrum compatibility)
  - IM1: fixed vector 0x0038
  - IM2: vector `cpu.i<<8 | acknowledge_byte` from bus
- [x] Delayed EI: `iff2=iff1` then `iff1=0` semantics; interrupts disabled for the instruction after EI (`eiDelay` flop).
- [ ] HALT behaves like NOP internally but suppresses the fetch loop (parks at `InstOpHalt`).
- [x] NMI preempts immediately (replaces `cpu.next`, runs on next `Emulate()`).
- [x] IRQ latches in `irqPending`, sampled at instruction boundary via `compute()`.
- [x] SST test harness compares access sequence + total T-state count only (not cycle numbers within an instruction).

## Testing

SST (Self-Test System) test harness in `sst_test.go`:
- Runs ~1,600,000 test cases across multiple JSON fixture files
- Compares memory access sequence (address + write direction) and total T-state count
- Currently ~83 seconds for full run with ~1,243 failing test cases
- Failure classes: indexed CB instructions, RST instructions, and other bulk-accounted instructions needing proper chain implementation