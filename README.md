# Symphony: The Transparent Systems Framework

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/markel1974/symphony)](https://goreportcard.com/report/github.com/markel1974/symphony)

**Symphony is not just an emulator. It is a complete ecosystem for exploring, building, and introspecting computing systems.**

Born from a frustration with "black box" emulator designs and opaque backend services, Symphony is a highly modular, open-source framework written purely in Go. It allows you to build complex software and hardware architectures that are transparent, inspectable, and manipulable in real-time by design.

---

## 🏛️ The Three Pillars of Symphony

Symphony is built upon three distinct but perfectly integrated architectural pillars:

### 1. The Microkernel OS
At its core, Symphony is a simulated **microkernel operating system**. It features an asynchronous message router that manages isolated user-space processes. It comes with a built-in SSH server, a full **VT100 2D Compositor & Window Manager** (giving any running process an independent floating window with Z-indexing, focus routing, and text-cell occlusion culling), and a virtual filesystem. You can SSH into the running kernel and perform "open-heart surgery" on running processes without stopping the system.

### 2. The Universal VM & Native Compiler
Symphony includes a **multi-pass compiler** that translates Go source code into a custom, relocatable intermediate bytecode, executed by a microkernel-style **Virtual Machine**. 

**Compiler Specifications:**
* **Language Support:** Compiles idiomatic Go, including structs (with embedding), methods, closures (with shared free-variable capture), pointers, interfaces, dynamic type assertions & type switches, variadic functions, slices, and maps.
* **Generics:** Full support for Go generics via compile-time type resolution and runtime type erasure—covering generic functions, generic types/structs, and methods on generic types with explicit instantiation.
* **Concurrency & Control Flow:** Full Go concurrency and exception semantics, including `go` routines, buffered and unbuffered channels (`make(chan)`), `<-` send/receive, `close()` (with broadcast wakeup and zero-value draining), multi-way `select` statements (including bare `<-ch` receives and randomized fairness across ready cases), immediately-invoked closures (`defer func() { ... }()`), and `defer` / `panic()` / `recover()` stack unwinding.
* **Memory Layout:** Built-in calculation of memory offsets and fixed sizes for interfaces and dynamic types, closely mirroring Go's internal `iface` implementation.

**VM Specifications:**
* **Cooperative Scheduler & Frame Unwinding:** Implements a lock-free, cooperative multi-core scheduler for goroutines, channel rendezvous, deadlock detection, and pure-dispatch `select` multiplexing (with synchronous sibling wait-queue cleanup on wakeup). Blocking and `panic`/`recover` unwinding are handled entirely via IP and frame manipulation rather than blocking OS-level threads.
* **Self-Describing Bytecode (`BytecodeMeta`):** Every compiled unit embeds a validated metadata section recording the bytecode format version, the target `SequencerId`, and runtime table layout descriptors (such as `select` dispatch offsets)—eliminating hardcoded magic numbers between compiler and VM.
* **Near Zero Branch (NZB) Pattern:** Instruction dispatch is handled via a masked function-pointer array and reverse-operand decoders, eliminating monolithic switch statements and branch prediction penalties.
* **Interchangeable ISA:** The VM validates and instantiates the target sequencer declared in `BytecodeMeta` at load time, allowing the engine to swap instruction sets cleanly—from high-level Go bytecode to low-level CPU execution.

### 3. Topological Hardware Emulation
Hardware is not simulated via high-level traps or software hacks. Symphony models hardware topologically—like a software breadboard. Components (like the VIC-II, SID, PLA, and CPU) are isolated "black boxes" that communicate exclusively through standardized `ISocket` interfaces via electrical signals (e.g., pulling the DMA line low to trigger High-Z states on the bus).
**The admission rule.** Every element added to an emulated chip—type, field, flip-flop, latch, counter, buffer—must correspond to a block or signal that exists in the original hardware. Nothing is added because it is convenient for producing the expected result: correct output must emerge from the replicated structure, never be patched in. An element that does not pass this test is technical debt, documented as such in the chip's README until it is replaced by the real structure. Each chip package keeps a table mapping its components to the hardware blocks they replicate (see `src/hardware/mos6569_vic_rev1/README.md`).

Currently, Symphony implements a full **Commodore 64** (MOS6510), an independent **1541 Floppy Drive** (running as a completely separate parallel computer over a simulated IEC serial bus), and a **Z80 CPU** modeled as a cycle-accurate micro-op chain with full ISA and interrupt support.

---

## 🗺️ Architecture Overview

### The Ecosystem
```mermaid
graph TD
    Client[SSH Client / Terminal] <-->|SSH / VT100| Kernel[Symphony Microkernel]
    
    subgraph Symphony OS
        Kernel -->|Asynchronous Messages| VFS[Virtual File System]
        Kernel -->|Process Isolation| Shell[xshell VT100]
        Kernel -->|Spawns| VM[Universal Virtual Machine]
    end
    
    subgraph VM Execution Engine
        VM -->|Bytecode| Sequencer[Sequencer / Dispatcher]
        Sequencer -->|Execute / Compile| GoApp[Go Script Process]
        Sequencer -->|Interchangeable ISA| Z80[Z80 Emulator Core]
    end
```

### The Topological Component Tree (C64 Example)
```mermaid
graph TD
    Board[c64_board_rev1] --> CPU[CPUSocket]
    Board --> VIC[VICSocket]
    Board --> SID[SIDSocket]
    Board --> PLA[PLASocket]
    Board --> CIA1[CIA1Socket]
    
    CPU -.->|AEC, RDY, BA Pins| PLA
    VIC -.->|DMA Request| CPU
    PLA -.->|Memory Mapping| Board
```

---

## ✨ Key Features

* **Live Introspection (WYSIWYG)**: Connect via SSH to the running kernel and inspect or modify the state of *any* component (CPU registers, variables, audio channels) at runtime using the `xshell`.
* **Snapshot = State + Configuration**: A single snapshot defines the entire hardware topology and its exact runtime state. Build, save, load, and share complex machine setups easily.
* **Cycle-Accurate Timing**: Hardware components (like the VIC-II and SID) respect the strict physical timing constraints of the original silicon.
* **100% Pure Go**: No CGo dependencies, ensuring memory safety, immediate cross-compilation, and high portability.
* **Headless by Default**: Designed to run cleanly on servers without requiring a GPU or Audio interface, making it perfect for automated testing and CI/CD.

---

## 🚀 Getting Started

Symphony requires **Go 1.23+** to build.

### Building from Source
Clone the repository and build the binary:

```bash
git clone https://github.com/markel1974/symphony.git
cd symphony
go build -o symphony main.go
```

### Running Symphony
Run a cartridge-based configuration:
```bash
./symphony -c [path/to/cartridge]
```


Run the default Commodore 64 configuration with an OpenGL renderer:
```bash
./symphony -r gl -m c64
```

Run in completely headless mode (perfect for SSH exploration):
```bash
./symphony -r none -a none -m c64
```

Run the standalone Native Compiler & VM opcode and end-to-end Go test suite (zero CGO / zero graphics required):
```bash
go test ./src/vm/... ./src/compilers/...
```

*(Note: SSH credentials and port configuration are managed via the OS configuration files. Check the `src/kernel` documentation for connection details).*

🚀 Try Symphony Live in Your Browser! 🚀
https://markel1974.itch.io/symphony