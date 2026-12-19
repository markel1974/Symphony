# Cycle-Accurate CPU Emulation Paradigm — MOS 6510 Template

This document describes the **cycle-accurate CPU emulation paradigm** used in the MOS 6510 (and now replicated in the Z80 rewrite). It is designed as a **template for implementing new processors** with precise timing, interrupt handling, and hardware-faithful behavior.

---

## 1. Core Philosophy

### 1.1 Micro-Op Chain Model
- **`Emulate()` executes exactly ONE micro-op** per call.
- Each micro-op is a method on the CPU struct (e.g., `func (cpu *Z80) instOpINI()`).
- The CPU has a `next func()` field that points to the **next micro-op** to execute.
- This creates a **linked chain of micro-operations** that models the real CPU's state machine.

### 1.2 Instruction Boundary = Interrupt Sampling Point
- Interrupts are **only checked at instruction boundaries** (not mid-instruction).
- This matches real CPU behavior where interrupts are sampled between instructions.
- The instruction boundary is marked by a special micro-op (e.g., `instOpINI` for Z80).

### 1.3 T-State Accuracy
- Every instruction charges **exact T-state counts** to the CPU.
- Timing is tracked via `cpu.cycleCost` (decremented by `charge(n)`).
- No "cheating" with approximate timing — every memory access, register write, and flag update has a cost.

---

## 2. CPU Struct Design

### 2.1 Flat Register Fields (No Sub-Structs)
```go
type Z80 struct {
    a, f     uint8   // Accumulator, Flags
    aP, fP   uint8   // Shadow registers (for EX AF,AF')
    bc, de, hl uint16 // Register pairs
    bcP, deP, hlP uint16 // Shadow pairs
    sp, pc   uint16   // Stack pointer, Program counter
    i, r     uint8    // Interrupt vector, Refresh counter
    
    // Control flags
    iff1, iff2 bool   // Interrupt flip-flops
    im         uint8  // Interrupt mode (0, 1, 2)
    halted     bool   // HLT state
    nmiPending bool   // NMI latch
    irqPending bool   // IRQ latch
    
    // Timing
    cycleCost int      // Current instruction T-state budget
    next      func()   // Next micro-op to execute
    
    // Bus interface
    bus IZ80Bus
}
```

**Why flat fields?**
- Direct access without pointer chasing (faster).
- Reflect-friendly (no nested structs to unwrap).
- Matches hardware register layout more closely.

### 2.2 Shadow Registers
- Use `*P` suffix for shadow/alternate registers (e.g., `aP`, `bcP`).
- Enables fast EX AF,AF' / EXX without swapping entire structs.

---

## 3. Micro-Op Architecture

### 3.1 Micro-Op Types
```go
type microop struct {
    tstates int  // T-states this micro-op consumes
    bytes   int  // Operand bytes to consume (after opcode)
}
```

### 3.2 Instruction Tables
- Each opcode maps to a `microop` with exact T-state cost.
- Tables are initialized in `init()` or via `buildXxxTable()` functions.
- Example: `opTables[3][256]` for Z80 (main, CB, ED prefixes).

### 3.3 Micro-Op Execution Flow
```
Emulate() {
    cpu.next()  // Execute one micro-op
}

instOpINI() {  // Instruction boundary
    // 1. Apply deferred EI (if any)
    // 2. Check interrupts (compute())
    // 3. If halted, handle HALT
    // 4. Fetch opcode
    // 5. Dispatch to execMain/execCB/execED
}

execMain() {
    // Execute full instruction
    // Charge accurate T-states via cpu.charge(n)
    // Set cpu.next = cpu.instOpINI
}
```

---

## 4. Interrupt Handling

### 4.1 NMI (Non-Maskable Interrupt)
- **Preempts immediately** (doesn't wait for instruction boundary).
- `NMI()` sets `cpu.next = cpu.instOpNMI` and runs it.
- `instOpNMI` pushes PC, jumps to 0x0066, sets `nmiActive = true`.

### 4.2 IRQ (Maskable Interrupt)
- **Latched** via `irqPending` flag.
- **Sampled at instruction boundary** inside `instOpINI`.
- If `irqPending && iff1 && !nmiActive`, service IRQ.

### 4.3 Interrupt Modes
- **IM0**: `nop` + 4 T-states (undefined behavior on real Z80).
- **IM1**: Jump to 0x0038, charge 13 T-states (or 19 if NMI active).
- **IM2**: Read vector from bus, jump to `(I << 8) | byte`, charge 19 T-states.

### 4.4 Delayed EI
- `EI` instruction sets `eiDelay = true`.
- EI is **deferred** until the **next instruction boundary**.
- Prevents interrupt immediately after EI (hardware-accurate).

---

## 5. Flag Handling

### 5.1 Flag Bits
```go
const (
    FLAG_C = 0  // Carry
    FLAG_N = 1  // Add/Subtract
    FLAG_P = 2  // Parity/Overflow (V on Intel)
    FLAG_X = 3  // Undocumented (bit 3 of result)
    FLAG_H = 4  // Half Carry
    FLAG_Y = 5  // Undocumented (bit 5 of result)
    FLAG_Z = 6  // Zero
    FLAG_S = 7  // Sign
)
```

### 5.2 Flag Helpers
- `GetFlag(flag uint8) bool`
- `SetFlag(flag uint8)`
- `ResetFlag(flag uint8)`
- `SetFlagValue(flag uint8, value bool)`

**Never use direct bit manipulation** — always use helpers for consistency.

---

## 6. Memory Access

### 6.1 Bus Interface
```go
type IZ80Bus interface {
    Read(addr uint16) uint8
    Write(addr uint16, data uint8)
}
```

**No type assertions** — use the interface, not the concrete `*Bus`.

### 6.2 Memory-Indexed Operations
- INC/DEC (HL), LD A,(HL), etc. use `cpu.ReadMem(ptr)` / `cpu.WriteMem(ptr, val)`.
- These helpers handle address calculation and T-state charging.

---

## 7. Timing Model

### 7.1 Cycle Cost Tracking
```go
cpu.cycleCost -= tstates  // Charge T-states
```

- `cycleCost` starts at a large value (e.g., 1000) and decrements.
- When `cycleCost <= 0`, the CPU is "done" with the current instruction.
- The emulator loop calls `Emulate()` until `cycleCost > 0`.

### 7.2 Instruction Completion
- Each instruction sets `cpu.next = cpu.instOpINI` when done.
- This ensures the next `Emulate()` call checks interrupts.

---

## 8. Prefix Handling (CB, ED, DD, FD)

### 8.1 Prefix Opcodes
- `0xCB` → `execCB()` (bit operations)
- `0xED` → `execED()` (extended instructions)
- `0xDD`/`0xFD` → `execIndexPrefix()` (IX/IY instructions)

### 8.2 Prefix Execution
- Prefix opcodes **consume the prefix byte** and then dispatch to the second opcode.
- T-states are charged for both bytes.

---

## 9. Reset and Initialization

### 9.1 Reset State
```go
func (cpu *Z80) Reset() {
    cpu.a, cpu.f = 0, 0xFF
    cpu.bc, cpu.de, cpu.hl = 0, 0, 0
    cpu.sp, cpu.pc = 0xFFFF, 0
    cpu.i, cpu.r = 0, 0
    cpu.iff1, cpu.iff2 = false, false
    cpu.im = 0
    cpu.halted = false
    cpu.nmiPending, cpu.irqPending = false, false
    cpu.eiDelay = false
    cpu.next = cpu.instOpINI
    cpu.cycleCost = 1000
}
```

---

## 10. Testing Strategy

### 10.1 Unit Tests
- Test individual instructions (LDB, NOP, etc.).
- Verify register values and flags after execution.
- Check T-state counts.

### 10.2 Integration Tests
- Run small programs (e.g., loop, interrupt handler).
- Verify cycle-accurate timing.
- Test interrupt scenarios (NMI, IRQ, IM0/IM1/IM2).

---

## 11. Common Pitfalls

### 11.1 Interrupt Timing
- **Don't check interrupts mid-instruction** — only at boundaries.
- **Don't forget delayed EI** — EI doesn't enable interrupts immediately.

### 11.2 Flag Updates
- **Undocumented flags (X, Y, P/V)** must be set correctly for some instructions.
- **Half Carry** is tricky — use the formula `(op1 & 0x0F) + (op2 & 0x0F) > 0x0F`.

### 11.3 Memory Access
- **Don't bypass the bus interface** — use `ReadMem`/`WriteMem` helpers.
- **Don't forget T-state charging** for memory access.

---

## 12. Template for New Processors

To implement a new cycle-accurate CPU:

1. **Define the CPU struct** with flat register fields.
2. **Create micro-op tables** with exact T-state costs.
3. **Implement `Emulate()`** as `cpu.next()`.
4. **Create instruction boundary micro-op** (e.g., `instOpINI`).
5. **Implement interrupt handling** (NMI preempt, IRQ latch).
6. **Add flag helpers** (GetFlag, SetFlag, etc.).
7. **Define bus interface** (Read/Write).
8. **Write reset function** to initialize state.
9. **Test with unit and integration tests**.

---

## 13. References

- **MOS 6510**: Original cycle-accurate implementation.
- **Z80**: Full rewrite following MOS 6510 paradigm.
- **mos6510_rev1**: Reference implementation in this repo.

---

**Author**: AI Assistant  
**Date**: 2026-12-18  
**License**: Same as repository