package stub

import (
	"testing"
)

// setupSnippet compiles an in-memory Symphony source file and returns the launcher so
// that its bytecode can be inspected. The source must declare a package and the function
// under test. This mirrors the end-to-end harness but is aimed at codegen inspection.
func setupSnippet(t *testing.T, funcName, source string) *Launcher {
	t.Helper()
	name := "codegen/" + funcName + ".go"
	fi := &FileInfo{Name: name, Data: []byte(source)}
	l := NewLauncher(false)
	if err := l.Setup("native", []*FileInfo{fi}); err != nil {
		t.Fatalf("setup failed for %s: %v", funcName, err)
	}
	return l
}

// opcodeNames returns the ordered list of opcode names emitted for the named function.
func opcodeNames(t *testing.T, l *Launcher, funcName string) []string {
	t.Helper()
	instrs, err := l.Disassembler().FuncInstructions(funcName)
	if err != nil {
		t.Fatalf("disassemble %s: %v", funcName, err)
	}
	names := make([]string, len(instrs))
	for i, in := range instrs {
		names[i] = in.Name()
	}
	return names
}

// TestSwitchCodegen verifies the opcode sequence produced for a switch statement with a
// trailing default clause. This is the direct codegen-level guard against the regression
// where the default clause was never detected: the last case's OpJumpFalsy must target the
// default body (not the end of the switch), and the default body must not be guarded by an
// additional conditional jump.
func TestSwitchCodegen(t *testing.T) {
	const src = `package codegen

func pick(value int) string {
	result := ""
	switch value {
	case 1:
		result = "one"
	case 3:
		result = "three"
	case 5:
		result = "five"
	default:
		result = "other"
	}
	return result
}
`
	l := setupSnippet(t, "pick", src)

	t.Run("opcode_sequence_shape", func(t *testing.T) {
		names := opcodeNames(t, l, "pick")
		// Count the control-flow opcodes that a 3-case switch with default must emit.
		var jumpFalsy, jump, logical int
		for _, n := range names {
			switch n {
			case "OpJumpFalsy":
				jumpFalsy++
			case "OpJump":
				jump++
			case "OpLogical":
				logical++
			}
		}
		// One comparison (OpLogical Eq) and one OpJumpFalsy per non-default case.
		if logical != 3 {
			t.Errorf("expected 3 OpLogical (case comparisons), got %d", logical)
		}
		if jumpFalsy != 3 {
			t.Errorf("expected 3 OpJumpFalsy (one per case), got %d", jumpFalsy)
		}
		// One unconditional OpJump to the end per non-default case; the default body
		// emits none (it falls through to the return).
		if jump != 3 {
			t.Errorf("expected 3 OpJump (one per case body), got %d", jump)
		}
	})

	t.Run("default_clause_is_target_of_last_case_jump", func(t *testing.T) {
		instrs, err := l.Disassembler().FuncInstructions("pick")
		if err != nil {
			t.Fatalf("disassemble pick: %v", err)
		}
		// Collect all JumpFalsy targets in order.
		var targets []int
		for _, in := range instrs {
			if in.Name() == "OpJumpFalsy" {
				if len(in.Operands()) != 1 {
					t.Fatalf("OpJumpFalsy has %d operands, want 1", len(in.Operands()))
				}
				targets = append(targets, in.Operands()[0])
			}
		}
		if len(targets) != 3 {
			t.Fatalf("expected 3 OpJumpFalsy targets, got %d", len(targets))
		}
		// Targets must be strictly increasing (cases are laid out in source order).
		for i := 1; i < len(targets); i++ {
			if targets[i] <= targets[i-1] {
				t.Errorf("case jump targets not increasing: %v", targets)
				break
			}
		}
		// The default body follows the last case. The last case's OpJumpFalsy must point
		// to the default body, which starts strictly after the third case body and before
		// the final unconditional jump target (end of switch).
		lastCaseTarget := targets[len(targets)-1]
		// Find the end-of-switch target: every OpJump should share the same target.
		var endTarget int
		foundEnd := false
		for _, in := range instrs {
			if in.Name() == "OpJump" {
				endTarget = in.Operands()[0]
				foundEnd = true
				break
			}
		}
		if !foundEnd {
			t.Fatal("no OpJump (end-of-switch) found")
		}
		if !(lastCaseTarget < endTarget) {
			t.Errorf("last case's OpJumpFalsy target %d should be before end-of-switch %d "+
				"(default body must be reachable, not skipped)", lastCaseTarget, endTarget)
		}
	})
}