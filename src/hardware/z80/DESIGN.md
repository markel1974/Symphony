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

## Execution model invariants

This is a **temporal machine** (a finite state machine over micro-ops),
not an instruction interpreter. Three invariants must be preserved by
every change:

1. **`Emulate()` is one clock impulse (one T-state).** It never runs a
   whole instruction and never counts cycles internally. There is no
   `cycleCost` and no bulk timing accounting anywhere in the package.
2. **`cpu.next` identifies the next micro-op.** The semantics of an
   instruction are not in any single function: they are distributed across
   the network of micro-ops linked by assignments to `cpu.next`. Each
   micro-op decides what comes next — another micro-op of the chain, a
   shared padding chain op, or `ReturnToDispatcher`.
3. **Every micro-op preserves temporal progression.** It models exactly
   one T-state of bus activity (or internal wait) and always leaves
   `cpu.next` set to a valid micro-op, so the machine can be suspended
   and resumed at any T-state boundary by external devices.
4. **A micro-op must not alter the clock semantics arbitrarily.** The
   timing contract (one micro-op == one T-state) is verified
   independently of the instruction's semantics. No micro-op may add or
   consume extra clock impulses, and none may mutate the timing state
   (e.g. the `eiDelay` flop) as a side effect of what an instruction
   means — timing mutations happen only at the designated clock-semantic
   points (interrupt sampling in `compute()`, chain structure).

The state transition is `S(t+1) = F(S(t), E(t))`: the next state depends
on the current state, the selected micro-op, and external events (bus
wait states, NMI/IRQ). A single function tells you *what* a micro-op
does; *when* it runs and which transitions it causes are properties of
the chain, observable only at runtime.

### Current implementation status

**Per-T-state chains (complete):** `cpu.cycleCost` has been fully removed. Every
instruction is a chain of micro-ops (one per T-state). Real work (bus reads/writes,
register updates, flag updates) occurs in the first micro-op(s); the remaining T-states
are idle padding supplied by shared chains `T<N>Chain<i>` (see `chains.go`), whose final
op calls `ReturnToDispatcher`. The SST harness counts `Emulate()` calls as T-states.

## Structure

- `z80.go` — `Z80` struct (flat fields: `a`, `f`, `aP`, `fP`, `bc`, `de`, `hl`, etc.), `Emulate()`, `NMI()`, `IRQ()`, `Reset()`, register helpers (`GetB`, `GetC`, `GetBC`, `SetB`, etc.), flag helpers (`SetFlagValue`, `GetFlag`, etc.), `atInstructionBoundary` flag.
- `control_unit.go` — `ControlUnit` struct with mode tables, ed table, op-id registry, accessor methods (`GetInstOp*`), instruction dispatch (`ReturnToDispatcher`).
- `chains.go`, `chains_accessors.go` — Shared idle-padding chains `T<N>Chain<i>` (N=1..30) and their typed accessors.
- `accessors.go` — Typed closure wrappers for `*ControlUnit` methods.
- `inst.go` — Main instruction implementations: `InstOpINI` (dispatcher), `InstOpNOP`, `InstOpHalt`, `InstOpCBPrefix`, `InstOpEDPrefix`, `InstOpIXPrefix`, `InstOpFDPrefix`.
- `cb.go`, `cbx.go` — CB-prefixed instruction implementations (256 cases) and indexed (DD/FD/ED-prefix-adjacent) CB.
- `alu_extra.go`, `arith16.go`, `load.go`, `shift.go`, `jump.go`, `block.go`, `edops.go` — Instruction implementations by category.
- `instops_split.go`, `instops_stubs.go`, `instops_missing.go` — Remaining instruction implementations.
- `interrupts.go` — NMI/IRQ request lines (`TriggerNMI`/`TriggerIRQ`/`ClearIRQ`), interrupt sampling (`compute()`), acknowledge sequences, stack operations.
- `microops.go` — Helper functions: `fetchByte`, `fetchWord`, `indexReg`, `readEffHL`, `writeEffHL`, ALU helpers, flag helpers.

## Public API

Keep `IZ80`, `IZ80Bus`, `IZ80Socket`, `IdIZ80` in `src/references/iz80.go`
intact. Do NOT add methods to the `IZ80Bus` interface; the concrete
`*Bus` implements extra optional interfaces (e.g. wait / interrupt-ack
signaling) via interface assertion inside the CPU package.

## Faithful emulation checklist

- [x] T-state timing via per-T-state micro-op chains (`cpu.cycleCost` fully removed).
- [x] Per-T-state micro-op chains where each op consumes exactly one T-state.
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