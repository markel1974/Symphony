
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

-   **Types:** structs with value semantics (assignment, parameters, results, slice/map elements and channel sends copy them; comparison with `==`), embedding with promoted fields and methods, pointers (including `&s.f`, `&a[i]` and `&g` on globals), fixed-size arrays with value semantics (`[N]T`, `[...]T{}`, keyed literals, comparison), slices sharing their backing array (`s[a:b]`, `s[a:b:c]`, `cap`, `append` writing into it while it has room), maps (comma-ok lookup `v, ok := m[k]`, zero value for missing keys), zero values for every declared type, interfaces with type assertions, type switches and conversions (`interface{}(x)`, `any(x)`, `Stringer(v)`), and methods on named types: structs, named non-struct types (`type Color int`, `type L []int` with pointer methods such as `func (l *L) Add(v int)`, `type H func(int) int`) and types defined from a struct type (`type B A`), with conversions (`Color(2)`, `A(b)`).
-   **Numeric types:** every integer type has its width and signedness (`uint8(255) + 1` is `0`, `int8(127) + 1` is `-128`; `uint64` division, remainder, shifts, comparisons and printing are unsigned) and `float32` values are rounded to float32. Integer constants take the type they are assigned to, as in Go: `var f float64 = 1`, `f = 2`, a `float64` parameter or result, a field, an element of a literal, of `append` or of an index assignment (`fs[i] = 1`). Type assertions and type switches tell the numeric types apart (`x.(uint8)`, `case float32:`).
-   **Constants:** evaluated at compile time as in Go: `iota` (also in expressions, `1 << (10 * iota)`), the implicit repetition of the previous expression and type in a group, typed constants (`Red Color = iota`), arithmetic, shifts, comparisons, conversions and `len` of a constant string. Package variables are initialized in dependency order (`var a = b + 1` before `var b = 2` initializes `b` first, also through the functions an initializer calls).
-   **Generics:** generic functions (explicit, e.g. `Max[int](a, b)`, or inferred, e.g. `Max(a, b)`) and generic types with methods (`Stack[T]`). Generics are type-erased: a generic function is compiled once and its calls compile like any other call.
-   **Functions:** first-class functions, closures sharing captured variables by reference, method values, variadic parameters (`func f(xs ...int)`, called as `f(1, 2)` or `f(s...)`), multiple return values (also passed on as arguments, `f(g())`), named results (including changes made by deferred calls), and `defer` (arguments evaluated at the `defer` statement)/`recover`.
-   **Concurrency:** goroutines (`go`), channels, send/receive, and `select`.
-   **Control flow:** `if`, `for` (all forms, including `range`), `switch` (with or without a tag, `fallthrough`), type switches (several types per case, `case nil`, with or without a binding), `break` and `continue` (also labeled), `goto`, with Go block scoping (including `if`/`switch` init statements).

### Differences from Go

Measured against Go 1.27 with a set of small programs, each one feature. These
compile and run but behave differently, or are rejected:

-   **Numeric types.** An integer constant keeps the `int` type where the compiler cannot tell the type it is assigned to: a channel send, a variadic argument of a sized type, a variable of a type parameter, a variable defined from an expression of unknown type (`x := g()` with `g` a function value, then `x = 1`). Constant overflow is not reported (`uint8(300)` is accepted and wraps). A named numeric type is its underlying type at run time (`case Color:` in a type switch does not match a `Color`), and `%T` prints `int64` for an `int` and for the named types based on it.
-   **Runtime panics.** Integer division by zero, an index or slice bound out of range and a write to a nil map stop the program instead of raising a panic that `recover` can catch; reading a field through a nil pointer yields `nil`.
-   **`fmt`.** A struct prints as `map[X:1 S:a]` (and lists its methods) instead of `{1 a}`; `%+v` and `&{...}` are not reproduced; `String()` and `Error()` methods are not called by `fmt`.
-   **Strings.** `[]byte(s)` and `[]rune(s)` are `nil`; `range` over a string yields the index of each rune instead of its byte offset.
-   **Go 1.22 and later.** A `for` loop variable is shared by all iterations (closures see its last value); `range` over an integer and over a function (iterators) are not supported.
-   **Builtins.** `new`, `clear`, `min`, `max`, `complex`, `real` and `imag` are not supported.
-   **Types.** Anonymous struct types (`struct{ X int }{1}`), method expressions (`T.M`), interfaces embedding interfaces, a conversion to a struct type used as a method receiver (`B(a).M()`). An interface holding a nil pointer compares equal to `nil`. In a generic function a variable of a type parameter (`var s T`) has no zero value.
-   **Channels.** The comma-ok receive `v, ok := <-c`.
-   **Methods of standard library types.** `strings.Builder`, `sync.WaitGroup`, `sync.Mutex`, `time.Duration` methods cannot be called.
-   **Standard library.** `sort`, `strings.Join`, `strings.Split`, `strings.Fields`, `errors.Is`, `errors.Unwrap`, `math.MaxInt64` and `strconv.FormatInt` are missing; `strconv.Atoi` returns its two results in reverse order.
