package ferranti_ula_rev1

// This file implements per-address write triggers, following the exact
// pattern of c64_pla_rev1/write_trigger.go. The ULA uses them for
// memory-mapped devices (DivIDE, Multiface, ...) registered through
// IFerrantiULA.SetWriteTrigger / RemoveRamTrigger.

// WriteFn is the signature of a registered write callback.
type WriteFn func(value uint8)

// WriteTrigger is the function signature accepted by
// ULA.SetWriteTrigger (identical to WriteFn).
type WriteTrigger func(value uint8)

// TriggerData holds a single registered callback with its address and id.
type TriggerData struct {
	id    int
	addr  uint16
	value uint8
	fn    WriteFn
}

// NewTriggerData creates and initializes a TriggerData with the given id, address and function.
func NewTriggerData(id int, addr uint16, fn WriteFn) *TriggerData {
	return &TriggerData{
		id:   id,
		addr: addr,
		fn:   fn,
	}
}

// GetId returns the unique identifier of the trigger data.
func (d *TriggerData) GetId() int {
	return d.id
}

// GetAddr returns the address bound to the trigger data.
func (d *TriggerData) GetAddr() uint16 {
	return d.addr
}

// GetValue returns the last value passed to the trigger.
func (d *TriggerData) GetValue() uint8 {
	return d.value
}

// Exec invokes the registered callback with the provided data.
func (d *TriggerData) Exec(data uint8) {
	d.value = data
	d.fn(data)
}

// Trigger holds all callbacks registered for a single address.
type Trigger struct {
	idx       int
	addr      uint16
	container []*TriggerData
}

// NewTrigger creates and initializes a new Trigger instance with the specified address and an empty container.
func NewTrigger(addr uint16) *Trigger {
	return &Trigger{
		idx:       0,
		addr:      addr,
		container: nil,
	}
}

// Add registers a WriteFn to the Trigger and returns a unique identifier for the registered function.
func (t *Trigger) Add(fn WriteFn) (int, bool) {
	id := t.idx
	t.container = append(t.container, NewTriggerData(id, t.addr, fn))
	t.idx++
	return id, true
}

// Remove deletes a TriggerData object from the container by its unique Id, if it exists.
func (t *Trigger) Remove(id int) bool {
	for idx, f := range t.container {
		if id == f.GetId() {
			t.container = append(t.container[:idx], t.container[idx+1:]...)
			return true
		}
	}
	return false
}

// Exec processes the provided data by invoking the Exec method on each TriggerData in the Trigger's container.
func (t *Trigger) Exec(data uint8) {
	for _, f := range t.container {
		f.Exec(data)
	}
}

// WriteTriggers is a map of address -> Trigger containers.
type WriteTriggers struct {
	triggers map[uint16]*Trigger
}

// NewWriteTriggers creates a new WriteTriggers map ready for registration.
func NewWriteTriggers() *WriteTriggers {
	return &WriteTriggers{
		triggers: make(map[uint16]*Trigger),
	}
}

// Add registers a write callback for the given address and returns its unique id.
func (wt *WriteTriggers) Add(addr uint16, fn WriteFn) int {
	trigger, ok := wt.triggers[addr]
	if !ok {
		trigger = NewTrigger(addr)
		wt.triggers[addr] = trigger
	}
	id, _ := trigger.Add(fn)
	return id
}

// Remove removes a single registration by address and id.
func (wt *WriteTriggers) Remove(addr uint16, id int) bool {
	trigger, ok := wt.triggers[addr]
	if !ok {
		return false
	}
	if trigger.Remove(id) {
		if len(trigger.container) == 0 {
			delete(wt.triggers, addr)
		}
		return true
	}
	return false
}

// RemoveByAddress removes every callback registered for the given address.
func (wt *WriteTriggers) RemoveByAddress(addr uint16) {
	delete(wt.triggers, addr)
}

// Exec dispatches data to every callback registered for addr, if any.
func (wt *WriteTriggers) Exec(addr uint16, data uint8) {
	trigger, ok := wt.triggers[addr]
	if !ok {
		return
	}
	trigger.Exec(data)
}

// Has reports whether any callback is registered for addr.
func (wt *WriteTriggers) Has(addr uint16) bool {
	_, ok := wt.triggers[addr]
	return ok
}

// Len returns the number of addresses with at least one registered callback.
func (wt *WriteTriggers) Len() int {
	return len(wt.triggers)
}
