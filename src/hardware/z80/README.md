# Z80 CPU Emulation

This package provides an emulator for the Zilog Z80 8-bit CPU. The emulator
implements the full main opcode set (including CB bit operations and ED
prefix instructions), the interrupt modes (IM0/IM1/IM2), and NMI handling.

## Architecture

The emulator is table-driven: every opcode maps to an `InstructionTemplate`
built at CPU creation time by `buildInstructionTable` (table.go). The table
is compacted at runtime by `compactInstructionTable`, which rewrites each
template into a dense `Instruction` with a pre-computed T-state count and
dispatch kind.

### Core files

| File | Purpose |
|------|---------|
| `z80.go` | Main CPU struct, register state, flags, `Reset`, `Emulate`, instruction fetch/execute, `next` dispatch for interrupts |
| `op.go` | Base instruction handlers (LD, 8/16-bit arithmetic, stack, jumps, block transfers, single-byte and exchange instructions) |
| `op_arith.go` | ADC/SBC/CP handlers (immediate and register variants, plus DAA) |
| `op_logic.go` | AND/OR/XOR handlers |
| `op_bit.go` | CB prefix: BIT/RES/SET/ROT/SLA/SRA/SRL/RLD/LDD handlers |
| `op_ed.go` | ED prefix: block search/copy, I/O, negated arithmetic, interrupts setup |
| `table.go` | Instruction table construction |
| `instructions.go` | Flags, opcode identifiers, `InstructionType` kinds, template and instruction structs |
| `bus.go` | Memory/IO bus wrapper |
| `utils.go` | Helper functions (parity, memory read) |

### Register layout

- 8-bit registers: `a`, `f`, `b`, `c`, `d`, `e`, `h`, `l`
- 16-bit registers: `bc`, `de`, `hl`, `sp`, `pc`, `ix`, `iy`
- `i` (interrupt vector), `r` (refresh), `iff1`, `iff2`, `im` (interrupt mode)

The `f` register holds flags in the standard layout:
`S Z x H x P/V N C` (bits 7..0). `Y`/`X` (bits 3 and 5) mirror `H`/`P/V`.

## Instruction table

Each opcode maps to a template with:

- `kind` — dispatch kind (`TYPE_NOP`, `TYPE_LD`, `TYPE_ARITH`, ...), used by
  `executeInstruction`
- `operand1`, `operand2` — register operands resolved through
  `GetByteReg`/`SetByteReg`/`GetWordReg`/`SetWordReg`
- `tStates` — T-state cost (undocumented opcodes are extended by the handler
  via `additionalTStates`)
- `handler` — the method executed for the opcode
- `immediateLen` — number of immediate bytes to fetch (0, 1, 2, or 3 for the
  IX/IY displacement form)
- `format` — display format for the debugger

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

Tests cover creation, register accessors, flags, DAA, and basic instruction
execution through a scripted bus.