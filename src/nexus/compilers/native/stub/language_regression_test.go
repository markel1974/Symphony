package stub

import "testing"

// TestLanguageRegressions covers Go semantics the compiler used to get wrong
// silently (no compile error, wrong result). Each program panics on a mismatch.
func TestLanguageRegressions(t *testing.T) {
	cases := []struct{ name, src string }{
		{"struct value semantics", `package main

type Base struct {
	id   int
	tags []string
}

type Der struct {
	Base
	name string
}

type P struct{ v int }

func (p P) Set(v int) int {
	p.v = v
	return p.v
}

func mod(b Base) int {
	b.id = 99
	return b.id
}

func get(d *Der) Base { return d.Base }

func check(ok bool, what string) {
	if !ok {
		panic(what)
	}
}

func main() {
	d := Der{Base: Base{id: 1, tags: []string{"a"}}, name: "d"}
	x := d.Base
	x.id = 9
	x.tags[0] = "shared"
	check(d.id == 1 && x.id == 9, "assignment copies")
	check(d.tags[0] == "shared", "slices stay shared")
	var z = x
	z.id = 11
	check(x.id == 9, "var copies")
	d2 := d
	d2.id = 50
	check(d.id == 1 && d2.id == 50, "nested struct copied")
	check(mod(d.Base) == 99 && d.id == 1, "parameter by value")
	g := get(&d)
	g.id = 77
	check(d.id == 1, "return by value")
	p := P{v: 1}
	check(p.Set(5) == 5 && p.v == 1, "value receiver")
	bs := []Base{x}
	bs[0].id = 123
	check(x.id == 9, "slice literal copies")
	bs = append(bs, z)
	bs[1].id = 321
	check(z.id == 11, "append copies")
	for _, b := range bs {
		b.id = 0
	}
	check(bs[0].id == 123, "range variable is a copy")
	m := map[string]Base{"k": z}
	z.id = 1000
	check(m["k"].id == 11, "map literal copies")
	ch := make(chan Base, 1)
	ch <- z
	z.id = 2000
	r := <-ch
	check(r.id == 1000, "send copies")
	pp := &d
	pp.id = 5
	check(d.id == 5, "pointer shares")
	c := d.Base
	check(c == d.Base, "struct equality")
	c.id = 6
	check(c != d.Base, "struct inequality")
}
`},
		{"field address", `package main

type Base struct{ id int }

type Der struct {
	Base
	name string
}

func set(p *int, v int) { *p = v }

func main() {
	d := Der{Base: Base{id: 1}}
	ip := &d.id
	*ip = 42
	if d.id != 42 {
		panic("write through field pointer")
	}
	d.id = 43
	if *ip != 43 {
		panic("field write seen through pointer")
	}
	set(&d.Base.id, 44)
	np := &d.name
	*np = "zz"
	bp := &d.Base
	bp.id = 45
	if d.id != 45 || d.name != "zz" {
		panic("field pointers")
	}
	cp := d
	cp.id = 46
	if d.id != 45 || *ip != 45 {
		panic("copy after taking a field address")
	}
}
`},
		{"named results", `package main

import "errors"

func f() (r int) {
	r = 3
	return
}

func two() (a, b int) {
	a = 1
	b = 2
	return b, a
}

func zero() (n int, s string, err error) {
	return
}

func deferSet() (n int) {
	defer func() { n = n * 10 }()
	n = 4
	return n + 1
}

func safeDiv(a int, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("recovered")
		}
	}()
	if b == 0 {
		panic("division by zero")
	}
	q = a / b
	return
}

func shadow() (err error) {
	if err := errors.New("inner"); err != nil {
		return err
	}
	return nil
}

func main() {
	if f() != 3 {
		panic("bare return")
	}
	a, b := two()
	if a != 2 || b != 1 {
		panic("explicit return")
	}
	n, s, err := zero()
	if n != 0 || s != "" || err != nil {
		panic("zero values")
	}
	if deferSet() != 50 {
		panic("deferred call sets the result")
	}
	if q, err := safeDiv(7, 2); q != 3 || err != nil {
		panic("no panic")
	}
	if _, err := safeDiv(1, 0); err == nil {
		panic("recover sets err")
	}
	if shadow() == nil {
		panic("return of a shadowing variable")
	}
}
`},
		{"scopes and statements", `package main

var count = 10

func f() (int, error) { return 5, nil }

func two() (int, int) { return 2, 1 }

func sum(a int, b int) int { return a*10 + b }

type T struct{ n int }

func main() {
	x := 1
	if true {
		x := 2
		_ = x
	}
	for i := 0; i < 2; i++ {
		x := 3
		_ = x
	}
	{
		x := 4
		x++
	}
	if x != 1 {
		panic("block scoping")
	}
	hit := false
	if v, err := f(); err == nil && v == 5 {
		hit = true
	}
	if !hit {
		panic("if init")
	}
	switch y := 5; y {
	case 5:
		z := 1
		_ = z
	default:
		panic("switch init")
	}
	count := 3
	if count != 3 {
		panic("local hides global")
	}
	p, q := 1, 2
	p, q = q, p
	if p != 2 || q != 1 {
		panic("parallel assignment")
	}
	if sum(two()) != 21 {
		panic("multi-value call as arguments")
	}
	var n int
	var s string
	if n != 0 || s != "" {
		panic("var zero values")
	}
	ts := []T{{n: 1}, {n: 2}}
	tp := []*T{{n: 3}}
	if ts[1].n != 2 || tp[0].n != 3 {
		panic("elided literal types")
	}
	var ps []*T
	for i := 0; i < 3; i++ {
		ps = append(ps, &T{n: i})
	}
	if len(ps) != 3 || ps[2].n != 2 {
		panic("append of &T{}")
	}
	total := 0
	for _, v := range []int{1, 2, 3} {
		total += v
	}
	if total != 6 {
		panic("range over a literal")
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
