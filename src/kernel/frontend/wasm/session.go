package wasm

import (
	"io"
	"strings"
	"sync"

	"github.com/markel1974/symphony/src/kernel/interfaces"
)

// Session bridges an asynchronous byte-stream terminal transport (such as a browser
// WebAssembly VT100 console) with the Symphony kernel's io.Reader / io.Writer drivers.
type Session struct {
	mu      sync.Mutex
	inCh    chan []byte
	readBuf []byte
	onWrite func([]byte)
	onClose func()
	closed  bool
}

// NewSession creates a new terminal I/O session backed by a buffered input channel
// and non-blocking output/close callbacks.
func NewSession(onWrite func([]byte), onClose func()) *Session {
	return &Session{
		inCh:    make(chan []byte, 256),
		onWrite: onWrite,
		onClose: onClose,
	}
}

// PushInput queues raw terminal input bytes (UTF-8 characters and VT100 escape sequences)
// for consumption by the kernel's KeyboardTerminal reader goroutine.
func (s *Session) PushInput(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	chunk := make([]byte, len(data))
	copy(chunk, data)

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return io.ErrClosedPipe
	}
	select {
	case s.inCh <- chunk:
		s.mu.Unlock()
		return nil
	default:
		s.mu.Unlock()
		return nil
	}
}

// Read satisfies io.Reader, blocking cooperatively until terminal input arrives or the session closes.
func (s *Session) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if len(s.readBuf) > 0 {
		n := copy(p, s.readBuf)
		s.readBuf = s.readBuf[n:]
		return n, nil
	}
	chunk, ok := <-s.inCh
	if !ok {
		return 0, io.EOF
	}
	n := copy(p, chunk)
	if n < len(chunk) {
		s.readBuf = append(s.readBuf[:0], chunk[n:]...)
	}
	return n, nil
}

// Write satisfies io.Writer, forwarding raw VT100 output bytes to the attached frontend callback.
func (s *Session) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mu.Lock()
	closed := s.closed
	onWrite := s.onWrite
	s.mu.Unlock()

	if closed {
		return 0, io.ErrClosedPipe
	}
	if onWrite != nil {
		out := make([]byte, len(p))
		copy(out, p)
		onWrite(out)
	}
	return len(p), nil
}

// Close terminates the session idempotently, unblocking any pending Read with io.EOF.
func (s *Session) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	close(s.inCh)
	onClose := s.onClose
	s.mu.Unlock()

	if onClose != nil {
		onClose()
	}
	return nil
}

// IsClosed reports whether the session has been closed.
func (s *Session) IsClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// AuthenticateSession runs an optional in-band VT100 login/password prompt against auth.
// If auth is nil, authentication succeeds immediately.
func AuthenticateSession(rw io.ReadWriter, auth interfaces.IAuthenticator, maxRetries int) bool {
	if auth == nil {
		return true
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}
	for attempt := 0; attempt < maxRetries; attempt++ {
		if _, err := rw.Write([]byte("login: ")); err != nil {
			return false
		}
		user, err := readLineVT100(rw, true)
		if err != nil {
			return false
		}
		if _, err := rw.Write([]byte("Password: ")); err != nil {
			return false
		}
		pass, err := readLineVT100(rw, false)
		if err != nil {
			return false
		}
		if auth.Authenticate(strings.TrimSpace(user), pass) {
			_, _ = rw.Write([]byte("\r\n"))
			return true
		}
		_, _ = rw.Write([]byte("\r\nAccess denied\r\n"))
	}
	return false
}

func readLineVT100(rw io.ReadWriter, echo bool) (string, error) {
	var line []byte
	var buf [64]byte
	inEsc := false
	inCSI := false

	for {
		n, err := rw.Read(buf[:])
		if n > 0 {
			for i := 0; i < n; i++ {
				b := buf[i]
				if inEsc {
					inEsc = false
					if b == '[' {
						inCSI = true
					}
					continue
				}
				if inCSI {
					if b >= 0x40 && b <= 0x7E {
						inCSI = false
					}
					continue
				}
				switch b {
				case 27:
					inEsc = true
				case '\r', '\n':
					_, _ = rw.Write([]byte("\r\n"))
					return string(line), nil
				case 3, 4:
					return "", io.EOF
				case 8, 127:
					if len(line) > 0 {
						// Pop one UTF-8 rune from line.
						for len(line) > 0 {
							last := line[len(line)-1]
							line = line[:len(line)-1]
							if (last & 0xC0) != 0x80 {
								break
							}
						}
						if echo {
							_, _ = rw.Write([]byte("\b \b"))
						}
					}
				default:
					if b >= 32 {
						line = append(line, b)
						if echo {
							_, _ = rw.Write([]byte{b})
						}
					}
				}
			}
		}
		if err != nil {
			return "", err
		}
	}
}
