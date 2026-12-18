package contracts

// FormatVersion is the version of the bytecode wire format. It is stored in
// the metadata section of every compiled bytecode and checked by the VM at
// Setup time: a bytecode carrying a different version is rejected.
//
// Version history:
//   - 2: added the metadata container (first container of the bytecode)
//        holding the select-table layout configuration.
//   - 3: metadata also carries the target sequencer id.
const FormatVersion uint32 = 3

// SequencerId identifies the instruction sequencer a bytecode is meant to
// run on. The VM creates the sequencer from this id and rejects bytecodes
// targeting an unknown sequencer.
const (
	SequencerNative = "native"
)

// DefaultSequencerId is the sequencer id used when a bytecode is compiled
// without an explicit target.
const DefaultSequencerId = SequencerNative