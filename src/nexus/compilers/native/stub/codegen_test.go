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
// trailing default clause. The switch compiles in two phases: a dispatch (one comparison,
// OpJumpFalsy and OpJump to the body per case expression, then an OpJump taken when nothing
// matches) followed by the clause bodies in source order, each but the last ending with an
// OpJump to the end (bodies are consecutive so that fallthrough runs into the next one).
// This guards against the regression where the default clause was never reached.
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
		// One comparison (OpLogical Eq) and one OpJumpFalsy per case expression.
		if logical != 3 {
			t.Errorf("expected 3 OpLogical (case comparisons), got %d", logical)
		}
		if jumpFalsy != 3 {
			t.Errorf("expected 3 OpJumpFalsy (one per case), got %d", jumpFalsy)
		}
		// 3 jumps to the case bodies, 1 to default when nothing matches, and 3 jumps to
		// the end (after every body but the last, default).
		if jump != 7 {
			t.Errorf("expected 7 OpJump, got %d", jump)
		}
	})

	t.Run("default_clause_is_target_of_no_match_jump", func(t *testing.T) {
		instrs, err := l.Disassembler().FuncInstructions("pick")
		if err != nil {
			t.Fatalf("disassemble pick: %v", err)
		}
		at := map[int]int{} // instruction start -> index
		for i, in := range instrs {
			at[in.Start()] = i
		}
		// Each OpJumpFalsy skips the following jump to its case body.
		var bodies []int
		lastFalsy := -1
		for i, in := range instrs {
			if in.Name() != "OpJumpFalsy" {
				continue
			}
			if i+1 >= len(instrs) || instrs[i+1].Name() != "OpJump" {
				t.Fatalf("OpJumpFalsy at %d not followed by the jump to its body", in.Start())
			}
			bodies = append(bodies, instrs[i+1].Operands()[0])
			lastFalsy = i
		}
		if len(bodies) != 3 {
			t.Fatalf("expected 3 case bodies, got %d", len(bodies))
		}
		for i := 1; i < len(bodies); i++ {
			if bodies[i] <= bodies[i-1] {
				t.Errorf("case bodies not laid out in source order: %v", bodies)
			}
		}
		// The last case's OpJumpFalsy lands on the no-match jump, which must lead to the
		// default body: after the other bodies, not the end of the switch.
		idx, ok := at[instrs[lastFalsy].Operands()[0]]
		if !ok || instrs[idx].Name() != "OpJump" {
			t.Fatal("last case's OpJumpFalsy does not land on the no-match jump")
		}
		defaultBody := instrs[idx].Operands()[0]
		if defaultBody <= bodies[len(bodies)-1] {
			t.Errorf("default body %d should follow the last case body %d", defaultBody, bodies[len(bodies)-1])
		}
		endJump := at[defaultBody] - 1 // the end jump of the body before default
		if instrs[endJump].Name() != "OpJump" || instrs[endJump].Operands()[0] <= defaultBody {
			t.Errorf("the body before default must jump past it to the end of the switch")
		}
	})
}
