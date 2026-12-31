package stub

import "testing"

// runProgram compiles and runs src (package main, entry main) through the
// native compiler and VM. The programs panic on a wrong result, so a nil
// error means the construct compiled and behaved as in Go.
func runProgram(t *testing.T, src string) {
	t.Helper()
	fi := &FileInfo{Name: "program.go", Data: []byte(src)}
	l := NewLauncher(false)
	if err := l.Setup("native", []*FileInfo{fi}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if _, err := l.Exec("main", nil); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
}

// TestClosureRegressions covers constructs that compiled but misbehaved at
// run time (free variables of closures, method values, promoted fields),
// plus the neighbouring cases that already worked, as a guard.
func TestClosureRegressions(t *testing.T) {
	cases := []struct{ name, src string }{
		// Guards: already working.
		{"closure one level", `package main

func main() {
	n := 1
	f := func() { n = n + 1 }
	f()
	if n != 2 {
		panic("closure did not update n")
	}
}
`},
		{"goroutine closure with argument", `package main

func main() {
	a := make(chan int)
	go func(c chan int) { c <- 5 }(a)
	if <-a != 5 {
		panic("wrong value")
	}
}
`},
		// 1. A goroutine started on a closure capturing an outer variable.
		{"goroutine closure capture", `package main

func main() {
	a := make(chan int)
	go func() { a <- 5 }()
	if <-a != 5 {
		panic("wrong value")
	}
}
`},
		// 2. A closure nested two levels assigning an outer variable.
		{"nested closure assign", `package main

func main() {
	out := 0
	func() {
		func() { out = out + 1 }()
	}()
	if out != 1 {
		panic("nested closure did not update out")
	}
}
`},
		// 3. A closure assigning a field through a captured pointer.
		{"closure field assign via captured pointer", `package main

type C struct {
	n int
}

func main() {
	c := &C{}
	f := func() { c.n = 7 }
	f()
	if c.n != 7 {
		panic("closure did not update c.n")
	}
}
`},
		// 4. A method value must keep its receiver.
		{"method value", `package main

type C struct {
	n int
}

func (c *C) Inc() { c.n = c.n + 1 }

func main() {
	c := &C{}
	f := c.Inc
	f()
	f()
	if c.n != 2 {
		panic("method value did not update the receiver")
	}
}
`},
		// A captured variable written inside a closure returned by its
		// creator (OpFreeSet used to pop the value twice and underflow the
		// closure frame into the caller's locals).
		{"counter factory", `package main

func counter() func() int {
	c := 0
	return func() int {
		c = c + 1
		return c
	}
}

func main() {
	a := counter()
	b := counter()
	a()
	a()
	b()
	if a() != 3 {
		panic("wrong count a")
	}
	if b() != 2 {
		panic("wrong count b")
	}
}
`},
		{"captured parameter", `package main

func mk(n int) func() int {
	return func() int {
		n = n + 10
		return n
	}
}

func main() {
	f := mk(1)
	f()
	if f() != 21 {
		panic("captured parameter not shared")
	}
}
`},
		{"goroutines share counter", `package main

func main() {
	n := 0
	done := make(chan int)
	for i := 0; i < 10; i++ {
		go func() {
			n = n + 1
			done <- 1
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
	if n != 10 {
		panic("lost updates")
	}
}
`},
		{"pointer to local", `package main

func set(p *int) { *p = 4 }

func main() {
	x := 1
	p := &x
	x = 7
	if *p != 7 {
		panic("pointer missed later write")
	}
	set(&x)
	if x != 4 {
		panic("write through pointer lost")
	}
	y := 2
	p = &y
	*p = 9
	if x != 4 || y != 9 {
		panic("pointer rebinding")
	}
}
`},
		{"method value as argument", `package main

type C struct {
	n int
}

func (c *C) Inc() { c.n = c.n + 1 }

func (c *C) Add(x int, y int) int {
	c.n = c.n + x + y
	return c.n
}

func twice(f func()) {
	f()
	f()
}

func main() {
	c := &C{}
	twice(c.Inc)
	add := c.Add
	add(1, 2)
	if add(3, 4) != 12 {
		panic("method value result")
	}
	if c.n != 12 {
		panic("method value receiver")
	}
}
`},
		// 5. A field promoted from an embedded struct.
		{"promoted field access", `package main

type Base struct {
	id int
}

type Der struct {
	Base
	name string
}

func main() {
	d := Der{Base: Base{id: 4}}
	if d.id != 4 {
		panic("wrong promoted field")
	}
}
`},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			runProgram(t, c.src)
		})
	}
}
