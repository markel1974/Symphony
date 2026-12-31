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
		// Embedding as in Go: promoted fields (read, write, ++, depth 2, via
		// pointer), promoted methods (call, shadowing, method value, interface),
		// method calls on field chains, interface and func fields in literals.
		{"embedding", `package main

type Base struct {
	id int
}

func (b *Base) Bump() { b.id = b.id + 1 }

func (b *Base) Get() int { return b.id }

func (b *Base) Add(x int, y int) int {
	b.id = b.id + x + y
	return b.id
}

type Mid struct {
	Base
	tag string
}

type Der struct {
	Mid
	name string
}

type Over struct {
	Base
}

func (o *Over) Get() int { return 100 }

type Getter interface {
	Get() int
}

type Holder struct {
	g Getter
	b Base
	f func(int) int
}

func show(g Getter) int { return g.Get() }

func check(ok bool, what string) {
	if !ok {
		panic(what)
	}
}

func main() {
	m := Mid{Base: Base{id: 4}, tag: "t"}
	check(m.id == 4 && m.Base.id == 4, "read")
	m.id = 6
	check(m.Base.id == 6, "write")
	m.id++
	m.id += 2
	check(m.id == 9, "incr")
	m.Bump()
	check(m.Get() == 10, "promoted method")
	check(m.Add(1, 2) == 13, "promoted method args")
	d := Der{Mid: Mid{Base: Base{id: 1}}, name: "d"}
	d.id = 10
	d.Bump()
	check(d.id == 11 && d.Mid.Base.id == 11 && d.Get() == 11, "depth 2")
	o := Over{Base: Base{id: 3}}
	check(o.Get() == 100 && o.Base.Get() == 3, "shadowing")
	check(show(&m) == 13 && show(&o) == 100, "interface")
	f := d.Get
	check(f() == 11, "promoted method value")
	h := Holder{g: &m, b: Base{id: 2}, f: func(x int) int { return x * 3 }}
	h.b.Bump()
	check(h.b.Get() == 3, "method on field chain")
	check(h.g.Get() == 13, "interface field")
	check(h.f(5) == 15, "func field")
	p := &Mid{Base: Base{id: 20}}
	p.id = 21
	p.Bump()
	check(p.id == 22 && p.Get() == 22, "via pointer")
}
`},
		// Calls nested in expressions: the callee frame used to start at the
		// caller's locals, overwriting the operands pending on the stack.
		{"calls inside expressions", `package main

func one() int { return 1 }

func counter() func() int {
	c := 0
	return func() int {
		c = c + 1
		return c
	}
}

func mk() func(int) int { return func(x int) int { return x * 2 } }

func pair() (a, b int) { return 4, 5 }

func main() {
	if one()+one()*2 != 3 {
		panic("arithmetic")
	}
	a := counter()
	b := counter()
	a()
	if a() != 2 || b() != 1 {
		panic("logical")
	}
	fs := []func() int{one}
	if fs[0]() != 1 {
		panic("indexed call")
	}
	g := func() int { return 3 }
	y := g()
	if y != 3 || mk()(5) != 10 {
		panic("call of call")
	}
	p, q := pair()
	if p != 4 || q != 5 {
		panic("named results")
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
