# Z80 CPU Emulation

This package provides a **cycle-accurate** emulator for the Zilog Z80 8-bit CPU, following the mos6510_rev1-style micro-op chain architecture. The emulator implements the full main opcode set (including CB bit operations and ED prefix instructions), the interrupt modes (IM0/IM1/IM2), and NMI handling with T-state timing.

## Architecture

The emulator uses a **micro-op chain** model where each micro-op represents one T-state. Each opcode is a chain of closures stored in `cpu.next`; `Emulate()` executes exactly one closure (one T-state) per call.

### Execution model invariants

The core is a **temporal machine** (a finite state machine over micro-ops), not an instruction interpreter. `Emulate()` is not `Step()` — it corresponds to a single clock impulse, and the meaning of an instruction is distributed across the chain of micro-ops it triggers. Three invariants define the model:

1. **`Emulate()` = one clock impulse (one T-state).** No cycle counting, no bulk accounting: there is no `cycleCost` in this package.
2. **`cpu.next` = the next micro-op.** Reading a single function tells you *what* a micro-op does; the instruction's behavior and its total T-state count emerge from composing the chain and are observable only at runtime (`S(t+1) = F(S(t), E(t))`).
3. **Every micro-op preserves temporal progression.** It models exactly one T-state of bus activity or internal wait, and always leaves `cpu.next` set to a valid micro-op, so the machine can be suspended and resumed at any T-state boundary.
4. **A micro-op must not alter the clock semantics arbitrarily.** The timing contract (one micro-op == one T-state) is verified independently of the instruction's semantics: no micro-op may add or consume extra clock impulses, and none may mutate the timing state (e.g. the `eiDelay` flop) as a side effect of what an instruction means.

When modifying this package, do not "simplify" `Emulate()` into an instruction loop or reintroduce per-instruction cycle costs: that would destroy the temporal model the whole architecture is built on.

### Core files

| File | Purpose |
|------|---------|
| `z80.go` | `Z80` struct with flat fields (`a`, `f`, `aP`, `fP`, `bc`, `de`, `hl`, `sp`, `pc`, `ix`, `iy`, `i`, `r`, etc.), `Emulate()`, `NMI()`, `IRQ()`, `Reset()`, register helpers (`GetByteReg`, `SetByteReg`, `GetWordReg`, `SetWordReg`), flag helpers (`SetFlagValue`, `GetFlag`, `ResetFlag`, etc.), `atInstructionBoundary` flag |
| `control_unit.go` | `ControlUnit` struct with mode tables, op-id registry, accessor methods (`GetInstOp*`), instruction dispatch (`ReturnToDispatcher`) |
| `accessors.go` | Typed closure wrappers for `*ControlUnit` methods |
| `inst.go` | Main instruction implementations: `InstOpINI` (dispatcher), `InstOpNOP`, `InstOpHalt`, `InstOpCBPrefix`, `InstOpEDPrefix`, `InstOpIXPrefix`, `InstOpFDPrefix` |
| `alu_extra.go`, `arith16.go`, `load.go`, `shift.go`, `jump.go`, `block.go`, `edops.go` | Instruction implementations by category |
| `chains.go`, `chains_accessors.go` | Shared idle-padding chains `T<N>Chain<i>` (N=1..30) and their typed accessors; the final op of every chain calls `ReturnToDispatcher` |
| `interrupts.go` | NMI/IRQ request lines (`TriggerNMI`/`TriggerIRQ`/`ClearIRQ`), interrupt sampling (`compute()`), acknowledge sequences, stack operations |
| `microops.go` | Helper functions: `fetchByte`, `fetchWord`, `indexReg`, `readEffHL`, `writeEffHL`, ALU helpers, flag helpers. Deprecated executors (`execCBDeprecated`, `execEDDeprecated`) |
| `instops_split.go`, `instops_stubs.go`, `instops_missing.go` | Remaining instruction implementations |

### Register layout

- 8-bit registers: `a`, `f`, `b`, `c`, `d`, `e`, `h`, `l`
- 16-bit registers: `bc`, `de`, `hl`, `sp`, `pc`, `ix`, `iy`
- `i` (interrupt vector), `r` (refresh), `iff1`, `iff2`, `im` (interrupt mode)

The `f` register holds flags in the standard layout:
`S Z x H x P/V N C` (bits 7..0). `Y`/`X` (bits 3 and 5) mirror `H`/`P/V`.

## Instruction table

Each opcode maps to a micro-op closure in the mode table:

- `modeTable[op]` — dispatch table mapping main opcodes to micro-op functions
- `cbTable[op]` — CB prefix dispatch table
- `edTable[op]` — ED prefix dispatch table

### Opcode coverage

- **Main table (0x00-0xFF)**: all opcodes are implemented, including the
  undocumented `DD/FD`-free forms (`SLP`/`ILL`, extended ALU ops 0xC0-0xFF
  are handled by their base handlers with extended flags), `RLD/LDD`, and
  `ED`-style exchanges.
- **CB prefix (0xCB)**: full 256-opcode set — rotates/shifts (RLC, RRC, RL,
  RR, SLA, SRA, SRL, SLL) and BIT/RES/SET for every register, plus `RLD`/
  `LDD` at 0x67/0x6F.
- **ED prefix (0xED)**: block instructions (LDI/LDD/LDIR/LDDR, CPI/CPR/CPIR/
  CPDR, INI/INIR/IND/INDR, OUTI/OTIR/OUTD/OTDR), `IN r,(C)`/`OUT (C),r`,
  negated arithmetic (NEG, ADC/SBC/CP HL with full precision), `IM 0/1/2`,
  and the `RRD`-style exchange handlers.

### Interrupts

Interrupts are serviced in `Emulate` through the `cpu.next` dispatch field,
after every instruction:

- **NMI**: non-maskable, always taken (23 T-states), pushes PC and jumps to
  0x0066. The NMI flip-flop prevents re-entry.
- **IRQ**: taken only when `iff1` is set and the CPU is not halted; the
  handler depends on the interrupt mode:
  - **IM0**: the opcode at the bus is executed as an instruction (opcode
    fetch from `Bus.Read`)
  - **IM1**: jump to 0x0038 with `R` set to `i`
  - **IM2**: vector read from `(i<<8 | n)` where `n` is the byte fetched
    from the bus
- **EI**: enables interrupts after the next instruction executes
  (`eiDelay`), per the Z80's delayed-interrupt semantics.
- **HALT**: the CPU stays halted until NMI or IRQ wakes it; `iff1` is
  cleared on take.

## Usage

```go
cpu := z80.NewZ80(parent, factory, "cpu", 0)
cpu.Setup()
cpu.Bind(socket, quartz, bus)
cpu.Reset()
cpu.Emulate()
```

`Bind` accepts an `IZ80Socket`; interrupt sources (NMI/IRQ) can be wired
through the bus callbacks (`Bus.In`/`Bus.Out` for IM0-style interrupt
acknowledge cycles).

## Testing

Run with:

```
go test ./src/hardware/z80/...
```

The SST (Self-Test System) test harness in `sst_test.go` runs ~1,600,000 test cases across multiple JSON fixture files. It compares memory access sequence (address + write direction) and total T-state count. Full run takes ~83 seconds.