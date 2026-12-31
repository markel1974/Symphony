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
		{"switch, labels, goto, fallthrough", `package main

func main() {
	x := 5
	r := ""
	switch {
	case x > 3:
		r = "big"
	default:
		r = "small"
	}
	if r != "big" {
		panic("switch without tag")
	}
	r = ""
	switch x {
	case 1, 2:
		r += "a"
	case 5:
		r += "b"
		fallthrough
	case 6:
		r += "c"
		fallthrough
	default:
		r += "d"
	case 7:
		r += "e"
	}
	if r != "bcd" {
		panic("fallthrough: " + r)
	}
	switch x {
	default:
		r = "default"
	case 5:
		r = "five"
	}
	if r != "five" {
		panic("default listed first")
	}
	pairs := 0
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 2 {
				continue outer
			}
			if i == 2 {
				break outer
			}
			pairs++
		}
	}
	if pairs != 4 {
		panic("labeled break/continue")
	}
	n := 0
again:
	if n < 3 {
		n++
		goto again
	}
	goto skip
	n = 100
skip:
	if n != 3 {
		panic("goto")
	}
	k := 0
L:
	for {
		switch {
		case k > 2:
			break L
		}
		k++
	}
	if k != 3 {
		panic("break out of a loop from a switch")
	}
	sum := 0
R:
	for _, v := range []int{1, 2, 3, 4} {
		switch v {
		case 2:
			continue R
		case 4:
			break R
		}
		sum += v
	}
	if sum != 4 {
		panic("labeled range")
	}
	ch := make(chan int, 1)
	ch <- 1
	got := 0
S:
	for {
		select {
		case v := <-ch:
			got += v
		default:
			break S
		}
	}
	if got != 1 {
		panic("break out of a loop from a select")
	}
}
`},
		{"type switch", `package main

type S struct{ n int }

func kind(v interface{}) string {
	switch x := v.(type) {
	case int:
		if x > 10 {
			return "big int"
		}
		return "int"
	case string:
		return "string " + x
	case S:
		if x.n == 2 {
			return "S2"
		}
		return "S"
	default:
		return "other"
	}
}

func kind2(v interface{}) string {
	r := ""
	switch v.(type) {
	case int, string:
		r = "int|string"
	case nil:
		r = "nil"
	default:
		r = "other"
	}
	return r
}

func main() {
	if kind(3) != "int" || kind(30) != "big int" || kind("a") != "string a" || kind(S{n: 2}) != "S2" || kind(1.5) != "other" {
		panic("type switch with binding")
	}
	if kind2(1) != "int|string" || kind2("s") != "int|string" || kind2(nil) != "nil" || kind2(2.5) != "other" {
		panic("type switch without binding")
	}
	seen := 0
	for i := 0; i < 4; i++ {
		var e interface{} = i
		switch t := e.(type) {
		case int:
			if t == 1 {
				continue
			}
			if t == 3 {
				break
			}
			seen += 10 + t
		}
	}
	if seen != 22 {
		panic("break/continue inside a type switch")
	}
}
`},
		{"variadic functions", `package main

import "fmt"

type Acc struct{ total int }

func (a *Acc) Add(xs ...int) {
	for _, x := range xs {
		a.total += x
	}
}

type Adder interface {
	Add(xs ...int)
}

func sum(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func count(prefix string, xs ...interface{}) int { return len(xs) }

func set0(xs ...int) { xs[0] = 99 }

func logf(format string, args ...interface{}) string { return fmt.Sprintf(format, args...) }

func main() {
	if sum() != 0 || sum(1) != 1 || sum(1, 2, 3) != 6 {
		panic("variadic arguments")
	}
	s := []int{4, 5, 6}
	if sum(s...) != 15 || sum(s[1:]...) != 11 {
		panic("spread")
	}
	if count("p") != 0 || count("p", 1, "a", 2.5) != 3 {
		panic("fixed and variadic parameters")
	}
	set0(s...)
	if s[0] != 99 {
		panic("spread shares the slice")
	}
	a := &Acc{}
	a.Add(1, 2)
	a.Add()
	a.Add(s...)
	var ad Adder = a
	ad.Add(10, 20)
	if a.total != 143 {
		panic("variadic methods")
	}
	f := sum
	g := func(xs ...int) int { return len(xs) }
	if f(1, 1) != 2 || g() != 0 || g(1, 2) != 2 {
		panic("variadic function values")
	}
	if logf("%d-%s", 3, "z") != "3-z" || logf("plain") != "plain" {
		panic("spread to a package function")
	}
	done := make(chan int)
	go func(xs ...int) { done <- sum(xs...) }(5, 5)
	if <-done != 10 {
		panic("variadic goroutine")
	}
}
`},
		{"interface conversions", `package main

type Stringer interface{ String() string }

type T struct{ n int }

func (t T) String() string {
	if t.n == 4 {
		return "T4"
	}
	return "T"
}

func describe(v interface{}) string {
	switch x := v.(type) {
	case int:
		if x == 5 {
			return "int5"
		}
		return "int"
	case string:
		return "string " + x
	}
	return "other"
}

func main() {
	e := interface{}(5)
	if describe(e) != "int5" || describe(interface{}("q")) != "string q" || describe(any(1.5)) != "other" {
		panic("conversion to the empty interface")
	}
	var x interface{} = interface{}(3)
	if n, ok := x.(int); !ok || n != 3 {
		panic("assertion after a conversion")
	}
	st := Stringer(T{n: 4})
	if st.String() != "T4" {
		panic("conversion to an interface with methods")
	}
}
`},
		{"defer arguments, assignment operators, calls", `package main

import "fmt"

type A struct{ t int }

var log string

func show(tag string, v int) { log += fmt.Sprint(tag, v, ";") }

func deferred() {
	x := 1
	defer show("x", x)
	s := []int{1, 2}
	defer show("len", len(s))
	x = 2
	s = append(s, 3)
}

func set0(xs []int) { xs[0] = 99 }

func j(sep string, n int) string { return sep + "x" }

func main() {
	deferred()
	if log != "len2;x1;" {
		panic("deferred arguments are evaluated at the defer statement: " + log)
	}
	t := 0
	a := &A{}
	b := A{}
	s := []int{0, 0}
	m := map[string]int{"k": 1}
	y := 0
	p := &y
	for i := 0; i < 100000; i++ {
		t += i
		a.t += 1
		b.t -= 1
		s[1] += 2
		*p += 3
		t++
		s[0]++
	}
	m["k"] *= 5
	if t != 4999950000+100000 || a.t != 100000 || b.t != -100000 || s[1] != 200000 || s[0] != 100000 || y != 300000 || m["k"] != 5 {
		panic("assignment operators")
	}
	v := []int{4, 5}
	set0(v)
	if v[0] != 99 {
		panic("element stored by a callee")
	}
	if fmt.Sprint(j("+", 1), "|"+j(",", 2)) != "+x|,x" {
		panic("results of two calls in one expression")
	}
}
`},
		{"arrays", `package main

import "fmt"

const N = 3

type P struct{ x, y int }

type Grid struct {
	cells [2][2]int
	name  string
}

type Vec [3]float64

func sum(a [N]int) int {
	a[0] = 100 // a copy
	t := 0
	for _, v := range a {
		t += v
	}
	return t
}

func main() {
	var a [3]int
	a[1] = 4
	if len(a) != 3 || cap(a) != 3 || fmt.Sprint(a) != "[0 4 0]" {
		panic("zero array")
	}
	b := a
	b[0] = 9
	if a[0] != 0 || a == b || !(a != b) {
		panic("arrays are values")
	}
	c := [N]int{1, 2}
	d := [...]string{"x", "y", "z", "w"}
	if fmt.Sprint(c) != "[1 2 0]" || len(d) != 4 || sum(c) != 102 || c[0] != 1 {
		panic("array literals and parameters")
	}
	q := [2][2]int{{1, 2}, {3, 4}}
	q2 := q
	q2[0][0] = 9
	if q[0][0] != 1 {
		panic("nested arrays are copied")
	}
	for _, row := range q {
		row[0] = 100
	}
	if q[1][0] != 3 {
		panic("range copies array elements")
	}
	var ps [2]P
	ps[1].x = 5
	qs := ps
	qs[1].x = 6
	if ps[1].x != 5 {
		panic("arrays of structs")
	}
	var g Grid
	g.cells[1][0] = 3
	g2 := g
	g2.cells[1][0] = 4
	h := Grid{name: "h"}
	if g.cells[1][0] != 3 || h.cells[1][1] != 0 {
		panic("array fields")
	}
	var v Vec
	v[1] = 1.5
	if v[1] != 1.5 || len(v) != 3 {
		panic("named array type")
	}
	keyed := [5]int{1: 10, 3: 30}
	if fmt.Sprint(keyed) != "[0 10 0 30 0]" {
		panic("keyed array literal")
	}
	s := a[:]
	s[2] = 11
	if a[2] != 11 || cap(s) != 3 {
		panic("slicing an array shares it")
	}
}
`},
		{"slices, maps and zero values", `package main

type P struct{ x int }

func main() {
	s := []int{1, 2, 3, 4}
	t := s[1:3]
	t[0] = 9
	if s[1] != 9 || len(t) != 2 || cap(t) != 3 {
		panic("a slice shares the array of the slice it was taken from")
	}
	sl := make([]int, 2, 10)
	if len(sl) != 2 || cap(sl) != 10 || sl[0]+sl[1] != 0 {
		panic("make with a capacity")
	}
	if cap(make(chan int, 4)) != 4 {
		panic("cap of a channel")
	}
	zs := make([]P, 2)
	zs[0].x = 1
	if zs[1].x != 0 {
		panic("make of structs")
	}
	counts := map[string]int{}
	counts["a"]++
	counts["a"]++
	counts["b"] += 5
	if counts["a"] != 2 || counts["b"] != 5 || counts["zz"] != 0 {
		panic("missing keys are zero values")
	}
	if make(map[string]P)["none"].x != 0 {
		panic("missing struct element")
	}
	v, ok := counts["a"]
	if v != 2 || !ok {
		panic("comma-ok, present")
	}
	v, ok = counts["missing"]
	if v != 0 || ok {
		panic("comma-ok, missing")
	}
	if _, found := counts["q"]; found {
		panic("comma-ok in if")
	}
	var w, present = counts["b"]
	if w != 5 || !present {
		panic("comma-ok in var")
	}
	var ps []P
	var p *P
	if len(ps) != 0 || ps != nil || p != nil {
		panic("nil slices and pointers")
	}
}
`},
		{"pointers to elements", `package main

type P struct{ x, y int }

var g int
var h = 3

func bump(p *int) { *p += 10 }

func main() {
	nums := []int{1, 2, 3}
	p := &nums[1]
	*p = 20
	if nums[1] != 20 {
		panic("write through an element pointer")
	}
	nums[1] = 21
	if *p != 21 {
		panic("element write seen through the pointer")
	}
	bump(&nums[2])
	pts := []P{{1, 2}, {3, 4}}
	pp := &pts[1]
	pp.x = 30
	arr := [3]int{7, 8, 9}
	ap := &arr[0]
	*ap = 70
	if nums[2] != 13 || pts[1].x != 30 || arr[0] != 70 {
		panic("element pointers")
	}
	if &nums[0] != &nums[0] || &nums[0] == &nums[1] {
		panic("pointer equality")
	}
	x := 5
	y := x
	xp := &x
	*xp = 7
	if x != 7 || y != 5 {
		panic("a write through a pointer changes only the pointed variable")
	}
	c := 5
	d := c
	f := func() int { return c }
	c = 8
	e := 8
	if d != 5 || f() != 8 || e != 8 {
		panic("assigning a captured variable changes only that variable")
	}
	gp := &g
	*gp = 5
	k := h
	bump(&h)
	if g != 5 || *gp != 5 || h != 13 || k != 3 {
		panic("pointers to globals")
	}
}
`},
		{"append and full slice expressions", `package main

type P struct{ n int }

func grow(s []int) []int { return append(s, 99) }

func main() {
	a := make([]int, 3, 10)
	b := append(a, 4)
	c := append(a, 5)
	if len(a) != 3 || b[3] != 5 || c[3] != 5 {
		panic("append shares the storage while it has room, and leaves its operand alone")
	}
	var s []int
	for i := 0; i < 5; i++ {
		s = append(s, i)
	}
	t := s
	s = append(s, 5)
	if len(t) != 5 || len(s) != 6 {
		panic("append returns a new slice")
	}
	x := []int{1, 2, 3, 4, 5}
	y := x[1:3:3]
	if len(y) != 2 || cap(y) != 2 {
		panic("s[low:high:max]")
	}
	y = append(y, 40)
	y[0] = 0
	if x[1] != 2 || x[3] != 4 {
		panic("append past the capacity copies")
	}
	u := grow(x[:1])
	if x[1] != 99 || len(u) != 2 {
		panic("append within the capacity writes into the array")
	}
	if len(x[:cap(x)]) != 5 || len(x[:2][:4]) != 4 {
		panic("reslicing up to the capacity")
	}
	ps := []P{}
	for i := 0; i < 3; i++ {
		ps = append(ps, P{i})
	}
	q := ps[1:]
	q[0].n = 10
	if ps[1].n != 10 {
		panic("slices of structs share the elements")
	}
}
`},
		{"named non-struct types", `package main

type Color int

func (c Color) String() string { return [...]string{"R", "G", "B"}[c] }
func (c Color) Next() Color   { return (c + 1) % 3 }

type L []int

func (l L) Sum() int {
	s := 0
	for _, v := range l {
		s += v
	}
	return s
}
func (l *L) Add(v int) { *l = append(*l, v) }
func (l *L) Twice()    { l.Add(l.Sum()) }

type H func(int) int

func (h H) Twice(x int) int { return h(h(x)) }

type Celsius float64

func (c Celsius) F() float64 { return float64(c)*9/5 + 32 }

type Stringer interface{ String() string }

type Box struct {
	c    Color
	list L
}

type A struct{ n int }

func (a A) Get() int { return a.n }

type B A

func (b B) Twice() int { return b.n * 2 }

func show(s Stringer) string { return "<" + s.String() + ">" }
func paint() Color          { return Color(2) }

func main() {
	c := Color(1)
	var d Color = 2
	var z Color
	if c.String() != "G" || d.String() != "B" || z.String() != "R" || c.Next().String() != "B" || int(c)+1 != 2 {
		panic("methods on a named integer type")
	}
	var l L
	l.Add(2)
	l.Add(3)
	l.Twice()
	if l.Sum() != 10 || len(l) != 3 {
		panic("pointer methods on a named slice type")
	}
	h := H(func(x int) int { return x + 1 })
	if h.Twice(1) != 3 {
		panic("methods on a named function type")
	}
	if Celsius(100).F() != 212 || Celsius(37.5).F() != 99.5 {
		panic("conversion to a named float type")
	}
	var s Stringer = c
	if s.String() != "G" || show(d) != "<B>" || show(Color(0)) != "<R>" {
		panic("named types in interfaces")
	}
	b := Box{c: 1}
	b.list.Add(7)
	if b.c.String() != "G" || b.list.Sum() != 7 || paint().String() != "B" || (c + 1).String() != "B" {
		panic("method receivers computed by expressions")
	}
	ab := B{n: 1}
	var bz B
	aa := A(ab)
	aa.n = 5
	bc := B(aa)
	if ab.n != 1 || ab.Twice() != 2 || bz.n != 0 || aa.Get() != 5 || bc.Twice() != 10 {
		panic("a type defined from a struct type")
	}
}
`},
		{"constants and initialization order", `package main

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
)

func (d Weekday) Name() string { return [...]string{"Sun", "Mon", "Tue"}[d] }

const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
)

const (
	A, B = iota, iota * 10
	C, D
)

const S = "ab" + "cd"
const N = len(S)
const F = 7 / 2.0
const I = 7 / 2
const Mask uint8 = ^uint8(0)
const Late = Early + 1
const Early = 10

var arr [N]int

var a = b + 1
var b = f()
var counter int
var first = next()
var second = next()

func f() int    { return Early * 2 }
func next() int { counter++; return counter }

func main() {
	if Sunday != 0 || Tuesday != 2 || Tuesday.Name() != "Tue" || (Sunday + 1).Name() != "Mon" {
		panic("iota with a named type")
	}
	if KB != 1024 || MB != 1048576 || A != 0 || B != 0 || C != 1 || D != 10 {
		panic("iota in expressions and implicit repetition")
	}
	if N != 4 || len(arr) != 4 || F != 3.5 || I != 3 || Mask != 255 || Late != 11 {
		panic("constant expressions")
	}
	if string(rune('a'+1)) != "b" {
		panic("string of a rune")
	}
	const local = 3
	const (
		x = local * iota
		y
		z
	)
	if x != 0 || y != 3 || z != 6 {
		panic("local constants")
	}
	func() {
		const local = 9
		if local != 9 {
			panic("shadowed constant")
		}
	}()
	if a != 21 || b != 20 || first != 1 || second != 2 {
		panic("package variables are initialized in dependency order")
	}
}
`},
		{"sized integers and floats", `package main

type Reg uint8

type CPU struct {
	A, F  uint8
	PC    uint16
	T     uint64
	speed float64
	regs  [4]uint8
}

func (c *CPU) Inc() { c.A++ }

func add8(a, b uint8) uint8  { return a + b }
func half(x float64) float64 { return x / 2 }
func three() float64         { return 3 }

func kind(x any) string {
	switch x.(type) {
	case int:
		return "int"
	case uint8:
		return "uint8"
	case float32:
		return "float32"
	case float64:
		return "float64"
	}
	return "?"
}

func main() {
	var a int8 = 127
	a++
	var b uint8
	b--
	var c uint32 = 1 << 31
	c *= 2
	if a != -128 || b != 255 || c != 0 {
		panic("integers wrap around at the width of their type")
	}
	var x uint64 = 1 << 63
	if x/3 != 3074457345618258602 || x>>62 != 2 || !(x > 1) || x%10 != 8 {
		panic("uint64 is unsigned")
	}
	m128 := int8(-128)
	if ^uint8(0x0f) != 240 || -m128 != -128 || uint8(1)<<7 != 128 || int16(40000+0*int(b)) != -25536 {
		panic("unary operators, shifts and conversions keep the type")
	}
	r := Reg(250)
	r += 10
	if r != 4 {
		panic("a named type based on uint8")
	}
	cpu := CPU{A: 255, PC: 0xffff}
	cpu.Inc()
	cpu.PC++
	cpu.F = cpu.A - 1
	cpu.regs[0]--
	if cpu.A != 0 || cpu.PC != 0 || cpu.F != 255 || cpu.regs[0] != 255 {
		panic("struct fields and array elements keep their type")
	}
	mem := make([]uint8, 4)
	mem[1] = 200
	mem[1] += 100
	h := uint16(0x1234)
	lo, hi := uint8(h), uint8(h>>8)
	if mem[1] != 44 || lo != 0x34 || hi != 0x12 || uint16(hi)<<8|uint16(lo) != 0x1234 {
		panic("bytes")
	}
	if add8(200, 100) != 44 || half(3) != 1.5 || three()/2 != 1.5 {
		panic("parameters and results take their declared type")
	}
	var f float64 = 1
	g := 1.0
	g = 5
	fs := []float64{1, 2}
	fs = append(fs, 3)
	fm := map[string]float64{"a": 1}
	if f/2 != 0.5 || g/2 != 2.5 || fs[2]/2 != 1.5 || fm["a"]/2 != 0.5 || 2*f != 2 || !(1 < 1.5*f) {
		panic("integer constants assigned to floats are floats")
	}
	var f32 float32 = 1.0 / 3
	f39 := 3.9
	if float64(f32) != 0.3333333432674408 || int(f39) != 3 || int(-f39) != -3 {
		panic("float32 and float conversions")
	}
	if kind(1) != "int" || kind(b) != "uint8" || kind(f) != "float64" || kind(f32) != "float32" {
		panic("type switches see the numeric types")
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
