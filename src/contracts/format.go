package contracts

// FormatVersion is the version of the bytecode wire format. It is stored in
// the metadata section of every compiled bytecode and checked by the VM at
// Setup time: a bytecode carrying a different version is rejected.
//
// Version history:
//   - 2: added the metadata container (first container of the bytecode)
//        holding the select-table layout configuration.
const FormatVersion uint32 = 2