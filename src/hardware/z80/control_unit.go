package z80

import (
	"reflect"
)

// ---------------------------------------------------------------------------
// ControlUnit — the instruction decoder and micro-op chain driver, mirroring
// the mos6510_rev1 architecture. The ControlUnit owns the opcode tables and
// the named micro-op registry; every micro-op is a method on *ControlUnit
// taking the CPU as a parameter. The Z80 struct holds state only.
// ---------------------------------------------------------------------------

// ControlUnit coordinates Z80 instruction decoding and dispatch through registered micro-operations.
// It manages opcode lookup, prefixed instruction handling, and interrupt mode execution paths.
type ControlUnit struct {
	opContainer        map[uintptr]string
	opReverseContainer map[string]uintptr
	modeTable          []func(cpu *Z80) // Mode table for interrupt modes (IM0/IM1/IM2)

	// ED instruction table — dispatch for 0xED-prefixed opcodes
	edTable [256]func(cpu *Z80)

	// Wrapper functions for each micro-op, registered for lookup
	wrappers map[string]func(cpu *Z80)

	// Lazily-built accessor micro-ops, one property per Get* accessor.
	getInstOpNMI  func(cpu *Z80)
	getInstOpIRQ0 func(cpu *Z80)
	getInstOpIRQ1 func(cpu *Z80)
	getInstOpIRQ2 func(cpu *Z80)

	getInstOpINI             func(cpu *Z80)
	getInstOpHalt            func(cpu *Z80)
	getInstOpNOP             func(cpu *Z80)
	getInstOpNOP1            func(cpu *Z80)
	getInstOpNOP2            func(cpu *Z80)
	getInstOpJR              func(cpu *Z80)
	getInstOpJRcc            func(cpu *Z80)
	getInstOpJP              func(cpu *Z80)
	getInstOpJPcc            func(cpu *Z80)
	getInstOpCALL            func(cpu *Z80)
	getInstOpCALLcc          func(cpu *Z80)
	getInstOpRET             func(cpu *Z80)
	getInstOpRETN            func(cpu *Z80)
	getInstOpRETcc           func(cpu *Z80)
	getInstOpRETI            func(cpu *Z80)
	getInstOpRST             func(cpu *Z80)
	getInstOpPUSH            func(cpu *Z80)
	getInstOpPOP             func(cpu *Z80)
	getInstOpLDSPHL          func(cpu *Z80)
	getInstOpLDSPnn          func(cpu *Z80)
	getInstOpLDAI            func(cpu *Z80)
	getInstOpEXAF            func(cpu *Z80)
	getInstOpEXX             func(cpu *Z80)
	getInstOpINC8Reg         func(cpu *Z80)
	getInstOpINC8HL          func(cpu *Z80)
	getInstOpDEC8Reg         func(cpu *Z80)
	getInstOpDEC8HL          func(cpu *Z80)
	getInstOpLD8ImmA         func(cpu *Z80)
	getInstOpLD8ImmReg       func(cpu *Z80)
	getInstOpLD8RegReg       func(cpu *Z80)
	getInstOpLD8ImmHL        func(cpu *Z80)
	getInstOpLD8HL           func(cpu *Z80)
	getInstOpLD8RegHL        func(cpu *Z80)
	getInstOpLDAHL           func(cpu *Z80)
	getInstOpLDHLA           func(cpu *Z80)
	getInstOpLDAIX           func(cpu *Z80)
	getInstOpLDHLAIX         func(cpu *Z80)
	getInstOpLDnnHL          func(cpu *Z80)
	getInstOpLDHLnn          func(cpu *Z80)
	getInstOpLDnnA2          func(cpu *Z80)
	getInstOpLDAIX2          func(cpu *Z80)
	getInstOpLDAHLD          func(cpu *Z80)
	getInstOpADDHL           func(cpu *Z80)
	getInstOpNEG             func(cpu *Z80)
	getInstOpRRD             func(cpu *Z80)
	getInstOpRLDE            func(cpu *Z80)
	getInstOpEDLDnnrr        func(cpu *Z80)
	getInstOpEDLDrrnn        func(cpu *Z80)
	getInstOpLDIAR           func(cpu *Z80)
	getInstOpIN              func(cpu *Z80)
	getInstOpOUT             func(cpu *Z80)
	getInstOpOUTn            func(cpu *Z80)
	getInstOpINn             func(cpu *Z80)
	getInstOpIM0             func(cpu *Z80)
	getInstOpIM1             func(cpu *Z80)
	getInstOpIM2             func(cpu *Z80)
	getInstOpDJNZ            func(cpu *Z80)
	getInstOpCBPrefix        func(cpu *Z80)
	getInstOpEDPrefix        func(cpu *Z80)
	getInstOpIXPrefix        func(cpu *Z80)
	getInstOpFDPrefix        func(cpu *Z80)
	getInstOpDI              func(cpu *Z80)
	getInstOpEI              func(cpu *Z80)
	getInstOpDAA             func(cpu *Z80)
	getInstOpDEC16           func(cpu *Z80)
	getInstOpEXDEHL          func(cpu *Z80)
	getInstOpEXSPHL          func(cpu *Z80)
	getInstOpINC16           func(cpu *Z80)
	getInstOpJPHL            func(cpu *Z80)
	getInstOpSCF             func(cpu *Z80)
	getInstOpCPL             func(cpu *Z80)
	getInstOpCCF             func(cpu *Z80)
	getInstOpAddA            func(cpu *Z80)
	getInstOpAdcA            func(cpu *Z80)
	getInstOpSubA            func(cpu *Z80)
	getInstOpSbcA            func(cpu *Z80)
	getInstOpAndA            func(cpu *Z80)
	getInstOpXorA            func(cpu *Z80)
	getInstOpOrA             func(cpu *Z80)
	getInstOpCpA             func(cpu *Z80)
	getInstOpRLCA            func(cpu *Z80)
	getInstOpRRCA            func(cpu *Z80)
	getInstOpRLA             func(cpu *Z80)
	getInstOpRRA             func(cpu *Z80)
	getCB1                   func(cpu *Z80)
	getCB2Reg                func(cpu *Z80)
	getCB2Mem                func(cpu *Z80)
	getCBX1                  func(cpu *Z80)
	getCBX2                  func(cpu *Z80)
	getCBX3                  func(cpu *Z80)
	getCBX4                  func(cpu *Z80)
	getInstOpIndexedCBPrefix func(cpu *Z80)
	getInstOpIndexWait1      func(cpu *Z80)
	getInstOpIndexWait2      func(cpu *Z80)
	getInstOpIndexWait3      func(cpu *Z80)
	getInstOpLDHLbc          func(cpu *Z80)
	getInstOpLDHLde          func(cpu *Z80)
	getInstOpLDHLhl          func(cpu *Z80)
	getInstOpADCHL           func(cpu *Z80)
	getInstOpSBC16           func(cpu *Z80)
	getInstOpLDI             func(cpu *Z80)
	getInstOpLDD             func(cpu *Z80)
	getInstOpLDIR            func(cpu *Z80)
	getInstOpLDDR            func(cpu *Z80)
	getInstOpCPI             func(cpu *Z80)
	getInstOpCPD             func(cpu *Z80)
	getInstOpCPIR            func(cpu *Z80)
	getInstOpCPDR            func(cpu *Z80)
	getInstOpIND             func(cpu *Z80)
	getInstOpINIR            func(cpu *Z80)
	getInstOpINDR            func(cpu *Z80)
	getInstOpEDINI           func(cpu *Z80)
	getInstOpOUTI            func(cpu *Z80)
	getInstOpOUTD            func(cpu *Z80)
	getInstOpOTIR            func(cpu *Z80)
	getInstOpOTDR            func(cpu *Z80)
	getT1Chain0              func(cpu *Z80)
	getT2Chain0              func(cpu *Z80)
	getT2Chain1              func(cpu *Z80)
	getT3Chain0              func(cpu *Z80)
	getT3Chain1              func(cpu *Z80)
	getT3Chain2              func(cpu *Z80)
	getT4Chain0              func(cpu *Z80)
	getT4Chain1              func(cpu *Z80)
	getT4Chain2              func(cpu *Z80)
	getT4Chain3              func(cpu *Z80)
	getT5Chain0              func(cpu *Z80)
	getT5Chain1              func(cpu *Z80)
	getT5Chain2              func(cpu *Z80)
	getT5Chain3              func(cpu *Z80)
	getT5Chain4              func(cpu *Z80)
	getT6Chain0              func(cpu *Z80)
	getT6Chain1              func(cpu *Z80)
	getT6Chain2              func(cpu *Z80)
	getT6Chain3              func(cpu *Z80)
	getT6Chain4              func(cpu *Z80)
	getT6Chain5              func(cpu *Z80)
	getT7Chain0              func(cpu *Z80)
	getT7Chain1              func(cpu *Z80)
	getT7Chain2              func(cpu *Z80)
	getT7Chain3              func(cpu *Z80)
	getT7Chain4              func(cpu *Z80)
	getT7Chain5              func(cpu *Z80)
	getT7Chain6              func(cpu *Z80)
	getT8Chain0              func(cpu *Z80)
	getT8Chain1              func(cpu *Z80)
	getT8Chain2              func(cpu *Z80)
	getT8Chain3              func(cpu *Z80)
	getT8Chain4              func(cpu *Z80)
	getT8Chain5              func(cpu *Z80)
	getT8Chain6              func(cpu *Z80)
	getT8Chain7              func(cpu *Z80)
	getT9Chain0              func(cpu *Z80)
	getT9Chain1              func(cpu *Z80)
	getT9Chain2              func(cpu *Z80)
	getT9Chain3              func(cpu *Z80)
	getT9Chain4              func(cpu *Z80)
	getT9Chain5              func(cpu *Z80)
	getT9Chain6              func(cpu *Z80)
	getT9Chain7              func(cpu *Z80)
	getT9Chain8              func(cpu *Z80)
	getT10Chain0             func(cpu *Z80)
	getT10Chain1             func(cpu *Z80)
	getT10Chain2             func(cpu *Z80)
	getT10Chain3             func(cpu *Z80)
	getT10Chain4             func(cpu *Z80)
	getT10Chain5             func(cpu *Z80)
	getT10Chain6             func(cpu *Z80)
	getT10Chain7             func(cpu *Z80)
	getT10Chain8             func(cpu *Z80)
	getT10Chain9             func(cpu *Z80)
	getT11Chain0             func(cpu *Z80)
	getT11Chain1             func(cpu *Z80)
	getT11Chain2             func(cpu *Z80)
	getT11Chain3             func(cpu *Z80)
	getT11Chain4             func(cpu *Z80)
	getT11Chain5             func(cpu *Z80)
	getT11Chain6             func(cpu *Z80)
	getT11Chain7             func(cpu *Z80)
	getT11Chain8             func(cpu *Z80)
	getT11Chain9             func(cpu *Z80)
	getT11Chain10            func(cpu *Z80)
	getT12Chain0             func(cpu *Z80)
	getT12Chain1             func(cpu *Z80)
	getT12Chain2             func(cpu *Z80)
	getT12Chain3             func(cpu *Z80)
	getT12Chain4             func(cpu *Z80)
	getT12Chain5             func(cpu *Z80)
	getT12Chain6             func(cpu *Z80)
	getT12Chain7             func(cpu *Z80)
	getT12Chain8             func(cpu *Z80)
	getT12Chain9             func(cpu *Z80)
	getT12Chain10            func(cpu *Z80)
	getT12Chain11            func(cpu *Z80)
	getT13Chain0             func(cpu *Z80)
	getT13Chain1             func(cpu *Z80)
	getT13Chain2             func(cpu *Z80)
	getT13Chain3             func(cpu *Z80)
	getT13Chain4             func(cpu *Z80)
	getT13Chain5             func(cpu *Z80)
	getT13Chain6             func(cpu *Z80)
	getT13Chain7             func(cpu *Z80)
	getT13Chain8             func(cpu *Z80)
	getT13Chain9             func(cpu *Z80)
	getT13Chain10            func(cpu *Z80)
	getT13Chain11            func(cpu *Z80)
	getT13Chain12            func(cpu *Z80)
	getT14Chain0             func(cpu *Z80)
	getT14Chain1             func(cpu *Z80)
	getT14Chain2             func(cpu *Z80)
	getT14Chain3             func(cpu *Z80)
	getT14Chain4             func(cpu *Z80)
	getT14Chain5             func(cpu *Z80)
	getT14Chain6             func(cpu *Z80)
	getT14Chain7             func(cpu *Z80)
	getT14Chain8             func(cpu *Z80)
	getT14Chain9             func(cpu *Z80)
	getT14Chain10            func(cpu *Z80)
	getT14Chain11            func(cpu *Z80)
	getT14Chain12            func(cpu *Z80)
	getT14Chain13            func(cpu *Z80)
	getT15Chain0             func(cpu *Z80)
	getT15Chain1             func(cpu *Z80)
	getT15Chain2             func(cpu *Z80)
	getT15Chain3             func(cpu *Z80)
	getT15Chain4             func(cpu *Z80)
	getT15Chain5             func(cpu *Z80)
	getT15Chain6             func(cpu *Z80)
	getT15Chain7             func(cpu *Z80)
	getT15Chain8             func(cpu *Z80)
	getT15Chain9             func(cpu *Z80)
	getT15Chain10            func(cpu *Z80)
	getT15Chain11            func(cpu *Z80)
	getT15Chain12            func(cpu *Z80)
	getT15Chain13            func(cpu *Z80)
	getT15Chain14            func(cpu *Z80)
	getT16Chain0             func(cpu *Z80)
	getT16Chain1             func(cpu *Z80)
	getT16Chain2             func(cpu *Z80)
	getT16Chain3             func(cpu *Z80)
	getT16Chain4             func(cpu *Z80)
	getT16Chain5             func(cpu *Z80)
	getT16Chain6             func(cpu *Z80)
	getT16Chain7             func(cpu *Z80)
	getT16Chain8             func(cpu *Z80)
	getT16Chain9             func(cpu *Z80)
	getT16Chain10            func(cpu *Z80)
	getT16Chain11            func(cpu *Z80)
	getT16Chain12            func(cpu *Z80)
	getT16Chain13            func(cpu *Z80)
	getT16Chain14            func(cpu *Z80)
	getT16Chain15            func(cpu *Z80)
	getT17Chain0             func(cpu *Z80)
	getT17Chain1             func(cpu *Z80)
	getT17Chain2             func(cpu *Z80)
	getT17Chain3             func(cpu *Z80)
	getT17Chain4             func(cpu *Z80)
	getT17Chain5             func(cpu *Z80)
	getT17Chain6             func(cpu *Z80)
	getT17Chain7             func(cpu *Z80)
	getT17Chain8             func(cpu *Z80)
	getT17Chain9             func(cpu *Z80)
	getT17Chain10            func(cpu *Z80)
	getT17Chain11            func(cpu *Z80)
	getT17Chain12            func(cpu *Z80)
	getT17Chain13            func(cpu *Z80)
	getT17Chain14            func(cpu *Z80)
	getT17Chain15            func(cpu *Z80)
	getT17Chain16            func(cpu *Z80)
	getT18Chain0             func(cpu *Z80)
	getT18Chain1             func(cpu *Z80)
	getT18Chain2             func(cpu *Z80)
	getT18Chain3             func(cpu *Z80)
	getT18Chain4             func(cpu *Z80)
	getT18Chain5             func(cpu *Z80)
	getT18Chain6             func(cpu *Z80)
	getT18Chain7             func(cpu *Z80)
	getT18Chain8             func(cpu *Z80)
	getT18Chain9             func(cpu *Z80)
	getT18Chain10            func(cpu *Z80)
	getT18Chain11            func(cpu *Z80)
	getT18Chain12            func(cpu *Z80)
	getT18Chain13            func(cpu *Z80)
	getT18Chain14            func(cpu *Z80)
	getT18Chain15            func(cpu *Z80)
	getT18Chain16            func(cpu *Z80)
	getT18Chain17            func(cpu *Z80)
	getT19Chain0             func(cpu *Z80)
	getT19Chain1             func(cpu *Z80)
	getT19Chain2             func(cpu *Z80)
	getT19Chain3             func(cpu *Z80)
	getT19Chain4             func(cpu *Z80)
	getT19Chain5             func(cpu *Z80)
	getT19Chain6             func(cpu *Z80)
	getT19Chain7             func(cpu *Z80)
	getT19Chain8             func(cpu *Z80)
	getT19Chain9             func(cpu *Z80)
	getT19Chain10            func(cpu *Z80)
	getT19Chain11            func(cpu *Z80)
	getT19Chain12            func(cpu *Z80)
	getT19Chain13            func(cpu *Z80)
	getT19Chain14            func(cpu *Z80)
	getT19Chain15            func(cpu *Z80)
	getT19Chain16            func(cpu *Z80)
	getT19Chain17            func(cpu *Z80)
	getT19Chain18            func(cpu *Z80)
	getT20Chain0             func(cpu *Z80)
	getT20Chain1             func(cpu *Z80)
	getT20Chain2             func(cpu *Z80)
	getT20Chain3             func(cpu *Z80)
	getT20Chain4             func(cpu *Z80)
	getT20Chain5             func(cpu *Z80)
	getT20Chain6             func(cpu *Z80)
	getT20Chain7             func(cpu *Z80)
	getT20Chain8             func(cpu *Z80)
	getT20Chain9             func(cpu *Z80)
	getT20Chain10            func(cpu *Z80)
	getT20Chain11            func(cpu *Z80)
	getT20Chain12            func(cpu *Z80)
	getT20Chain13            func(cpu *Z80)
	getT20Chain14            func(cpu *Z80)
	getT20Chain15            func(cpu *Z80)
	getT20Chain16            func(cpu *Z80)
	getT20Chain17            func(cpu *Z80)
	getT20Chain18            func(cpu *Z80)
	getT20Chain19            func(cpu *Z80)
	getT21Chain0             func(cpu *Z80)
	getT21Chain1             func(cpu *Z80)
	getT21Chain2             func(cpu *Z80)
	getT21Chain3             func(cpu *Z80)
	getT21Chain4             func(cpu *Z80)
	getT21Chain5             func(cpu *Z80)
	getT21Chain6             func(cpu *Z80)
	getT21Chain7             func(cpu *Z80)
	getT21Chain8             func(cpu *Z80)
	getT21Chain9             func(cpu *Z80)
	getT21Chain10            func(cpu *Z80)
	getT21Chain11            func(cpu *Z80)
	getT21Chain12            func(cpu *Z80)
	getT21Chain13            func(cpu *Z80)
	getT21Chain14            func(cpu *Z80)
	getT21Chain15            func(cpu *Z80)
	getT21Chain16            func(cpu *Z80)
	getT21Chain17            func(cpu *Z80)
	getT21Chain18            func(cpu *Z80)
	getT21Chain19            func(cpu *Z80)
	getT21Chain20            func(cpu *Z80)
	getT22Chain0             func(cpu *Z80)
	getT22Chain1             func(cpu *Z80)
	getT22Chain2             func(cpu *Z80)
	getT22Chain3             func(cpu *Z80)
	getT22Chain4             func(cpu *Z80)
	getT22Chain5             func(cpu *Z80)
	getT22Chain6             func(cpu *Z80)
	getT22Chain7             func(cpu *Z80)
	getT22Chain8             func(cpu *Z80)
	getT22Chain9             func(cpu *Z80)
	getT22Chain10            func(cpu *Z80)
	getT22Chain11            func(cpu *Z80)
	getT22Chain12            func(cpu *Z80)
	getT22Chain13            func(cpu *Z80)
	getT22Chain14            func(cpu *Z80)
	getT22Chain15            func(cpu *Z80)
	getT22Chain16            func(cpu *Z80)
	getT22Chain17            func(cpu *Z80)
	getT22Chain18            func(cpu *Z80)
	getT22Chain19            func(cpu *Z80)
	getT22Chain20            func(cpu *Z80)
	getT22Chain21            func(cpu *Z80)
	getT23Chain0             func(cpu *Z80)
	getT23Chain1             func(cpu *Z80)
	getT23Chain2             func(cpu *Z80)
	getT23Chain3             func(cpu *Z80)
	getT23Chain4             func(cpu *Z80)
	getT23Chain5             func(cpu *Z80)
	getT23Chain6             func(cpu *Z80)
	getT23Chain7             func(cpu *Z80)
	getT23Chain8             func(cpu *Z80)
	getT23Chain9             func(cpu *Z80)
	getT23Chain10            func(cpu *Z80)
	getT23Chain11            func(cpu *Z80)
	getT23Chain12            func(cpu *Z80)
	getT23Chain13            func(cpu *Z80)
	getT23Chain14            func(cpu *Z80)
	getT23Chain15            func(cpu *Z80)
	getT23Chain16            func(cpu *Z80)
	getT23Chain17            func(cpu *Z80)
	getT23Chain18            func(cpu *Z80)
	getT23Chain19            func(cpu *Z80)
	getT23Chain20            func(cpu *Z80)
	getT23Chain21            func(cpu *Z80)
	getT23Chain22            func(cpu *Z80)
	getT24Chain0             func(cpu *Z80)
	getT24Chain1             func(cpu *Z80)
	getT24Chain2             func(cpu *Z80)
	getT24Chain3             func(cpu *Z80)
	getT24Chain4             func(cpu *Z80)
	getT24Chain5             func(cpu *Z80)
	getT24Chain6             func(cpu *Z80)
	getT24Chain7             func(cpu *Z80)
	getT24Chain8             func(cpu *Z80)
	getT24Chain9             func(cpu *Z80)
	getT24Chain10            func(cpu *Z80)
	getT24Chain11            func(cpu *Z80)
	getT24Chain12            func(cpu *Z80)
	getT24Chain13            func(cpu *Z80)
	getT24Chain14            func(cpu *Z80)
	getT24Chain15            func(cpu *Z80)
	getT24Chain16            func(cpu *Z80)
	getT24Chain17            func(cpu *Z80)
	getT24Chain18            func(cpu *Z80)
	getT24Chain19            func(cpu *Z80)
	getT24Chain20            func(cpu *Z80)
	getT24Chain21            func(cpu *Z80)
	getT24Chain22            func(cpu *Z80)
	getT24Chain23            func(cpu *Z80)
	getT25Chain0             func(cpu *Z80)
	getT25Chain1             func(cpu *Z80)
	getT25Chain2             func(cpu *Z80)
	getT25Chain3             func(cpu *Z80)
	getT25Chain4             func(cpu *Z80)
	getT25Chain5             func(cpu *Z80)
	getT25Chain6             func(cpu *Z80)
	getT25Chain7             func(cpu *Z80)
	getT25Chain8             func(cpu *Z80)
	getT25Chain9             func(cpu *Z80)
	getT25Chain10            func(cpu *Z80)
	getT25Chain11            func(cpu *Z80)
	getT25Chain12            func(cpu *Z80)
	getT25Chain13            func(cpu *Z80)
	getT25Chain14            func(cpu *Z80)
	getT25Chain15            func(cpu *Z80)
	getT25Chain16            func(cpu *Z80)
	getT25Chain17            func(cpu *Z80)
	getT25Chain18            func(cpu *Z80)
	getT25Chain19            func(cpu *Z80)
	getT25Chain20            func(cpu *Z80)
	getT25Chain21            func(cpu *Z80)
	getT25Chain22            func(cpu *Z80)
	getT25Chain23            func(cpu *Z80)
	getT25Chain24            func(cpu *Z80)
	getT26Chain0             func(cpu *Z80)
	getT26Chain1             func(cpu *Z80)
	getT26Chain2             func(cpu *Z80)
	getT26Chain3             func(cpu *Z80)
	getT26Chain4             func(cpu *Z80)
	getT26Chain5             func(cpu *Z80)
	getT26Chain6             func(cpu *Z80)
	getT26Chain7             func(cpu *Z80)
	getT26Chain8             func(cpu *Z80)
	getT26Chain9             func(cpu *Z80)
	getT26Chain10            func(cpu *Z80)
	getT26Chain11            func(cpu *Z80)
	getT26Chain12            func(cpu *Z80)
	getT26Chain13            func(cpu *Z80)
	getT26Chain14            func(cpu *Z80)
	getT26Chain15            func(cpu *Z80)
	getT26Chain16            func(cpu *Z80)
	getT26Chain17            func(cpu *Z80)
	getT26Chain18            func(cpu *Z80)
	getT26Chain19            func(cpu *Z80)
	getT26Chain20            func(cpu *Z80)
	getT26Chain21            func(cpu *Z80)
	getT26Chain22            func(cpu *Z80)
	getT26Chain23            func(cpu *Z80)
	getT26Chain24            func(cpu *Z80)
	getT26Chain25            func(cpu *Z80)
	getT27Chain0             func(cpu *Z80)
	getT27Chain1             func(cpu *Z80)
	getT27Chain2             func(cpu *Z80)
	getT27Chain3             func(cpu *Z80)
	getT27Chain4             func(cpu *Z80)
	getT27Chain5             func(cpu *Z80)
	getT27Chain6             func(cpu *Z80)
	getT27Chain7             func(cpu *Z80)
	getT27Chain8             func(cpu *Z80)
	getT27Chain9             func(cpu *Z80)
	getT27Chain10            func(cpu *Z80)
	getT27Chain11            func(cpu *Z80)
	getT27Chain12            func(cpu *Z80)
	getT27Chain13            func(cpu *Z80)
	getT27Chain14            func(cpu *Z80)
	getT27Chain15            func(cpu *Z80)
	getT27Chain16            func(cpu *Z80)
	getT27Chain17            func(cpu *Z80)
	getT27Chain18            func(cpu *Z80)
	getT27Chain19            func(cpu *Z80)
	getT27Chain20            func(cpu *Z80)
	getT27Chain21            func(cpu *Z80)
	getT27Chain22            func(cpu *Z80)
	getT27Chain23            func(cpu *Z80)
	getT27Chain24            func(cpu *Z80)
	getT27Chain25            func(cpu *Z80)
	getT27Chain26            func(cpu *Z80)
	getT28Chain0             func(cpu *Z80)
	getT28Chain1             func(cpu *Z80)
	getT28Chain2             func(cpu *Z80)
	getT28Chain3             func(cpu *Z80)
	getT28Chain4             func(cpu *Z80)
	getT28Chain5             func(cpu *Z80)
	getT28Chain6             func(cpu *Z80)
	getT28Chain7             func(cpu *Z80)
	getT28Chain8             func(cpu *Z80)
	getT28Chain9             func(cpu *Z80)
	getT28Chain10            func(cpu *Z80)
	getT28Chain11            func(cpu *Z80)
	getT28Chain12            func(cpu *Z80)
	getT28Chain13            func(cpu *Z80)
	getT28Chain14            func(cpu *Z80)
	getT28Chain15            func(cpu *Z80)
	getT28Chain16            func(cpu *Z80)
	getT28Chain17            func(cpu *Z80)
	getT28Chain18            func(cpu *Z80)
	getT28Chain19            func(cpu *Z80)
	getT28Chain20            func(cpu *Z80)
	getT28Chain21            func(cpu *Z80)
	getT28Chain22            func(cpu *Z80)
	getT28Chain23            func(cpu *Z80)
	getT28Chain24            func(cpu *Z80)
	getT28Chain25            func(cpu *Z80)
	getT28Chain26            func(cpu *Z80)
	getT28Chain27            func(cpu *Z80)
	getT29Chain0             func(cpu *Z80)
	getT29Chain1             func(cpu *Z80)
	getT29Chain2             func(cpu *Z80)
	getT29Chain3             func(cpu *Z80)
	getT29Chain4             func(cpu *Z80)
	getT29Chain5             func(cpu *Z80)
	getT29Chain6             func(cpu *Z80)
	getT29Chain7             func(cpu *Z80)
	getT29Chain8             func(cpu *Z80)
	getT29Chain9             func(cpu *Z80)
	getT29Chain10            func(cpu *Z80)
	getT29Chain11            func(cpu *Z80)
	getT29Chain12            func(cpu *Z80)
	getT29Chain13            func(cpu *Z80)
	getT29Chain14            func(cpu *Z80)
	getT29Chain15            func(cpu *Z80)
	getT29Chain16            func(cpu *Z80)
	getT29Chain17            func(cpu *Z80)
	getT29Chain18            func(cpu *Z80)
	getT29Chain19            func(cpu *Z80)
	getT29Chain20            func(cpu *Z80)
	getT29Chain21            func(cpu *Z80)
	getT29Chain22            func(cpu *Z80)
	getT29Chain23            func(cpu *Z80)
	getT29Chain24            func(cpu *Z80)
	getT29Chain25            func(cpu *Z80)
	getT29Chain26            func(cpu *Z80)
	getT29Chain27            func(cpu *Z80)
	getT29Chain28            func(cpu *Z80)
	getT30Chain0             func(cpu *Z80)
	getT30Chain1             func(cpu *Z80)
	getT30Chain2             func(cpu *Z80)
	getT30Chain3             func(cpu *Z80)
	getT30Chain4             func(cpu *Z80)
	getT30Chain5             func(cpu *Z80)
	getT30Chain6             func(cpu *Z80)
	getT30Chain7             func(cpu *Z80)
	getT30Chain8             func(cpu *Z80)
	getT30Chain9             func(cpu *Z80)
	getT30Chain10            func(cpu *Z80)
	getT30Chain11            func(cpu *Z80)
	getT30Chain12            func(cpu *Z80)
	getT30Chain13            func(cpu *Z80)
	getT30Chain14            func(cpu *Z80)
	getT30Chain15            func(cpu *Z80)
	getT30Chain16            func(cpu *Z80)
	getT30Chain17            func(cpu *Z80)
	getT30Chain18            func(cpu *Z80)
	getT30Chain19            func(cpu *Z80)
	getT30Chain20            func(cpu *Z80)
	getT30Chain21            func(cpu *Z80)
	getT30Chain22            func(cpu *Z80)
	getT30Chain23            func(cpu *Z80)
	getT30Chain24            func(cpu *Z80)
	getT30Chain25            func(cpu *Z80)
	getT30Chain26            func(cpu *Z80)
	getT30Chain27            func(cpu *Z80)
	getT30Chain28            func(cpu *Z80)
	getT30Chain29            func(cpu *Z80)

	opsBase       *OpsBase
	opsALU        *OpsALU
	opsBlock      *OpsBlock
	opsLoad       *OpsLoad
	opsED         *OpsED
	opsCB         *OpsCB
	opsCBX        *OpsCBX
	opsJump       *OpsJump
	opsShift      *OpsShift
	opsInterrupts *OpsInterrupts
	opsIterations *OpsIterations
	opsSplit      *OpsSplit
	opsStubs      *OpsStubs
}

// NewControlUnit creates and initializes a ControlUnit with operation mappings, accessors, and mode tables.
func NewControlUnit() *ControlUnit {
	er := &ControlUnit{
		opContainer:        make(map[uintptr]string),
		opReverseContainer: make(map[string]uintptr),
		wrappers:           make(map[string]func(cpu *Z80)),
	}
	er.opsBase = NewOpsBase(er)
	er.opsALU = NewOpsALU(er)
	er.opsBlock = NewOpsBlock(er)
	er.opsLoad = NewOpsLoad(er)
	er.opsED = NewOpsED(er)
	er.opsCB = NewOpsCB(er)
	er.opsCBX = NewOpsCBX(er)
	er.opsJump = NewOpsJump(er)
	er.opsShift = NewOpsShift(er)
	er.opsInterrupts = NewOpsInterrupts(er)
	er.opsIterations = NewOpsIterations(er)
	er.opsSplit = NewOpsSplit(er)
	er.opsStubs = NewOpsStubs(er)

	// Instruction fetch / decode
	er.addOpId(er.opsBlock.InstOpINI, "instOpINI")
	er.addOpId(er.opsBase.InstOpHalt, "instOpHalt")

	// Interrupt handlers
	er.addOpId(er.opsInterrupts.InstOpNMI, "instOpNMI")
	er.addOpId(er.opsInterrupts.InstOpIRQ1, "instOpIRQ1")

	// Jump / call / return
	er.addOpId(er.opsJump.InstOpJP, "instOpJP")
	er.addOpId(er.opsJump.InstOpJR, "instOpJR")
	er.addOpId(er.opsJump.InstOpJRcc, "instOpJRcc")
	er.addOpId(er.opsJump.InstOpJPcc, "instOpJPcc")
	er.addOpId(er.opsJump.InstOpJPHL, "instOpJPHL")
	er.addOpId(er.opsJump.InstOpCALL, "instOpCALL")
	er.addOpId(er.opsJump.InstOpCALLcc, "instOpCALLcc")
	er.addOpId(er.opsJump.InstOpRET, "instOpRET")
	er.addOpId(er.opsJump.InstOpRETcc, "instOpRETcc")
	er.addOpId(er.opsJump.InstOpRETN, "instOpRETN")
	er.addOpId(er.opsJump.InstOpRETI, "instOpRETI")
	er.addOpId(er.opsJump.InstOpRST, "instOpRST")

	// Stack
	er.addOpId(er.opsALU.InstOpPUSH, "instOpPUSH")
	er.addOpId(er.opsALU.InstOpPOP, "instOpPOP")

	// Loads
	er.addOpId(er.opsLoad.InstOpLD, "instOpLD")

	// Exchanges
	er.addOpId(er.opsALU.InstOpEX, "instOpEX")
	er.addOpId(er.opsALU.InstOpEX1, "instOpEX1")
	er.addOpId(er.opsALU.InstOpEXAF, "instOpEXAF")
	er.addOpId(er.opsALU.InstOpEXAF1, "instOpEXAF1")
	er.addOpId(er.opsStubs.InstOpEXX, "instOpEXX")

	// 8-bit ALU
	er.addOpId(er.opsALU.InstOpINC, "instOpINC")
	er.addOpId(er.opsALU.InstOpDEC, "instOpDEC")

	// 16-bit arithmetic
	er.addOpId(er.opsStubs.InstOpADDHL, "instOpADDHL")
	er.addOpId(er.opsALU.InstOpADCHL, "instOpADCHL")
	er.addOpId(er.opsALU.InstOpSBC16, "instOpSBC16")

	// Shifts/rotates

	// Bit ops
	er.addOpId(er.opsShift.InstOpDAA, "instOpDAA")

	// Search
	er.addOpId(er.opsBlock.InstOpCPI, "instOpCPI")
	er.addOpId(er.opsBlock.InstOpCPD, "instOpCPD")
	er.addOpId(er.opsBlock.InstOpCPIR, "instOpCPIR")
	er.addOpId(er.opsIterations.InstOpCPIR1, "instOpCPIR1")
	er.addOpId(er.opsBlock.InstOpCPDR, "instOpCPDR")
	er.addOpId(er.opsIterations.InstOpCPDR1, "instOpCPDR1")
	er.addOpId(er.opsBlock.InstOpLDD, "instOpLDD")
	er.addOpId(er.opsBlock.InstOpLDDR, "instOpLDDR")
	er.addOpId(er.opsIterations.InstOpLDDR1, "instOpLDDR1")
	er.addOpId(er.opsBlock.InstOpLDI, "instOpLDI")
	er.addOpId(er.opsBlock.InstOpLDIR, "instOpLDIR")

	// Block I/O
	er.addOpId(er.opsBlock.InstOpINI, "instOpINI")
	er.addOpId(er.opsBlock.InstOpINIR, "instOpINIR")
	er.addOpId(er.opsIterations.InstOpINIR1, "instOpINIR1")
	er.addOpId(er.opsBlock.InstOpIND, "instOpIND")
	er.addOpId(er.opsBlock.InstOpINDR, "instOpINDR")
	er.addOpId(er.opsIterations.InstOpINDR1, "instOpINDR1")
	er.addOpId(er.opsBlock.InstOpOUTI, "instOpOUTI")
	er.addOpId(er.opsBlock.InstOpOTIR, "instOpOTIR")
	er.addOpId(er.opsIterations.InstOpOTIR1, "instOpOTIR1")
	er.addOpId(er.opsBlock.InstOpOUTD, "instOpOUTD")
	er.addOpId(er.opsBlock.InstOpOTDR, "instOpOTDR")
	er.addOpId(er.opsIterations.InstOpOTDR1, "instOpOTDR1")

	// Misc
	er.addOpId(er.opsED.InstOpNEG, "instOpNEG")
	er.addOpId(er.opsED.InstOpRRD, "instOpRRD")
	er.addOpId(er.opsED.InstOpRLDE, "instOpRLDE")
	er.addOpId(er.opsED.InstOpLDIAR, "instOpLDIAR")
	er.addOpId(er.opsBase.InstOpNOP, "instOpNOP")
	er.addOpId(er.opsBase.InstOpNOP1, "instOpNOP1")
	er.addOpId(er.opsBase.InstOpNOP2, "instOpNOP2")

	// Prefix ops
	er.addOpId(er.opsCB.InstOpCBPrefix, "instOpCBPrefix")
	er.addOpId(er.opsCBX.InstOpIndexedCBPrefix, "instOpIndexedCBPrefix")
	er.addOpId(er.opsBase.InstOpEDPrefix, "instOpEDPrefix")
	er.addOpId(er.ReturnToDispatcher, "returnToDispatcher")

	er.buildAccessor()
	// Build the mode table AFTER all accessor closures are initialized,
	// so that Get* accessors return non-nil function values.
	er.CreateModeTable()

	return er
}

// addOpId records the association between an operation pointer and its ID for forward and reverse lookup.
func (er *ControlUnit) addOpId(op interface{}, id string) {
	v := reflect.ValueOf(op)
	ptr := v.Pointer()
	er.opContainer[ptr] = id
	er.opReverseContainer[id] = ptr
}

// GetOpFn reports whether an operation function with the given ID is registered.
func (er *ControlUnit) GetOpFn(id string) bool {
	_, ok := er.opReverseContainer[id]
	return ok
}

// ReturnToDispatcher finalizes instruction state and schedules dispatch of the next opcode.
func (er *ControlUnit) ReturnToDispatcher(cpu *Z80) {
	// Compute Q latch: captures F if instruction modified flags, else 0
	if cpu.fModified || cpu.f != cpu.prevF {
		cpu.q = cpu.f
	} else {
		cpu.q = 0
	}

	cpu.atInstructionBoundary = true
	cpu.next = er.GetInstOpINI()
}

// GetReturnToDispatcher returns the ReturnToDispatcher micro-op.

// GetOpId returns the operation identifier associated with the given Z80 handler function.
func (er *ControlUnit) GetOpId(fn func(cpu *Z80)) string {
	return er.opContainer[reflect.ValueOf(fn).Pointer()]
}

// CreateOpTable initializes the opcode mode table and returns it.
func (er *ControlUnit) CreateOpTable() []func(cpu *Z80) {
	er.CreateModeTable()
	return er.modeTable
}

// CreateModeTable initializes opcode dispatch tables for base and ED-prefixed Z80 instructions.
func (er *ControlUnit) CreateModeTable() {
	if er.modeTable == nil {
		er.modeTable = make([]func(cpu *Z80), 256)
	}

	// Initialize with instOpINI as default
	for i := range er.modeTable {
		er.modeTable[i] = er.GetInstOpINI()
	}

	// Main opcodes
	er.modeTable[0x00] = er.GetInstOpNOP()
	er.modeTable[0x01] = er.GetInstOpLDHLbc()
	er.modeTable[0x02] = er.GetInstOpLDHLA()
	er.modeTable[0x03] = er.GetInstOpINC16()
	er.modeTable[0x04] = er.GetInstOpINC8Reg()
	er.modeTable[0x05] = er.GetInstOpDEC8Reg()
	er.modeTable[0x06] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x07] = er.GetInstOpRLCA()
	er.modeTable[0x08] = er.GetInstOpEXAF()
	er.modeTable[0x09] = er.GetInstOpADDHL()
	er.modeTable[0x0A] = er.GetInstOpLDAHL()
	er.modeTable[0x0B] = er.GetInstOpDEC16()
	er.modeTable[0x0C] = er.GetInstOpINC8Reg()
	er.modeTable[0x0D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x0E] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x0F] = er.GetInstOpRRCA()
	er.modeTable[0x10] = er.GetInstOpDJNZ()
	er.modeTable[0x11] = er.GetInstOpLDHLde()
	er.modeTable[0x12] = er.GetInstOpLDHLA()
	er.modeTable[0x13] = er.GetInstOpINC16()
	er.modeTable[0x14] = er.GetInstOpINC8Reg()
	er.modeTable[0x15] = er.GetInstOpDEC8Reg()
	er.modeTable[0x16] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x17] = er.GetInstOpRLA()
	er.modeTable[0x18] = er.GetInstOpJR()
	er.modeTable[0x19] = er.GetInstOpADDHL()
	er.modeTable[0x1A] = er.GetInstOpLDAHL()
	er.modeTable[0x1B] = er.GetInstOpDEC16()
	er.modeTable[0x1C] = er.GetInstOpINC8Reg()
	er.modeTable[0x1D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x1E] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x1F] = er.GetInstOpRRA()
	er.modeTable[0x20] = er.GetInstOpJRcc()
	er.modeTable[0x21] = er.GetInstOpLDHLhl()
	er.modeTable[0x22] = er.GetInstOpLDnnHL()
	er.modeTable[0x23] = er.GetInstOpINC16()
	er.modeTable[0x24] = er.GetInstOpINC8Reg()
	er.modeTable[0x25] = er.GetInstOpDEC8Reg()
	er.modeTable[0x26] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x27] = er.GetInstOpDAA()
	er.modeTable[0x28] = er.GetInstOpJRcc()
	er.modeTable[0x29] = er.GetInstOpADDHL()
	er.modeTable[0x2A] = er.GetInstOpLDHLnn()
	er.modeTable[0x2B] = er.GetInstOpDEC16()
	er.modeTable[0x2C] = er.GetInstOpINC8Reg()
	er.modeTable[0x2D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x2E] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x2F] = er.GetInstOpCPL()
	er.modeTable[0x30] = er.GetInstOpJRcc()
	er.modeTable[0x31] = er.GetInstOpLDSPnn()
	er.modeTable[0x32] = er.GetInstOpLDnnA2()
	er.modeTable[0x33] = er.GetInstOpINC16()
	er.modeTable[0x34] = er.GetInstOpINC8HL()
	er.modeTable[0x35] = er.GetInstOpDEC8HL()
	er.modeTable[0x36] = er.GetInstOpLD8ImmHL()
	er.modeTable[0x37] = er.GetInstOpSCF()
	er.modeTable[0x38] = er.GetInstOpJRcc()
	er.modeTable[0x39] = er.GetInstOpADDHL()
	er.modeTable[0x3A] = er.GetInstOpLDAIX2()
	er.modeTable[0x3B] = er.GetInstOpDEC16()
	er.modeTable[0x3C] = er.GetInstOpINC8Reg()
	er.modeTable[0x3D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x3E] = er.GetInstOpLD8ImmA()
	er.modeTable[0x3F] = er.GetInstOpCCF()
	for i := 0x40; i <= 0x7F; i++ {
		switch {
		case i == 0x76:
			er.modeTable[i] = er.GetInstOpHalt()
		case (i & 0x07) == 6:
			// LD r,(HL) / LD r,(IX+d) — register code 6 in the source field
			er.modeTable[i] = er.GetInstOpLD8HL()
		case ((i >> 3) & 0x07) == 6:
			// LD (HL),r / LD (IX+d),r — register code 6 in the destination field
			er.modeTable[i] = er.GetInstOpLD8RegHL()
		default:
			er.modeTable[i] = er.GetInstOpLD8RegReg()
		}
	}
	for op := 0x80; op <= 0xBF; op++ {
		switch (op >> 3) & 7 {
		case 0:
			er.modeTable[op] = er.GetInstOpAddA()
		case 1:
			er.modeTable[op] = er.GetInstOpAdcA()
		case 2:
			er.modeTable[op] = er.GetInstOpSubA()
		case 3:
			er.modeTable[op] = er.GetInstOpSbcA()
		case 4:
			er.modeTable[op] = er.GetInstOpAndA()
		case 5:
			er.modeTable[op] = er.GetInstOpXorA()
		case 6:
			er.modeTable[op] = er.GetInstOpOrA()
		case 7:
			er.modeTable[op] = er.GetInstOpCpA()
		}
	}
	er.modeTable[0xC0] = er.GetInstOpRETcc()
	er.modeTable[0xC1] = er.GetInstOpPOP() // 0xC1 is POP BC (PUSH BC is 0xC5)
	er.modeTable[0xC2] = er.GetInstOpJPcc()
	er.modeTable[0xC3] = er.GetInstOpJP()
	er.modeTable[0xC4] = er.GetInstOpCALLcc()
	er.modeTable[0xC5] = er.GetInstOpPUSH()
	er.modeTable[0xC6] = er.GetInstOpAddA()
	er.modeTable[0xC7] = er.GetInstOpRST()
	er.modeTable[0xC8] = er.GetInstOpRETcc()
	er.modeTable[0xC9] = er.GetInstOpRET()
	er.modeTable[0xCA] = er.GetInstOpJPcc()
	er.modeTable[0xCB] = er.GetInstOpCBPrefix()
	er.modeTable[0xCC] = er.GetInstOpCALLcc()
	er.modeTable[0xCD] = er.GetInstOpCALL()
	er.modeTable[0xCE] = er.GetInstOpAdcA()
	er.modeTable[0xCF] = er.GetInstOpRST()
	er.modeTable[0xD0] = er.GetInstOpRETcc()
	er.modeTable[0xD1] = er.GetInstOpPOP()
	er.modeTable[0xD2] = er.GetInstOpJPcc()
	er.modeTable[0xD3] = er.GetInstOpOUTn()
	er.modeTable[0xD4] = er.GetInstOpCALLcc()
	er.modeTable[0xD5] = er.GetInstOpPUSH()
	er.modeTable[0xD6] = er.GetInstOpSubA()
	er.modeTable[0xD7] = er.GetInstOpRST()
	er.modeTable[0xD8] = er.GetInstOpRETcc()
	er.modeTable[0xD9] = er.GetInstOpEXX()
	er.modeTable[0xDA] = er.GetInstOpJPcc()
	er.modeTable[0xDB] = er.GetInstOpINn()
	er.modeTable[0xDC] = er.GetInstOpCALLcc()
	er.modeTable[0xDD] = er.GetInstOpIXPrefix()
	er.modeTable[0xDE] = er.GetInstOpSbcA()
	er.modeTable[0xDF] = er.GetInstOpRST()
	er.modeTable[0xE0] = er.GetInstOpRETcc()
	er.modeTable[0xE1] = er.GetInstOpPOP()
	er.modeTable[0xE2] = er.GetInstOpJPcc()
	er.modeTable[0xE3] = er.GetInstOpEXSPHL()
	er.modeTable[0xE4] = er.GetInstOpCALLcc()
	er.modeTable[0xE5] = er.GetInstOpPUSH()
	er.modeTable[0xE6] = er.GetInstOpAndA()
	er.modeTable[0xE7] = er.GetInstOpRST()
	er.modeTable[0xE8] = er.GetInstOpRETcc()
	er.modeTable[0xE9] = er.GetInstOpJPHL()
	er.modeTable[0xEA] = er.GetInstOpJPcc()
	er.modeTable[0xEB] = er.GetInstOpEXDEHL()
	er.modeTable[0xEC] = er.GetInstOpCALLcc()
	er.modeTable[0xED] = er.GetInstOpEDPrefix()
	er.modeTable[0xEE] = er.GetInstOpXorA()
	er.modeTable[0xEF] = er.GetInstOpRST()
	er.modeTable[0xF0] = er.GetInstOpRETcc()
	er.modeTable[0xF1] = er.GetInstOpPOP()
	er.modeTable[0xF2] = er.GetInstOpJPcc()
	er.modeTable[0xF3] = er.GetInstOpDI()
	er.modeTable[0xF4] = er.GetInstOpCALLcc()
	er.modeTable[0xF5] = er.GetInstOpPUSH()
	er.modeTable[0xF6] = er.GetInstOpOrA()
	er.modeTable[0xF7] = er.GetInstOpRST()
	er.modeTable[0xF8] = er.GetInstOpRETcc()
	er.modeTable[0xF9] = er.GetInstOpLDSPHL()
	er.modeTable[0xFA] = er.GetInstOpJPcc()
	er.modeTable[0xFB] = er.GetInstOpEI()
	er.modeTable[0xFC] = er.GetInstOpCALLcc()
	er.modeTable[0xFD] = er.GetInstOpFDPrefix()
	er.modeTable[0xFE] = er.GetInstOpCpA()
	er.modeTable[0xFF] = er.GetInstOpRST()

	// ED instruction table — opcodes with dedicated micro-op chains.
	// Initialize all ED opcodes to 8 T-state NOP (undefined ED opcodes).
	for i := range er.edTable {
		er.edTable[i] = er.GetT7Chain0()
	}
	// IN r,(C)
	er.edTable[0x40] = er.GetInstOpIN()
	er.edTable[0x48] = er.GetInstOpIN()
	er.edTable[0x50] = er.GetInstOpIN()
	er.edTable[0x58] = er.GetInstOpIN()
	er.edTable[0x60] = er.GetInstOpIN()
	er.edTable[0x68] = er.GetInstOpIN()
	er.edTable[0x70] = er.GetInstOpIN() // IN F,(C) (undocumented, flags only)
	er.edTable[0x78] = er.GetInstOpIN()
	// OUT (C),r
	er.edTable[0x41] = er.GetInstOpOUT()
	er.edTable[0x49] = er.GetInstOpOUT()
	er.edTable[0x51] = er.GetInstOpOUT()
	er.edTable[0x59] = er.GetInstOpOUT()
	er.edTable[0x61] = er.GetInstOpOUT()
	er.edTable[0x69] = er.GetInstOpOUT()
	er.edTable[0x71] = er.GetInstOpOUT() // OUT (C),0 (undocumented)
	er.edTable[0x79] = er.GetInstOpOUT()
	// NEG (0x44-0x7C, every 8th)
	for op := 0x44; op <= 0x7C; op += 8 {
		er.edTable[op] = er.GetInstOpNEG()
	}
	// RETN / RETI
	er.edTable[0x45] = er.GetInstOpRETN()
	er.edTable[0x4D] = er.GetInstOpRETI()
	er.edTable[0x55] = er.GetInstOpRETN()
	er.edTable[0x5D] = er.GetInstOpRETN()
	er.edTable[0x65] = er.GetInstOpRETN()
	er.edTable[0x6D] = er.GetInstOpRETN()
	er.edTable[0x75] = er.GetInstOpRETN()
	er.edTable[0x7D] = er.GetInstOpRETI()
	// IM 0/1/2 (8 T-states)
	er.edTable[0x46] = er.GetInstOpIM0()
	er.edTable[0x4E] = er.GetInstOpIM0()
	er.edTable[0x66] = er.GetInstOpIM0()
	er.edTable[0x6E] = er.GetInstOpIM0()
	er.edTable[0x56] = er.GetInstOpIM1()
	er.edTable[0x76] = er.GetInstOpIM1()
	er.edTable[0x5E] = er.GetInstOpIM2()
	er.edTable[0x7E] = er.GetInstOpIM2()
	// LD I,A / LD R,A
	er.edTable[0x47] = er.GetInstOpLDIAR()
	er.edTable[0x4F] = er.GetInstOpLDIAR()
	// LD A,I / LD A,R
	er.edTable[0x57] = er.GetInstOpLDAI()
	er.edTable[0x5F] = er.GetInstOpLDAI()
	// RRD / RLD
	er.edTable[0x67] = er.GetInstOpRRD()
	er.edTable[0x6F] = er.GetInstOpRLDE()
	// ADC HL,rr (BC=0x4A, DE=0x5A, HL=0x6A, SP=0x7A)
	er.edTable[0x4A] = er.GetInstOpADCHL()
	er.edTable[0x5A] = er.GetInstOpADCHL()
	er.edTable[0x6A] = er.GetInstOpADCHL()
	er.edTable[0x7A] = er.GetInstOpADCHL()
	// SBC HL,rr (BC=0x42, DE=0x52, HL=0x62, SP=0x72)
	er.edTable[0x42] = er.GetInstOpSBC16()
	er.edTable[0x52] = er.GetInstOpSBC16()
	er.edTable[0x62] = er.GetInstOpSBC16()
	er.edTable[0x72] = er.GetInstOpSBC16()
	// LD (nn),rr (ED 43/53/63/73)
	er.edTable[0x43] = er.GetInstOpEDLDnnrr()
	er.edTable[0x53] = er.GetInstOpEDLDnnrr()
	er.edTable[0x63] = er.GetInstOpEDLDnnrr()
	er.edTable[0x73] = er.GetInstOpEDLDnnrr()
	// LD rr,(nn) (ED 4B/5B/6B/7B)
	er.edTable[0x4B] = er.GetInstOpEDLDrrnn()
	er.edTable[0x5B] = er.GetInstOpEDLDrrnn()
	er.edTable[0x6B] = er.GetInstOpEDLDrrnn()
	er.edTable[0x7B] = er.GetInstOpEDLDrrnn()
	// Block transfer instructions (ED A0-BF)
	er.edTable[0xA0] = er.GetInstOpLDI()
	er.edTable[0xA1] = er.GetInstOpCPI()
	er.edTable[0xA2] = er.GetInstOpEDINI()
	er.edTable[0xA3] = er.GetInstOpOUTI()
	er.edTable[0xA8] = er.GetInstOpLDD()
	er.edTable[0xA9] = er.GetInstOpCPD()
	er.edTable[0xAA] = er.GetInstOpIND()
	er.edTable[0xAB] = er.GetInstOpOUTD()
	er.edTable[0xB0] = er.GetInstOpLDIR()
	er.edTable[0xB1] = er.GetInstOpCPIR()
	er.edTable[0xB2] = er.GetInstOpINIR()
	er.edTable[0xB3] = er.GetInstOpOTIR()
	er.edTable[0xB8] = er.GetInstOpLDDR()
	er.edTable[0xB9] = er.GetInstOpCPDR()
	er.edTable[0xBA] = er.GetInstOpINDR()
	er.edTable[0xBB] = er.GetInstOpOTDR()
}

// GetModeTable returns the Z80 handler function for the mode table entry at index r.
func (er *ControlUnit) GetModeTable(r uint8) func(cpu *Z80) {
	return er.modeTable[r]
}

// GetEdTable returns the ED-prefixed opcode handler for the specified opcode index.
func (er *ControlUnit) GetEdTable(r uint8) func(cpu *Z80) {
	return er.edTable[r]
}

// GetInstOpINI returns the initial instruction operation handler used to dispatch the next instruction.
func (er *ControlUnit) GetInstOpINI() func(cpu *Z80) {
	return er.getInstOpINI
}

// GetInstOpHalt returns the instruction operation handler used to halt the CPU.
func (er *ControlUnit) GetInstOpHalt() func(cpu *Z80) {
	return er.getInstOpHalt
}

// GetInstOpNOP returns the operation handler for the NOP instruction.
func (er *ControlUnit) GetInstOpNOP() func(cpu *Z80) {
	return er.getInstOpNOP
}

// GetInstOpNOP1 returns the micro-operation used for the first idle cycle of a NOP instruction.
func (er *ControlUnit) GetInstOpNOP1() func(cpu *Z80) {
	return er.getInstOpNOP1
}

// GetInstOpNOP2 returns the cached operation handler for the second NOP T-state.
func (er *ControlUnit) GetInstOpNOP2() func(cpu *Z80) {
	return er.getInstOpNOP2
}

func (er *ControlUnit) GetInstOpNMI() func(cpu *Z80) {
	return er.getInstOpNMI
}

func (er *ControlUnit) GetInstOpIRQ0() func(cpu *Z80) {
	return er.getInstOpIRQ0
}

func (er *ControlUnit) GetInstOpIRQ1() func(cpu *Z80) {
	return er.getInstOpIRQ1
}

func (er *ControlUnit) GetInstOpIRQ2() func(cpu *Z80) {
	return er.getInstOpIRQ2
}

// GetInstOpJR returns the instruction operation handler for JR.
func (er *ControlUnit) GetInstOpJR() func(cpu *Z80) {
	return er.getInstOpJR
}

// GetInstOpJRcc returns the instruction operation handler for conditional relative jumps.
func (er *ControlUnit) GetInstOpJRcc() func(cpu *Z80) {
	return er.getInstOpJRcc
}

// GetInstOpJP returns the operation handler for JP instructions.
func (er *ControlUnit) GetInstOpJP() func(cpu *Z80) {
	return er.getInstOpJP
}

// GetInstOpJPcc returns the instruction operation handler for conditional JP instructions.
func (er *ControlUnit) GetInstOpJPcc() func(cpu *Z80) {
	return er.getInstOpJPcc
}

// GetInstOpCALL returns the CALL instruction operation handler used by the control unit.
func (er *ControlUnit) GetInstOpCALL() func(cpu *Z80) {
	return er.getInstOpCALL
}

// GetInstOpCALLcc returns the operation handler for conditional CALL instructions.
func (er *ControlUnit) GetInstOpCALLcc() func(cpu *Z80) {
	return er.getInstOpCALLcc
}

// GetInstOpRET returns the operation handler for the RET instruction.
func (er *ControlUnit) GetInstOpRET() func(cpu *Z80) {
	return er.getInstOpRET
}

// GetInstOpRETN returns the operation handler for the Z80 RETN instruction.
func (er *ControlUnit) GetInstOpRETN() func(cpu *Z80) {
	return er.getInstOpRETN
}

// GetInstOpRETcc returns the instruction operation handler for conditional RET instructions.
func (er *ControlUnit) GetInstOpRETcc() func(cpu *Z80) {
	return er.getInstOpRETcc
}

// GetInstOpRETI returns the RETI instruction operation handler.
func (er *ControlUnit) GetInstOpRETI() func(cpu *Z80) {
	return er.getInstOpRETI
}

// GetInstOpRST returns the handler used to execute the Z80 RST instruction.
func (er *ControlUnit) GetInstOpRST() func(cpu *Z80) {
	return er.getInstOpRST
}

// GetInstOpPUSH returns the instruction operation handler for PUSH.
func (er *ControlUnit) GetInstOpPUSH() func(cpu *Z80) {
	return er.getInstOpPUSH
}

// GetInstOpPOP returns the instruction operation handler for POP.
func (er *ControlUnit) GetInstOpPOP() func(cpu *Z80) {
	return er.getInstOpPOP
}

// GetInstOpLDSPHL returns the handler for the LD SP,HL instruction.
func (er *ControlUnit) GetInstOpLDSPHL() func(cpu *Z80) {
	return er.getInstOpLDSPHL
}

// GetInstOpLDSPnn returns the instruction operation handler for loading SP with a 16-bit immediate value.
func (er *ControlUnit) GetInstOpLDSPnn() func(cpu *Z80) {
	return er.getInstOpLDSPnn
}

// GetInstOpLDAI returns the instruction operation handler for LD A,I.
func (er *ControlUnit) GetInstOpLDAI() func(cpu *Z80) {
	return er.getInstOpLDAI
}

// GetInstOpEXAF returns the handler for the EX AF, AF' instruction operation.
func (er *ControlUnit) GetInstOpEXAF() func(cpu *Z80) {
	return er.getInstOpEXAF
}

// GetInstOpEXX returns the instruction operation handler for EXX opcodes.
func (er *ControlUnit) GetInstOpEXX() func(cpu *Z80) {
	return er.getInstOpEXX
}

// GetInstOpINC8Reg returns the instruction operation handler for incrementing an 8-bit register.
func (er *ControlUnit) GetInstOpINC8Reg() func(cpu *Z80) {
	return er.getInstOpINC8Reg
}

// GetInstOpINC8HL returns the handler for incrementing the 8-bit value stored at the address in HL.
func (er *ControlUnit) GetInstOpINC8HL() func(cpu *Z80) {
	return er.getInstOpINC8HL
}

// GetInstOpDEC8Reg returns the handler for the Z80 DEC r instruction on an 8-bit register.
func (er *ControlUnit) GetInstOpDEC8Reg() func(cpu *Z80) {
	return er.getInstOpDEC8Reg
}

// GetInstOpDEC8HL returns the instruction operation handler for DEC (HL).
func (er *ControlUnit) GetInstOpDEC8HL() func(cpu *Z80) {
	return er.getInstOpDEC8HL
}

// GetInstOpLD8ImmA returns the instruction operation handler for the LD8ImmA operation.
func (er *ControlUnit) GetInstOpLD8ImmA() func(cpu *Z80) {
	return er.getInstOpLD8ImmA
}

// GetInstOpLD8ImmReg returns the handler for loading an 8-bit immediate value into a register.
func (er *ControlUnit) GetInstOpLD8ImmReg() func(cpu *Z80) {
	return er.getInstOpLD8ImmReg
}

// GetInstOpLD8RegReg returns the LD 8-bit register-to-register instruction operation handler.
func (er *ControlUnit) GetInstOpLD8RegReg() func(cpu *Z80) {
	return er.getInstOpLD8RegReg
}

// GetInstOpLD8ImmHL returns the operation handler for loading an 8-bit immediate value into memory at HL.
func (er *ControlUnit) GetInstOpLD8ImmHL() func(cpu *Z80) {
	return er.getInstOpLD8ImmHL
}

// GetInstOpLD8HL returns the handler for 8-bit LD operations involving the memory address in HL.
func (er *ControlUnit) GetInstOpLD8HL() func(cpu *Z80) {
	return er.getInstOpLD8HL
}

// GetInstOpLD8RegHL returns the handler for loading an 8-bit register from the memory address in HL.
func (er *ControlUnit) GetInstOpLD8RegHL() func(cpu *Z80) {
	return er.getInstOpLD8RegHL
}

// GetInstOpLDAHL returns the instruction operation handler for LDAHL.
func (er *ControlUnit) GetInstOpLDAHL() func(cpu *Z80) {
	return er.getInstOpLDAHL
}

// GetInstOpLDHLA returns the instruction operation handler for LD (HL), A.
func (er *ControlUnit) GetInstOpLDHLA() func(cpu *Z80) {
	return er.getInstOpLDHLA
}

// GetInstOpLDAIX returns the handler for the LDA IX instruction operation.
func (er *ControlUnit) GetInstOpLDAIX() func(cpu *Z80) {
	return er.getInstOpLDAIX
}

// GetInstOpLDHLAIX returns the operation handler for the LD (HL),A instruction variant using IX.
func (er *ControlUnit) GetInstOpLDHLAIX() func(cpu *Z80) {
	return er.getInstOpLDHLAIX
}

// GetInstOpLDnnHL returns the instruction operation handler for LD (nn),HL.
func (er *ControlUnit) GetInstOpLDnnHL() func(cpu *Z80) {
	return er.getInstOpLDnnHL
}

// GetInstOpLDHLnn returns the handler for the LD HL,nn instruction.
func (er *ControlUnit) GetInstOpLDHLnn() func(cpu *Z80) {
	return er.getInstOpLDHLnn
}

// GetInstOpLDnnA2 returns the instruction handler for LD (nn), A.
func (er *ControlUnit) GetInstOpLDnnA2() func(cpu *Z80) {
	return er.getInstOpLDnnA2
}

// GetInstOpLDAIX2 returns the instruction operation function for the LDAIX2 opcode.
func (er *ControlUnit) GetInstOpLDAIX2() func(cpu *Z80) {
	return er.getInstOpLDAIX2
}

// GetInstOpLDAHLD returns the operation handler for the LD A,(HL) instruction.
func (er *ControlUnit) GetInstOpLDAHLD() func(cpu *Z80) {
	return er.getInstOpLDAHLD
}

// GetInstOpADDHL returns the handler for the Z80 ADD HL instruction operation.
func (er *ControlUnit) GetInstOpADDHL() func(cpu *Z80) {
	return er.getInstOpADDHL
}

// GetInstOpNEG returns the operation handler for the Z80 NEG instruction.
func (er *ControlUnit) GetInstOpNEG() func(cpu *Z80) {
	return er.getInstOpNEG
}

// GetInstOpRRD returns the RRD instruction operation handler used by the control unit.
func (er *ControlUnit) GetInstOpRRD() func(cpu *Z80) {
	return er.getInstOpRRD
}

// GetInstOpRLDE returns the instruction operation handler for RL (DE).
func (er *ControlUnit) GetInstOpRLDE() func(cpu *Z80) {
	return er.getInstOpRLDE
}

// GetInstOpEDLDnnrr returns the instruction operation handler for ED-prefixed LD (nn),rr instructions.
func (er *ControlUnit) GetInstOpEDLDnnrr() func(cpu *Z80) {
	return er.getInstOpEDLDnnrr
}

// GetInstOpEDLDrrnn returns the instruction handler for ED-prefixed LD rr,nn operations.
func (er *ControlUnit) GetInstOpEDLDrrnn() func(cpu *Z80) {
	return er.getInstOpEDLDrrnn
}

// GetInstOpLDIAR returns the instruction operation handler for LDIAR.
func (er *ControlUnit) GetInstOpLDIAR() func(cpu *Z80) {
	return er.getInstOpLDIAR
}

// GetInstOpIN returns the handler for IN instruction operations.
func (er *ControlUnit) GetInstOpIN() func(cpu *Z80) {
	return er.getInstOpIN
}

// GetInstOpOUT returns the handler used to execute OUT instruction operations.
func (er *ControlUnit) GetInstOpOUT() func(cpu *Z80) {
	return er.getInstOpOUT
}

// GetInstOpOUTn returns the instruction handler for the OUT (n),A operation.
func (er *ControlUnit) GetInstOpOUTn() func(cpu *Z80) {
	return er.getInstOpOUTn
}

// GetInstOpINn returns the operation handler for the Z80 IN (n) instruction.
func (er *ControlUnit) GetInstOpINn() func(cpu *Z80) {
	return er.getInstOpINn
}

// GetInstOpIM0 returns the instruction operation handler for interrupt mode 0.
func (er *ControlUnit) GetInstOpIM0() func(cpu *Z80) {
	return er.getInstOpIM0
}

// GetInstOpIM1 returns the instruction operation handler for IM 1 interrupt mode.
func (er *ControlUnit) GetInstOpIM1() func(cpu *Z80) {
	return er.getInstOpIM1
}

// GetInstOpIM2 returns the instruction operation handler for IM 2.
func (er *ControlUnit) GetInstOpIM2() func(cpu *Z80) {
	return er.getInstOpIM2
}

// GetInstOpDJNZ returns the DJNZ instruction operation handler.
func (er *ControlUnit) GetInstOpDJNZ() func(cpu *Z80) {
	return er.getInstOpDJNZ
}

// GetInstOpCBPrefix returns the instruction operation handler for CB-prefixed opcodes.
func (er *ControlUnit) GetInstOpCBPrefix() func(cpu *Z80) {
	return er.getInstOpCBPrefix
}

// GetInstOpEDPrefix returns the handler for ED-prefixed Z80 instruction opcodes.
func (er *ControlUnit) GetInstOpEDPrefix() func(cpu *Z80) {
	return er.getInstOpEDPrefix
}

// GetInstOpIXPrefix returns the instruction operation handler for the IX prefix.
func (er *ControlUnit) GetInstOpIXPrefix() func(cpu *Z80) {
	return er.getInstOpIXPrefix
}

// GetInstOpFDPrefix returns the instruction operation handler for the FD prefix.
func (er *ControlUnit) GetInstOpFDPrefix() func(cpu *Z80) {
	return er.getInstOpFDPrefix
}

// GetInstOpDI returns the instruction operation handler for DI.
func (er *ControlUnit) GetInstOpDI() func(cpu *Z80) {
	return er.getInstOpDI
}

// GetInstOpEI returns the operation handler for the EI instruction.
func (er *ControlUnit) GetInstOpEI() func(cpu *Z80) {
	return er.getInstOpEI
}

// GetInstOpDAA returns the operation handler for the DAA instruction.
func (er *ControlUnit) GetInstOpDAA() func(cpu *Z80) {
	return er.getInstOpDAA
}

// GetInstOpDEC16 returns the instruction operation handler for 16-bit decrement operations.
func (er *ControlUnit) GetInstOpDEC16() func(cpu *Z80) {
	return er.getInstOpDEC16
}

// GetInstOpEXDEHL returns the instruction handler for exchanging the DE and HL register pairs.
func (er *ControlUnit) GetInstOpEXDEHL() func(cpu *Z80) {
	return er.getInstOpEXDEHL
}

// GetInstOpEXSPHL returns the instruction operation handler for EX (SP),HL.
func (er *ControlUnit) GetInstOpEXSPHL() func(cpu *Z80) {
	return er.getInstOpEXSPHL
}

// GetInstOpINC16 returns the handler for the Z80 16-bit increment instruction.
func (er *ControlUnit) GetInstOpINC16() func(cpu *Z80) {
	return er.getInstOpINC16
}

// GetInstOpJPHL returns the instruction operation handler for JP (HL).
func (er *ControlUnit) GetInstOpJPHL() func(cpu *Z80) {
	return er.getInstOpJPHL
}

// GetInstOpSCF returns the operation handler for the SCF instruction.
func (er *ControlUnit) GetInstOpSCF() func(cpu *Z80) {
	return er.getInstOpSCF
}

// GetInstOpCPL returns the instruction operation handler for the CPL instruction.
func (er *ControlUnit) GetInstOpCPL() func(cpu *Z80) {
	return er.getInstOpCPL
}

// GetInstOpCCF returns the instruction operation handler for CCF.
func (er *ControlUnit) GetInstOpCCF() func(cpu *Z80) {
	return er.getInstOpCCF
}

// GetInstOpAddA returns the instruction operation handler for ADD A.
func (er *ControlUnit) GetInstOpAddA() func(cpu *Z80) {
	return er.getInstOpAddA
}

// GetInstOpAdcA returns the instruction operation handler for ADC A.
func (er *ControlUnit) GetInstOpAdcA() func(cpu *Z80) {
	return er.getInstOpAdcA
}

// GetInstOpSubA returns the instruction operation handler for subtracting from register A.
func (er *ControlUnit) GetInstOpSubA() func(cpu *Z80) {
	return er.getInstOpSubA
}

// GetInstOpSbcA returns the operation handler for SBC A instructions.
func (er *ControlUnit) GetInstOpSbcA() func(cpu *Z80) {
	return er.getInstOpSbcA
}

// GetInstOpAndA returns the instruction operation and A-register handler.
func (er *ControlUnit) GetInstOpAndA() func(cpu *Z80) {
	return er.getInstOpAndA
}

// GetInstOpXorA returns the operation handler for the Z80 XOR A instruction.
func (er *ControlUnit) GetInstOpXorA() func(cpu *Z80) {
	return er.getInstOpXorA
}

// GetInstOpOrA returns the instruction operation handler for OR with register A.
func (er *ControlUnit) GetInstOpOrA() func(cpu *Z80) {
	return er.getInstOpOrA
}

// GetInstOpCpA returns the handler for the CP A instruction operation.
func (er *ControlUnit) GetInstOpCpA() func(cpu *Z80) {
	return er.getInstOpCpA
}

// GetInstOpRLCA returns the handler for the Z80 RLCA instruction.
func (er *ControlUnit) GetInstOpRLCA() func(cpu *Z80) {
	return er.getInstOpRLCA
}

// GetInstOpRRCA returns the handler for the Z80 RRCA instruction.
func (er *ControlUnit) GetInstOpRRCA() func(cpu *Z80) {
	return er.getInstOpRRCA
}

// GetInstOpRLA returns the operation handler for the Z80 RLA instruction.
func (er *ControlUnit) GetInstOpRLA() func(cpu *Z80) {
	return er.getInstOpRLA
}

// GetInstOpRRA returns the operation handler for the RRA instruction.
func (er *ControlUnit) GetInstOpRRA() func(cpu *Z80) {
	return er.getInstOpRRA
}

// GetCB1 returns the control callback for the next CB-prefixed instruction step.
func (er *ControlUnit) GetCB1() func(cpu *Z80) {
	return er.getCB1
}

// GetCB2Reg returns the control-unit step that writes a CB-prefixed result back to a register.
func (er *ControlUnit) GetCB2Reg() func(cpu *Z80) {
	return er.getCB2Reg
}

// GetCB2Mem returns the control step that writes a CB-prefixed result back to memory.
func (er *ControlUnit) GetCB2Mem() func(cpu *Z80) {
	return er.getCB2Mem
}

// GetCBX1 returns the first indexed CB-prefix micro-op handler.
func (er *ControlUnit) GetCBX1() func(cpu *Z80) {
	return er.getCBX1
}

// GetCBX2 returns the control step for the indexed CB write-back phase.
func (er *ControlUnit) GetCBX2() func(cpu *Z80) {
	return er.getCBX2
}

// GetCBX3 returns the CBX3 execution handler for use with a Z80 CPU.
func (er *ControlUnit) GetCBX3() func(cpu *Z80) {
	return er.getCBX3
}

// GetCBX4 returns the CBX4 control step for continuing DD/FD CB instruction padding.
func (er *ControlUnit) GetCBX4() func(cpu *Z80) {
	return er.getCBX4
}

// GetInstOpIndexedCBPrefix returns the operation handler for DD/FD CB indexed-bit instruction prefixes.
func (er *ControlUnit) GetInstOpIndexedCBPrefix() func(cpu *Z80) {
	return er.getInstOpIndexedCBPrefix
}

// GetInstOpIndexWait1 returns the first wait-state handler for indexed instruction dispatch.
func (er *ControlUnit) GetInstOpIndexWait1() func(cpu *Z80) {
	return er.getInstOpIndexWait1
}

// GetInstOpIndexWait2 returns the micro-op handler for the second index-prefix wait state.
func (er *ControlUnit) GetInstOpIndexWait2() func(cpu *Z80) {
	return er.getInstOpIndexWait2
}

// GetInstOpIndexWait3 returns the third wait-state micro-operation for indexed instruction prefixes.
func (er *ControlUnit) GetInstOpIndexWait3() func(cpu *Z80) {
	return er.getInstOpIndexWait3
}

// GetInstOpLDHLbc returns the operation handler for the LD HL,(BC) instruction.
func (er *ControlUnit) GetInstOpLDHLbc() func(cpu *Z80) {
	return er.getInstOpLDHLbc
}

// GetInstOpLDHLde returns the instruction operation handler for LD HL, DE.
func (er *ControlUnit) GetInstOpLDHLde() func(cpu *Z80) {
	return er.getInstOpLDHLde
}

// GetInstOpLDHLhl returns the operation handler for the LDHLhl instruction.
func (er *ControlUnit) GetInstOpLDHLhl() func(cpu *Z80) {
	return er.getInstOpLDHLhl
}

// GetInstOpADCHL returns the instruction operation handler for ADC HL.
func (er *ControlUnit) GetInstOpADCHL() func(cpu *Z80) {
	return er.getInstOpADCHL
}

// GetInstOpSBC16 returns the SBC 16-bit instruction operation handler.
func (er *ControlUnit) GetInstOpSBC16() func(cpu *Z80) {
	return er.getInstOpSBC16
}

// GetInstOpLDI returns the instruction operation handler for the Z80 LDI instruction.
func (er *ControlUnit) GetInstOpLDI() func(cpu *Z80) {
	return er.getInstOpLDI
}

// GetInstOpLDD returns the operation handler for the Z80 LDD instruction.
func (er *ControlUnit) GetInstOpLDD() func(cpu *Z80) {
	return er.getInstOpLDD
}

// GetInstOpLDIR returns the instruction operation handler for the Z80 LDIR instruction.
func (er *ControlUnit) GetInstOpLDIR() func(cpu *Z80) {
	return er.getInstOpLDIR
}

// GetInstOpLDDR returns the cached operation handler for the Z80 LDDR instruction.
func (er *ControlUnit) GetInstOpLDDR() func(cpu *Z80) {
	return er.getInstOpLDDR
}

// GetInstOpCPI returns the callback used to determine instruction operation CPI for a CPU.
func (er *ControlUnit) GetInstOpCPI() func(cpu *Z80) {
	return er.getInstOpCPI
}

// GetInstOpCPD returns the CPD instruction operation handler.
func (er *ControlUnit) GetInstOpCPD() func(cpu *Z80) {
	return er.getInstOpCPD
}

// GetInstOpCPIR returns the operation handler for the Z80 CPIR instruction.
func (er *ControlUnit) GetInstOpCPIR() func(cpu *Z80) {
	return er.getInstOpCPIR
}

// GetInstOpCPDR returns the operation handler for the Z80 CPDR instruction.
func (er *ControlUnit) GetInstOpCPDR() func(cpu *Z80) {
	return er.getInstOpCPDR
}

// GetInstOpIND returns the instruction operation handler for IND operations.
func (er *ControlUnit) GetInstOpIND() func(cpu *Z80) {
	return er.getInstOpIND
}

// GetInstOpINIR returns the instruction operation handler for the Z80 INIR instruction.
func (er *ControlUnit) GetInstOpINIR() func(cpu *Z80) {
	return er.getInstOpINIR
}

// GetInstOpINDR returns the instruction operation handler for INDR.
func (er *ControlUnit) GetInstOpINDR() func(cpu *Z80) {
	return er.getInstOpINDR
}

// GetInstOpEDINI returns the cached instruction handler for the ED-prefixed INI operation.
func (er *ControlUnit) GetInstOpEDINI() func(cpu *Z80) {
	return er.getInstOpEDINI
}

// GetInstOpOUTI returns the operation handler for the Z80 OUTI instruction.
func (er *ControlUnit) GetInstOpOUTI() func(cpu *Z80) {
	return er.getInstOpOUTI
}

// GetInstOpOUTD returns the OUTD instruction operation handler.
func (er *ControlUnit) GetInstOpOUTD() func(cpu *Z80) {
	return er.getInstOpOUTD
}

// GetInstOpOTIR returns the operation handler for the Z80 OTIR instruction.
func (er *ControlUnit) GetInstOpOTIR() func(cpu *Z80) {
	return er.getInstOpOTIR
}

// GetInstOpOTDR returns the OTDR instruction operation handler for the control unit.
func (er *ControlUnit) GetInstOpOTDR() func(cpu *Z80) {
	return er.getInstOpOTDR
}

// buildAccessor initializes cached instruction and timing accessor closures to avoid getter allocations.
func (er *ControlUnit) buildAccessor() {
	er.getInstOpINI = er.opsBlock.InstOpINI
	er.getInstOpHalt = er.opsBase.InstOpHalt
	er.getInstOpNOP = er.opsBase.InstOpNOP
	er.getInstOpNOP1 = er.opsBase.InstOpNOP1
	er.getInstOpNOP2 = er.opsBase.InstOpNOP2
	er.getInstOpNMI = er.opsInterrupts.InstOpNMI
	er.getInstOpIRQ0 = er.opsInterrupts.InstOpIRQ0
	er.getInstOpIRQ1 = er.opsInterrupts.InstOpIRQ1
	er.getInstOpIRQ2 = er.opsInterrupts.InstOpIRQ2
	er.getInstOpJR = er.opsJump.InstOpJR
	er.getInstOpJRcc = er.opsJump.InstOpJRcc
	er.getInstOpJP = er.opsJump.InstOpJP
	er.getInstOpJPcc = er.opsJump.InstOpJPcc
	er.getInstOpCALL = er.opsJump.InstOpCALL
	er.getInstOpCALLcc = er.opsJump.InstOpCALLcc
	er.getInstOpRET = er.opsJump.InstOpRET
	er.getInstOpRETN = er.opsJump.InstOpRETN
	er.getInstOpRETcc = er.opsJump.InstOpRETcc
	er.getInstOpRETI = er.opsJump.InstOpRETI
	er.getInstOpRST = er.opsJump.InstOpRST
	er.getInstOpPUSH = er.opsALU.InstOpPUSH
	er.getInstOpPOP = er.opsALU.InstOpPOP
	er.getInstOpLDSPHL = er.opsLoad.InstOpLDSPHL
	er.getInstOpLDSPnn = er.opsLoad.InstOpLDSPnn
	er.getInstOpLDAI = er.opsED.InstOpLDAI
	er.getInstOpEXAF = er.opsALU.InstOpEXAF
	er.getInstOpEXX = er.opsStubs.InstOpEXX
	er.getInstOpINC8Reg = er.opsSplit.InstOpINC8Reg
	er.getInstOpINC8HL = er.opsSplit.InstOpINC8HL
	er.getInstOpDEC8Reg = er.opsSplit.InstOpDEC8Reg
	er.getInstOpDEC8HL = er.opsSplit.InstOpDEC8HL
	er.getInstOpLD8ImmA = er.opsSplit.InstOpLD8ImmA
	er.getInstOpLD8ImmReg = er.opsSplit.InstOpLD8ImmReg
	er.getInstOpLD8RegReg = er.opsSplit.InstOpLD8RegReg
	er.getInstOpLD8ImmHL = er.opsSplit.InstOpLD8ImmHL
	er.getInstOpLD8HL = er.opsSplit.InstOpLD8HL
	er.getInstOpLD8RegHL = er.opsSplit.InstOpLD8RegHL
	er.getInstOpLDAHL = er.opsSplit.InstOpLDAHL
	er.getInstOpLDHLA = er.opsSplit.InstOpLDHLA
	er.getInstOpLDAIX = er.opsSplit.InstOpLDAIX
	er.getInstOpLDHLAIX = er.opsSplit.InstOpLDHLAIX
	er.getInstOpLDnnHL = er.opsSplit.InstOpLDnnHL
	er.getInstOpLDHLnn = er.opsSplit.InstOpLDHLnn
	er.getInstOpLDnnA2 = er.opsSplit.InstOpLDnnA2
	er.getInstOpLDAIX2 = er.opsSplit.InstOpLDAIX2
	er.getInstOpLDAHLD = er.opsSplit.InstOpLDnnA
	er.getInstOpADDHL = er.opsStubs.InstOpADDHL
	er.getInstOpNEG = er.opsED.InstOpNEG
	er.getInstOpRRD = er.opsED.InstOpRRD
	er.getInstOpRLDE = er.opsED.InstOpRLDE
	er.getInstOpEDLDnnrr = er.opsED.InstOpEDLDnnrr
	er.getInstOpEDLDrrnn = er.opsED.InstOpEDLDrrnn
	er.getInstOpLDIAR = er.opsED.InstOpLDIAR
	er.getInstOpIN = er.opsED.InstOpIN
	er.getInstOpOUT = er.opsED.InstOpOUT
	er.getInstOpOUTn = er.opsStubs.InstOpOUTn
	er.getInstOpINn = er.opsStubs.InstOpINn
	er.getInstOpIM0 = er.opsED.InstOpIM0
	er.getInstOpIM1 = er.opsED.InstOpIM1
	er.getInstOpIM2 = er.opsED.InstOpIM2
	er.getInstOpDJNZ = er.opsJump.InstOpDJNZ
	er.getInstOpCBPrefix = er.opsCB.InstOpCBPrefix
	er.getInstOpEDPrefix = er.opsBase.InstOpEDPrefix
	er.getInstOpIXPrefix = er.opsBase.InstOpIXPrefix
	er.getInstOpFDPrefix = er.opsBase.InstOpFDPrefix
	er.getInstOpDI = er.opsStubs.InstOpDI
	er.getInstOpEI = er.opsStubs.InstOpEI
	er.getInstOpDAA = er.opsShift.InstOpDAA
	er.getInstOpDEC16 = er.opsALU.InstOpDEC16
	er.getInstOpEXDEHL = er.opsStubs.InstOpEXDEHL
	er.getInstOpEXSPHL = er.opsStubs.InstOpEXSPHL
	er.getInstOpINC16 = er.opsALU.InstOpINC16
	er.getInstOpJPHL = er.opsJump.InstOpJPHL
	er.getInstOpSCF = er.opsShift.InstOpSCF
	er.getInstOpCPL = er.opsShift.InstOpCPL
	er.getInstOpCCF = er.opsShift.InstOpCCF
	er.getInstOpAddA = er.opsALU.InstOpAddA
	er.getInstOpAdcA = er.opsALU.InstOpAdcA
	er.getInstOpSubA = er.opsALU.InstOpSubA
	er.getInstOpSbcA = er.opsALU.InstOpSbcA
	er.getInstOpAndA = er.opsALU.InstOpAndA
	er.getInstOpXorA = er.opsALU.InstOpXorA
	er.getInstOpOrA = er.opsALU.InstOpOrA
	er.getInstOpCpA = er.opsALU.InstOpCpA
	er.getInstOpRLCA = er.opsALU.InstOpRLCA
	er.getInstOpRRCA = er.opsALU.InstOpRRCA
	er.getInstOpRLA = er.opsALU.InstOpRLA
	er.getInstOpRRA = er.opsALU.InstOpRRA
	er.getCB1 = er.opsCB.CB1
	er.getCB2Reg = er.opsCB.CB2Reg
	er.getCB2Mem = er.opsCB.CB2Mem
	er.getCBX1 = er.opsCBX.CBX1
	er.getCBX2 = er.opsCBX.CBX2
	er.getCBX3 = er.opsCBX.CBX3
	er.getCBX4 = er.opsCBX.CBX4
	er.getInstOpIndexedCBPrefix = er.opsCBX.InstOpIndexedCBPrefix
	er.getInstOpIndexWait1 = er.opsBase.InstOpIndexWait1
	er.getInstOpIndexWait2 = er.opsBase.InstOpIndexWait2
	er.getInstOpIndexWait3 = er.opsBase.InstOpIndexWait3
	er.getInstOpLDHLbc = er.opsSplit.InstOpLDHLbc
	er.getInstOpLDHLde = er.opsSplit.InstOpLDHLde
	er.getInstOpLDHLhl = er.opsSplit.InstOpLDHLhl
	er.getInstOpADCHL = er.opsALU.InstOpADCHL
	er.getInstOpSBC16 = er.opsALU.InstOpSBC16
	er.getInstOpLDI = er.opsBlock.InstOpLDI
	er.getInstOpLDD = er.opsBlock.InstOpLDD
	er.getInstOpLDIR = er.opsBlock.InstOpLDIR
	er.getInstOpLDDR = er.opsBlock.InstOpLDDR
	er.getInstOpCPI = er.opsBlock.InstOpCPI
	er.getInstOpCPD = er.opsBlock.InstOpCPD
	er.getInstOpCPIR = er.opsBlock.InstOpCPIR
	er.getInstOpCPDR = er.opsBlock.InstOpCPDR
	er.getInstOpIND = er.opsBlock.InstOpIND
	er.getInstOpINIR = er.opsBlock.InstOpINIR
	er.getInstOpINDR = er.opsBlock.InstOpINDR
	er.getInstOpEDINI = er.opsBlock.InstOpEDINI
	er.getInstOpOUTI = er.opsBlock.InstOpOUTI
	er.getInstOpOUTD = er.opsBlock.InstOpOUTD
	er.getInstOpOTIR = er.opsBlock.InstOpOTIR
	er.getInstOpOTDR = er.opsBlock.InstOpOTDR

	er.getT1Chain0 = er.T1Chain0
	er.getT2Chain0 = er.T2Chain0
	er.getT2Chain1 = er.T2Chain1
	er.getT3Chain0 = er.T3Chain0
	er.getT3Chain1 = er.T3Chain1
	er.getT3Chain2 = er.T3Chain2
	er.getT4Chain0 = er.T4Chain0
	er.getT4Chain1 = er.T4Chain1
	er.getT4Chain2 = er.T4Chain2
	er.getT4Chain3 = er.T4Chain3
	er.getT5Chain0 = er.T5Chain0
	er.getT5Chain1 = er.T5Chain1
	er.getT5Chain2 = er.T5Chain2
	er.getT5Chain3 = er.T5Chain3
	er.getT5Chain4 = er.T5Chain4
	er.getT6Chain0 = er.T6Chain0
	er.getT6Chain1 = er.T6Chain1
	er.getT6Chain2 = er.T6Chain2
	er.getT6Chain3 = er.T6Chain3
	er.getT6Chain4 = er.T6Chain4
	er.getT6Chain5 = er.T6Chain5
	er.getT7Chain0 = er.T7Chain0
	er.getT7Chain1 = er.T7Chain1
	er.getT7Chain2 = er.T7Chain2
	er.getT7Chain3 = er.T7Chain3
	er.getT7Chain4 = er.T7Chain4
	er.getT7Chain5 = er.T7Chain5
	er.getT7Chain6 = er.T7Chain6
	er.getT8Chain0 = er.T8Chain0
	er.getT8Chain1 = er.T8Chain1
	er.getT8Chain2 = er.T8Chain2
	er.getT8Chain3 = er.T8Chain3
	er.getT8Chain4 = er.T8Chain4
	er.getT8Chain5 = er.T8Chain5
	er.getT8Chain6 = er.T8Chain6
	er.getT8Chain7 = er.T8Chain7
	er.getT9Chain0 = er.T9Chain0
	er.getT9Chain1 = er.T9Chain1
	er.getT9Chain2 = er.T9Chain2
	er.getT9Chain3 = er.T9Chain3
	er.getT9Chain4 = er.T9Chain4
	er.getT9Chain5 = er.T9Chain5
	er.getT9Chain6 = er.T9Chain6
	er.getT9Chain7 = er.T9Chain7
	er.getT9Chain8 = er.T9Chain8
	er.getT10Chain0 = er.T10Chain0
	er.getT10Chain1 = er.T10Chain1
	er.getT10Chain2 = er.T10Chain2
	er.getT10Chain3 = er.T10Chain3
	er.getT10Chain4 = er.T10Chain4
	er.getT10Chain5 = er.T10Chain5
	er.getT10Chain6 = er.T10Chain6
	er.getT10Chain7 = er.T10Chain7
	er.getT10Chain8 = er.T10Chain8
	er.getT10Chain9 = er.T10Chain9
	er.getT11Chain0 = er.T11Chain0
	er.getT11Chain1 = er.T11Chain1
	er.getT11Chain2 = er.T11Chain2
	er.getT11Chain3 = er.T11Chain3
	er.getT11Chain4 = er.T11Chain4
	er.getT11Chain5 = er.T11Chain5
	er.getT11Chain6 = er.T11Chain6
	er.getT11Chain7 = er.T11Chain7
	er.getT11Chain8 = er.T11Chain8
	er.getT11Chain9 = er.T11Chain9
	er.getT11Chain10 = er.T11Chain10
	er.getT12Chain0 = er.T12Chain0
	er.getT12Chain1 = er.T12Chain1
	er.getT12Chain2 = er.T12Chain2
	er.getT12Chain3 = er.T12Chain3
	er.getT12Chain4 = er.T12Chain4
	er.getT12Chain5 = er.T12Chain5
	er.getT12Chain6 = er.T12Chain6
	er.getT12Chain7 = er.T12Chain7
	er.getT12Chain8 = er.T12Chain8
	er.getT12Chain9 = er.T12Chain9
	er.getT12Chain10 = er.T12Chain10
	er.getT12Chain11 = er.T12Chain11
	er.getT13Chain0 = er.T13Chain0
	er.getT13Chain1 = er.T13Chain1
	er.getT13Chain2 = er.T13Chain2
	er.getT13Chain3 = er.T13Chain3
	er.getT13Chain4 = er.T13Chain4
	er.getT13Chain5 = er.T13Chain5
	er.getT13Chain6 = er.T13Chain6
	er.getT13Chain7 = er.T13Chain7
	er.getT13Chain8 = er.T13Chain8
	er.getT13Chain9 = er.T13Chain9
	er.getT13Chain10 = er.T13Chain10
	er.getT13Chain11 = er.T13Chain11
	er.getT13Chain12 = er.T13Chain12
	er.getT14Chain0 = er.T14Chain0
	er.getT14Chain1 = er.T14Chain1
	er.getT14Chain2 = er.T14Chain2
	er.getT14Chain3 = er.T14Chain3
	er.getT14Chain4 = er.T14Chain4
	er.getT14Chain5 = er.T14Chain5
	er.getT14Chain6 = er.T14Chain6
	er.getT14Chain7 = er.T14Chain7
	er.getT14Chain8 = er.T14Chain8
	er.getT14Chain9 = er.T14Chain9
	er.getT14Chain10 = er.T14Chain10
	er.getT14Chain11 = er.T14Chain11
	er.getT14Chain12 = er.T14Chain12
	er.getT14Chain13 = er.T14Chain13
	er.getT15Chain0 = er.T15Chain0
	er.getT15Chain1 = er.T15Chain1
	er.getT15Chain2 = er.T15Chain2
	er.getT15Chain3 = er.T15Chain3
	er.getT15Chain4 = er.T15Chain4
	er.getT15Chain5 = er.T15Chain5
	er.getT15Chain6 = er.T15Chain6
	er.getT15Chain7 = er.T15Chain7
	er.getT15Chain8 = er.T15Chain8
	er.getT15Chain9 = er.T15Chain9
	er.getT15Chain10 = er.T15Chain10
	er.getT15Chain11 = er.T15Chain11
	er.getT15Chain12 = er.T15Chain12
	er.getT15Chain13 = er.T15Chain13
	er.getT15Chain14 = er.T15Chain14
	er.getT16Chain0 = er.T16Chain0
	er.getT16Chain1 = er.T16Chain1
	er.getT16Chain2 = er.T16Chain2
	er.getT16Chain3 = er.T16Chain3
	er.getT16Chain4 = er.T16Chain4
	er.getT16Chain5 = er.T16Chain5
	er.getT16Chain6 = er.T16Chain6
	er.getT16Chain7 = er.T16Chain7
	er.getT16Chain8 = er.T16Chain8
	er.getT16Chain9 = er.T16Chain9
	er.getT16Chain10 = er.T16Chain10
	er.getT16Chain11 = er.T16Chain11
	er.getT16Chain12 = er.T16Chain12
	er.getT16Chain13 = er.T16Chain13
	er.getT16Chain14 = er.T16Chain14
	er.getT16Chain15 = er.T16Chain15
	er.getT17Chain0 = er.T17Chain0
	er.getT17Chain1 = er.T17Chain1
	er.getT17Chain2 = er.T17Chain2
	er.getT17Chain3 = er.T17Chain3
	er.getT17Chain4 = er.T17Chain4
	er.getT17Chain5 = er.T17Chain5
	er.getT17Chain6 = er.T17Chain6
	er.getT17Chain7 = er.T17Chain7
	er.getT17Chain8 = er.T17Chain8
	er.getT17Chain9 = er.T17Chain9
	er.getT17Chain10 = er.T17Chain10
	er.getT17Chain11 = er.T17Chain11
	er.getT17Chain12 = er.T17Chain12
	er.getT17Chain13 = er.T17Chain13
	er.getT17Chain14 = er.T17Chain14
	er.getT17Chain15 = er.T17Chain15
	er.getT17Chain16 = er.T17Chain16
	er.getT18Chain0 = er.T18Chain0
	er.getT18Chain1 = er.T18Chain1
	er.getT18Chain2 = er.T18Chain2
	er.getT18Chain3 = er.T18Chain3
	er.getT18Chain4 = er.T18Chain4
	er.getT18Chain5 = er.T18Chain5
	er.getT18Chain6 = er.T18Chain6
	er.getT18Chain7 = er.T18Chain7
	er.getT18Chain8 = er.T18Chain8
	er.getT18Chain9 = er.T18Chain9
	er.getT18Chain10 = er.T18Chain10
	er.getT18Chain11 = er.T18Chain11
	er.getT18Chain12 = er.T18Chain12
	er.getT18Chain13 = er.T18Chain13
	er.getT18Chain14 = er.T18Chain14
	er.getT18Chain15 = er.T18Chain15
	er.getT18Chain16 = er.T18Chain16
	er.getT18Chain17 = er.T18Chain17
	er.getT19Chain0 = er.T19Chain0
	er.getT19Chain1 = er.T19Chain1
	er.getT19Chain2 = er.T19Chain2
	er.getT19Chain3 = er.T19Chain3
	er.getT19Chain4 = er.T19Chain4
	er.getT19Chain5 = er.T19Chain5
	er.getT19Chain6 = er.T19Chain6
	er.getT19Chain7 = er.T19Chain7
	er.getT19Chain8 = er.T19Chain8
	er.getT19Chain9 = er.T19Chain9
	er.getT19Chain10 = er.T19Chain10
	er.getT19Chain11 = er.T19Chain11
	er.getT19Chain12 = er.T19Chain12
	er.getT19Chain13 = er.T19Chain13
	er.getT19Chain14 = er.T19Chain14
	er.getT19Chain15 = er.T19Chain15
	er.getT19Chain16 = er.T19Chain16
	er.getT19Chain17 = er.T19Chain17
	er.getT19Chain18 = er.T19Chain18
	er.getT20Chain0 = er.T20Chain0
	er.getT20Chain1 = er.T20Chain1
	er.getT20Chain2 = er.T20Chain2
	er.getT20Chain3 = er.T20Chain3
	er.getT20Chain4 = er.T20Chain4
	er.getT20Chain5 = er.T20Chain5
	er.getT20Chain6 = er.T20Chain6
	er.getT20Chain7 = er.T20Chain7
	er.getT20Chain8 = er.T20Chain8
	er.getT20Chain9 = er.T20Chain9
	er.getT20Chain10 = er.T20Chain10
	er.getT20Chain11 = er.T20Chain11
	er.getT20Chain12 = er.T20Chain12
	er.getT20Chain13 = er.T20Chain13
	er.getT20Chain14 = er.T20Chain14
	er.getT20Chain15 = er.T20Chain15
	er.getT20Chain16 = er.T20Chain16
	er.getT20Chain17 = er.T20Chain17
	er.getT20Chain18 = er.T20Chain18
	er.getT20Chain19 = er.T20Chain19
	er.getT21Chain0 = er.T21Chain0
	er.getT21Chain1 = er.T21Chain1
	er.getT21Chain2 = er.T21Chain2
	er.getT21Chain3 = er.T21Chain3
	er.getT21Chain4 = er.T21Chain4
	er.getT21Chain5 = er.T21Chain5
	er.getT21Chain6 = er.T21Chain6
	er.getT21Chain7 = er.T21Chain7
	er.getT21Chain8 = er.T21Chain8
	er.getT21Chain9 = er.T21Chain9
	er.getT21Chain10 = er.T21Chain10
	er.getT21Chain11 = er.T21Chain11
	er.getT21Chain12 = er.T21Chain12
	er.getT21Chain13 = er.T21Chain13
	er.getT21Chain14 = er.T21Chain14
	er.getT21Chain15 = er.T21Chain15
	er.getT21Chain16 = er.T21Chain16
	er.getT21Chain17 = er.T21Chain17
	er.getT21Chain18 = er.T21Chain18
	er.getT21Chain19 = er.T21Chain19
	er.getT21Chain20 = er.T21Chain20
	er.getT22Chain0 = er.T22Chain0
	er.getT22Chain1 = er.T22Chain1
	er.getT22Chain2 = er.T22Chain2
	er.getT22Chain3 = er.T22Chain3
	er.getT22Chain4 = er.T22Chain4
	er.getT22Chain5 = er.T22Chain5
	er.getT22Chain6 = er.T22Chain6
	er.getT22Chain7 = er.T22Chain7
	er.getT22Chain8 = er.T22Chain8
	er.getT22Chain9 = er.T22Chain9
	er.getT22Chain10 = er.T22Chain10
	er.getT22Chain11 = er.T22Chain11
	er.getT22Chain12 = er.T22Chain12
	er.getT22Chain13 = er.T22Chain13
	er.getT22Chain14 = er.T22Chain14
	er.getT22Chain15 = er.T22Chain15
	er.getT22Chain16 = er.T22Chain16
	er.getT22Chain17 = er.T22Chain17
	er.getT22Chain18 = er.T22Chain18
	er.getT22Chain19 = er.T22Chain19
	er.getT22Chain20 = er.T22Chain20
	er.getT22Chain21 = er.T22Chain21
	er.getT23Chain0 = er.T23Chain0
	er.getT23Chain1 = er.T23Chain1
	er.getT23Chain2 = er.T23Chain2
	er.getT23Chain3 = er.T23Chain3
	er.getT23Chain4 = er.T23Chain4
	er.getT23Chain5 = er.T23Chain5
	er.getT23Chain6 = er.T23Chain6
	er.getT23Chain7 = er.T23Chain7
	er.getT23Chain8 = er.T23Chain8
	er.getT23Chain9 = er.T23Chain9
	er.getT23Chain10 = er.T23Chain10
	er.getT23Chain11 = er.T23Chain11
	er.getT23Chain12 = er.T23Chain12
	er.getT23Chain13 = er.T23Chain13
	er.getT23Chain14 = er.T23Chain14
	er.getT23Chain15 = er.T23Chain15
	er.getT23Chain16 = er.T23Chain16
	er.getT23Chain17 = er.T23Chain17
	er.getT23Chain18 = er.T23Chain18
	er.getT23Chain19 = er.T23Chain19
	er.getT23Chain20 = er.T23Chain20
	er.getT23Chain21 = er.T23Chain21
	er.getT23Chain22 = er.T23Chain22
	er.getT24Chain0 = er.T24Chain0
	er.getT24Chain1 = er.T24Chain1
	er.getT24Chain2 = er.T24Chain2
	er.getT24Chain3 = er.T24Chain3
	er.getT24Chain4 = er.T24Chain4
	er.getT24Chain5 = er.T24Chain5
	er.getT24Chain6 = er.T24Chain6
	er.getT24Chain7 = er.T24Chain7
	er.getT24Chain8 = er.T24Chain8
	er.getT24Chain9 = er.T24Chain9
	er.getT24Chain10 = er.T24Chain10
	er.getT24Chain11 = er.T24Chain11
	er.getT24Chain12 = er.T24Chain12
	er.getT24Chain13 = er.T24Chain13
	er.getT24Chain14 = er.T24Chain14
	er.getT24Chain15 = er.T24Chain15
	er.getT24Chain16 = er.T24Chain16
	er.getT24Chain17 = er.T24Chain17
	er.getT24Chain18 = er.T24Chain18
	er.getT24Chain19 = er.T24Chain19
	er.getT24Chain20 = er.T24Chain20
	er.getT24Chain21 = er.T24Chain21
	er.getT24Chain22 = er.T24Chain22
	er.getT24Chain23 = er.T24Chain23
	er.getT25Chain0 = er.T25Chain0
	er.getT25Chain1 = er.T25Chain1
	er.getT25Chain2 = er.T25Chain2
	er.getT25Chain3 = er.T25Chain3
	er.getT25Chain4 = er.T25Chain4
	er.getT25Chain5 = er.T25Chain5
	er.getT25Chain6 = er.T25Chain6
	er.getT25Chain7 = er.T25Chain7
	er.getT25Chain8 = er.T25Chain8
	er.getT25Chain9 = er.T25Chain9
	er.getT25Chain10 = er.T25Chain10
	er.getT25Chain11 = er.T25Chain11
	er.getT25Chain12 = er.T25Chain12
	er.getT25Chain13 = er.T25Chain13
	er.getT25Chain14 = er.T25Chain14
	er.getT25Chain15 = er.T25Chain15
	er.getT25Chain16 = er.T25Chain16
	er.getT25Chain17 = er.T25Chain17
	er.getT25Chain18 = er.T25Chain18
	er.getT25Chain19 = er.T25Chain19
	er.getT25Chain20 = er.T25Chain20
	er.getT25Chain21 = er.T25Chain21
	er.getT25Chain22 = er.T25Chain22
	er.getT25Chain23 = er.T25Chain23
	er.getT25Chain24 = er.T25Chain24
	er.getT26Chain0 = er.T26Chain0
	er.getT26Chain1 = er.T26Chain1
	er.getT26Chain2 = er.T26Chain2
	er.getT26Chain3 = er.T26Chain3
	er.getT26Chain4 = er.T26Chain4
	er.getT26Chain5 = er.T26Chain5
	er.getT26Chain6 = er.T26Chain6
	er.getT26Chain7 = er.T26Chain7
	er.getT26Chain8 = er.T26Chain8
	er.getT26Chain9 = er.T26Chain9
	er.getT26Chain10 = er.T26Chain10
	er.getT26Chain11 = er.T26Chain11
	er.getT26Chain12 = er.T26Chain12
	er.getT26Chain13 = er.T26Chain13
	er.getT26Chain14 = er.T26Chain14
	er.getT26Chain15 = er.T26Chain15
	er.getT26Chain16 = er.T26Chain16
	er.getT26Chain17 = er.T26Chain17
	er.getT26Chain18 = er.T26Chain18
	er.getT26Chain19 = er.T26Chain19
	er.getT26Chain20 = er.T26Chain20
	er.getT26Chain21 = er.T26Chain21
	er.getT26Chain22 = er.T26Chain22
	er.getT26Chain23 = er.T26Chain23
	er.getT26Chain24 = er.T26Chain24
	er.getT26Chain25 = er.T26Chain25
	er.getT27Chain0 = er.T27Chain0
	er.getT27Chain1 = er.T27Chain1
	er.getT27Chain2 = er.T27Chain2
	er.getT27Chain3 = er.T27Chain3
	er.getT27Chain4 = er.T27Chain4
	er.getT27Chain5 = er.T27Chain5
	er.getT27Chain6 = er.T27Chain6
	er.getT27Chain7 = er.T27Chain7
	er.getT27Chain8 = er.T27Chain8
	er.getT27Chain9 = er.T27Chain9
	er.getT27Chain10 = er.T27Chain10
	er.getT27Chain11 = er.T27Chain11
	er.getT27Chain12 = er.T27Chain12
	er.getT27Chain13 = er.T27Chain13
	er.getT27Chain14 = er.T27Chain14
	er.getT27Chain15 = er.T27Chain15
	er.getT27Chain16 = er.T27Chain16
	er.getT27Chain17 = er.T27Chain17
	er.getT27Chain18 = er.T27Chain18
	er.getT27Chain19 = er.T27Chain19
	er.getT27Chain20 = er.T27Chain20
	er.getT27Chain21 = er.T27Chain21
	er.getT27Chain22 = er.T27Chain22
	er.getT27Chain23 = er.T27Chain23
	er.getT27Chain24 = er.T27Chain24
	er.getT27Chain25 = er.T27Chain25
	er.getT27Chain26 = er.T27Chain26
	er.getT28Chain0 = er.T28Chain0
	er.getT28Chain1 = er.T28Chain1
	er.getT28Chain2 = er.T28Chain2
	er.getT28Chain3 = er.T28Chain3
	er.getT28Chain4 = er.T28Chain4
	er.getT28Chain5 = er.T28Chain5
	er.getT28Chain6 = er.T28Chain6
	er.getT28Chain7 = er.T28Chain7
	er.getT28Chain8 = er.T28Chain8
	er.getT28Chain9 = er.T28Chain9
	er.getT28Chain10 = er.T28Chain10
	er.getT28Chain11 = er.T28Chain11
	er.getT28Chain12 = er.T28Chain12
	er.getT28Chain13 = er.T28Chain13
	er.getT28Chain14 = er.T28Chain14
	er.getT28Chain15 = er.T28Chain15
	er.getT28Chain16 = er.T28Chain16
	er.getT28Chain17 = er.T28Chain17
	er.getT28Chain18 = er.T28Chain18
	er.getT28Chain19 = er.T28Chain19
	er.getT28Chain20 = er.T28Chain20
	er.getT28Chain21 = er.T28Chain21
	er.getT28Chain22 = er.T28Chain22
	er.getT28Chain23 = er.T28Chain23
	er.getT28Chain24 = er.T28Chain24
	er.getT28Chain25 = er.T28Chain25
	er.getT28Chain26 = er.T28Chain26
	er.getT28Chain27 = er.T28Chain27
	er.getT29Chain0 = er.T29Chain0
	er.getT29Chain1 = er.T29Chain1
	er.getT29Chain2 = er.T29Chain2
	er.getT29Chain3 = er.T29Chain3
	er.getT29Chain4 = er.T29Chain4
	er.getT29Chain5 = er.T29Chain5
	er.getT29Chain6 = er.T29Chain6
	er.getT29Chain7 = er.T29Chain7
	er.getT29Chain8 = er.T29Chain8
	er.getT29Chain9 = er.T29Chain9
	er.getT29Chain10 = er.T29Chain10
	er.getT29Chain11 = er.T29Chain11
	er.getT29Chain12 = er.T29Chain12
	er.getT29Chain13 = er.T29Chain13
	er.getT29Chain14 = er.T29Chain14
	er.getT29Chain15 = er.T29Chain15
	er.getT29Chain16 = er.T29Chain16
	er.getT29Chain17 = er.T29Chain17
	er.getT29Chain18 = er.T29Chain18
	er.getT29Chain19 = er.T29Chain19
	er.getT29Chain20 = er.T29Chain20
	er.getT29Chain21 = er.T29Chain21
	er.getT29Chain22 = er.T29Chain22
	er.getT29Chain23 = er.T29Chain23
	er.getT29Chain24 = er.T29Chain24
	er.getT29Chain25 = er.T29Chain25
	er.getT29Chain26 = er.T29Chain26
	er.getT29Chain27 = er.T29Chain27
	er.getT29Chain28 = er.T29Chain28
	er.getT30Chain0 = er.T30Chain0
	er.getT30Chain1 = er.T30Chain1
	er.getT30Chain2 = er.T30Chain2
	er.getT30Chain3 = er.T30Chain3
	er.getT30Chain4 = er.T30Chain4
	er.getT30Chain5 = er.T30Chain5
	er.getT30Chain6 = er.T30Chain6
	er.getT30Chain7 = er.T30Chain7
	er.getT30Chain8 = er.T30Chain8
	er.getT30Chain9 = er.T30Chain9
	er.getT30Chain10 = er.T30Chain10
	er.getT30Chain11 = er.T30Chain11
	er.getT30Chain12 = er.T30Chain12
	er.getT30Chain13 = er.T30Chain13
	er.getT30Chain14 = er.T30Chain14
	er.getT30Chain15 = er.T30Chain15
	er.getT30Chain16 = er.T30Chain16
	er.getT30Chain17 = er.T30Chain17
	er.getT30Chain18 = er.T30Chain18
	er.getT30Chain19 = er.T30Chain19
	er.getT30Chain20 = er.T30Chain20
	er.getT30Chain21 = er.T30Chain21
	er.getT30Chain22 = er.T30Chain22
	er.getT30Chain23 = er.T30Chain23
	er.getT30Chain24 = er.T30Chain24
	er.getT30Chain25 = er.T30Chain25
	er.getT30Chain26 = er.T30Chain26
	er.getT30Chain27 = er.T30Chain27
	er.getT30Chain28 = er.T30Chain28
	er.getT30Chain29 = er.T30Chain29
}
