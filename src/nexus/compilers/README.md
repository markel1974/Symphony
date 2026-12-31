
# Go-Based Compiler: An Architectural Overview

This document provides a detailed overview of the Go-based compiler designed to translate Go source into bytecode for its companion Virtual Machine. The compiler has a pragmatic design, leveraging the Go ecosystem to create a robust, powerful, and maintainable compilation pipeline.

## Core Architectural Philosophy

The compiler's primary goal is to provide a seamless and efficient bridge between Go source code and the low-level bytecode understood by the VM. Its architecture is built on several key principles:

-   **Pragmatism over Reinvention:** The compiler intelligently reuses existing, high-quality components from the Go toolchain, focusing its efforts on the core logic of compilation rather than on parsing and syntax definition.
-   **Robustness through Structure:** It employs a multi-pass compilation strategy to correctly handle the complexities of a structured programming language, such as forward references and mutual recursion.
-   **Seamless Integration:** The compiler is not a standalone component but a perfectly integrated counterpart to the VM. It "thinks" in the same object model and produces bytecode tailored precisely for the execution engine.

---

## Key Architectural Components

### 1. The Parser: Leveraging the Go Toolchain

Instead of defining a custom language and writing a parser from scratch, the compiler makes a brilliant and pragmatic choice: it uses the official `go/parser` and `go/ast` packages.

-   **Go, Not a Go-Like Language:** The compiler accepts **Go itself**, covering nearly all of the language (see [Language Coverage](#language-coverage)). Any program written for the VM is a valid Go file: it can be edited, analyzed, formatted, and linted by the standard Go tools and IDEs.
-   **Immediate Robustness:** By using Go's own parser, the compiler inherits a production-grade, battle-tested component, eliminating an entire class of potential bugs and development effort.
-   **Developer Familiarity:** Developers write plain Go, significantly lowering the barrier to entry.

### 2. The Compilation Pipeline: A Multi-Pass Strategy

The compiler avoids the limitations of a single-pass approach by orchestrating a sophisticated multi-pass compilation process. This is most evident in the `doFile` function:

1.  **Pass 1: Declaration Separation:** The compiler first traverses the AST to separate function declarations from all other top-level statements (globals, imports).
2.  **Pass 2: Function Pre-definition:** It then processes only the function signatures to create "placeholder" objects in the constants table. This is a **critical step** that reserves a stable, known index for every function before their bodies are compiled.
3.  **Pass 3: Global Compilation:** With function indices locked in, the compiler processes all global variable declarations and other non-function code.
4.  **Pass 4: Function Body Compilation:** Finally, it revisits each function to compile its body. At this stage, it can correctly resolve all symbols—including calls to functions defined later in the file (forward references) or mutual recursion—because all global symbols and function signatures are already known.

This multi-pass architecture is what enables the compiler to correctly handle a structured language.

### 3. The Standard Library (`stdlib`): A Bridge to Go's Power

One of the compiler's most powerful features is its standard library, which exposes the richness of Go's native `stdlib` to the programs running on the VM.

-   **Extensive Functionality:** Programs get native, high-performance modules: `fmt`, `log`, `errors`, `os`, `strings`, `strconv`, `regexp`, `json`, `base64`, `hex`, `math`, `rand`, `time`, and `runtime`.
-   **Modular and Resolvable:** The `Loader` component manages these modules, allowing the compiler to resolve selector expressions like `fmt.Println` into a `OpReferences` instruction that the VM can use to look up the correct function at runtime.

### 4. Symbol and Scope Management

At the core of the compiler is a robust system for managing scopes and symbols (`SymbolTable` and `Scopes`).

-   **Nested Scopes:** The system correctly handles nested scopes, ensuring that variables are resolved to the correct context (global or local).
-   **Correct Closure Implementation:** Crucially, the symbol table correctly identifies "free variables" (variables referenced from an inner function but defined in an outer scope). It compiles them into `OpGetFree`/`OpSetFree` instructions, enabling the VM to implement closures properly.

---

## Language Coverage

The compiler covers nearly all of Go:

-   **Types:** structs with value semantics (assignment, parameters, results, slice/map elements and channel sends copy them; comparison with `==`), embedding with promoted fields and methods, pointers (including `&s.f`), slices, arrays, maps, interfaces with type assertions and type switches, and methods on named types.
-   **Generics:** generic functions (explicit, e.g. `Max[int](a, b)`, or inferred, e.g. `Max(a, b)`) and generic types with methods (`Stack[T]`). Generics are type-erased: a generic function is compiled once and its calls compile like any other call.
-   **Functions:** first-class functions, closures sharing captured variables by reference, method values, multiple return values (also passed on as arguments, `f(g())`), named results (including changes made by deferred calls), and `defer`/`recover`.
-   **Concurrency:** goroutines (`go`), channels, send/receive, and `select`.
-   **Control flow:** `if`, `for` (all forms, including `range`), `switch` (with or without a tag, `fallthrough`), type switches (several types per case, `case nil`, with or without a binding), `break` and `continue` (also labeled), `goto`, with Go block scoping (including `if`/`switch` init statements).

### Not yet supported

The compiler rejects these constructs with a compile error:

-   Variadic parameters in program-defined functions (`func f(xs ...int)`).
-   The address of a slice or array element (`&a[i]`).
-   Conversion to an interface type (`interface{}(x)`); assigning to an interface variable works.
