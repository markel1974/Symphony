package wasm

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/markel1974/symphony/src/kernel/adaptiveticker"
	"github.com/markel1974/symphony/src/kernel/core"
	"github.com/markel1974/symphony/src/kernel/frontend/authenticator"
	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
	"github.com/markel1974/symphony/src/kernel/terminal"
)

func TestSessionReadWriteAndClose(t *testing.T) {
	var mu sync.Mutex
	var out bytes.Buffer
	closedCalled := false

	sess := NewSession(
		func(data []byte) {
			mu.Lock()
			out.Write(data)
			mu.Unlock()
		},
		func() {
			mu.Lock()
			closedCalled = true
			mu.Unlock()
		},
	)

	if err := sess.PushInput([]byte("hello world")); err != nil {
		t.Fatalf("PushInput failed: %v", err)
	}

	// Partial reads should preserve remaining bytes in readBuf.
	small := make([]byte, 5)
	n, err := sess.Read(small)
	if err != nil || string(small[:n]) != "hello" {
		t.Fatalf("expected 'hello', got %q (err=%v)", string(small[:n]), err)
	}
	rest := make([]byte, 16)
	n, err = sess.Read(rest)
	if err != nil || string(rest[:n]) != " world" {
		t.Fatalf("expected ' world', got %q (err=%v)", string(rest[:n]), err)
	}

	if _, err := sess.Write([]byte("\x1b[32mok\x1b[0m")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	mu.Lock()
	gotOut := out.String()
	mu.Unlock()
	if gotOut != "\x1b[32mok\x1b[0m" {
		t.Fatalf("unexpected output: %q", gotOut)
	}

	if err := sess.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	mu.Lock()
	wasClosed := closedCalled
	mu.Unlock()
	if !wasClosed {
		t.Fatalf("expected onClose callback to be invoked")
	}

	_, err = sess.Read(rest)
	if err == nil {
		t.Fatalf("expected EOF after Close")
	}
}

func TestAuthenticateSession(t *testing.T) {
	auth := authenticator.NewSimpleAuthenticator()
	if err := auth.Setup("u", "p"); err != nil {
		t.Fatalf("auth setup failed: %v", err)
	}

	var mu sync.Mutex
	var out bytes.Buffer
	sess := NewSession(func(data []byte) {
		mu.Lock()
		out.Write(data)
		mu.Unlock()
	}, nil)

	// Send typo + backspace ("ux\bu\r") and password ("p\r").
	_ = sess.PushInput([]byte("ux\x7fu\rp\r"))
	if !AuthenticateSession(sess, auth, 3) {
		t.Fatalf("expected AuthenticateSession to succeed")
	}

	mu.Lock()
	transcript := out.String()
	mu.Unlock()
	if !strings.Contains(transcript, "login: ") || !strings.Contains(transcript, "Password: ") {
		t.Fatalf("expected login and password prompts, got %q", transcript)
	}
	if strings.Contains(transcript, "Password: p") {
		t.Fatalf("password must not be echoed in transcript: %q", transcript)
	}
}

func TestSessionDrivesFullVT100KernelContext(t *testing.T) {
	ticker := adaptiveticker.NewAdaptiveTicker()
	defer ticker.Quit()

	var mu sync.Mutex
	var out bytes.Buffer
	sess := NewSession(func(data []byte) {
		mu.Lock()
		out.Write(data)
		mu.Unlock()
	}, nil)

	bin := process.NewCommand("bin", interfaces.CommandTypeDirectory, nil, false, func(proc interfaces.IUserProcess, args []string) error {
		return nil
	})
	ping := process.NewCommand("ping_wasm_test", interfaces.CommandTypeFile, nil, false, func(proc interfaces.IUserProcess, args []string) error {
		proc.Write("PONG_FROM_WASM_KERNEL", true)
		return nil
	})
	_ = bin.AddCommand(ping)

	ctx := core.NewContext(ticker, sess, sess, nil, bin, " % ", false)
	factory := terminal.NewEquipmentFactory()
	term := factory.Create("VT100", -1)
	if err := ctx.Setup(term); err != nil {
		t.Fatalf("ctx.Setup failed: %v", err)
	}
	ctx.SetScreenSize(100, 30)

	done := make(chan struct{})
	go func() {
		ctx.Exec()
		close(done)
	}()

	waitForOutput := func(substr string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			s := out.String()
			mu.Unlock()
			if strings.Contains(s, substr) {
				return
			}
			time.Sleep(15 * time.Millisecond)
		}
		mu.Lock()
		s := out.String()
		mu.Unlock()
		t.Fatalf("timed out waiting for %q in VT100 output; got:\n%q", substr, s)
	}

	waitForOutput("Admin Console Ready")
	_ = sess.PushInput([]byte("cd bin\r"))
	waitForOutput("/bin % ")
	_ = sess.PushInput([]byte("ping_wasm_test\r"))
	waitForOutput("PONG_FROM_WASM_KERNEL")
	_ = sess.PushInput([]byte("exit\r"))

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		_ = sess.Close()
		t.Fatalf("kernel context did not exit after 'exit' command")
	}
}
