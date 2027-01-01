package mos6522

// PCR control modes for CA2 (PCR bits 3..1) and CB2 (PCR bits 7..5).
const (
	pcrC2InNeg            = 0 // 000: Input, negative active edge, flag cleared on port access
	pcrC2InNegIndependent = 1 // 001: Input, negative active edge, independent interrupt (not cleared on port access)
	pcrC2InPos            = 2 // 010: Input, positive active edge, flag cleared on port access
	pcrC2InPosIndependent = 3 // 011: Input, positive active edge, independent interrupt (not cleared on port access)
	pcrC2OutHandshake     = 4 // 100: Handshake output (LOW on ORA R/W or ORB W; HIGH on active CA1/CB1 edge)
	pcrC2OutPulse         = 5 // 101: Pulse output (LOW for 1 Phi2 cycle following ORA R/W or ORB W)
	pcrC2OutManualLow     = 6 // 110: Manual output LOW
	pcrC2OutManualHigh    = 7 // 111: Manual output HIGH
)

// isC2OutputMode reports whether mode configures a C2 control line as an output.
//
//go:nosplit
func isC2OutputMode(mode uint8) bool {
	return (mode & 0x04) != 0
}

// isC2IndependentMode reports whether mode configures C2 as an independent interrupt input.
//
//go:nosplit
func isC2IndependentMode(mode uint8) bool {
	return mode == pcrC2InNegIndependent || mode == pcrC2InPosIndependent
}

// ca2Mode returns the CA2 control mode encoded in PCR bits 1 through 3.
//
//go:nosplit
func (v *VIA) ca2Mode() uint8 {
	return (v.pcr >> 1) & 0x07
}

// cb2Mode returns the CB2 control mode encoded in PCR bits 7-5.
//
//go:nosplit
func (v *VIA) cb2Mode() uint8 {
	return (v.pcr >> 5) & 0x07
}

// srMode returns the shift register mode encoded in ACR bits 4:2.
//
//go:nosplit
func (v *VIA) srMode() uint8 {
	return (v.acr >> 2) & 0x07
}

// driveCA2 sets the CA2 output level and notifies the socket writer when present.
//
//go:nosplit
func (v *VIA) driveCA2(level bool) {
	v.ca2Out = level
	if v.socketWriteCA2 != nil {
		v.socketWriteCA2(level)
	}
}

// driveCB2 sets the CB2 output level and notifies the attached socket writer when present.
//
//go:nosplit
func (v *VIA) driveCB2(level bool) {
	v.cb2Out = level
	if v.socketWriteCB2 != nil {
		v.socketWriteCB2(level)
	}
}

// applyPCRControlOutputs updates CA2 and (when SR is disabled) CB2 output levels after a PCR or ACR mode change,
// releasing lines high and resynchronizing edge-detector references when transitioning from output to input mode.
func (v *VIA) applyPCRControlOutputs(prevCA2Mode, prevCB2Mode uint8, srWasActive bool) {
	ca2Mode := v.ca2Mode()
	switch ca2Mode {
	case pcrC2OutManualLow:
		v.ca2PulsePending = false
		v.driveCA2(false)
	case pcrC2OutManualHigh:
		v.ca2PulsePending = false
		v.driveCA2(true)
	case pcrC2OutHandshake, pcrC2OutPulse:
		if !isC2OutputMode(prevCA2Mode) || prevCA2Mode == pcrC2OutManualLow {
			v.ca2PulsePending = false
			v.driveCA2(true)
		}
	default:
		v.ca2PulsePending = false
		if isC2OutputMode(prevCA2Mode) {
			// Release CA2 output driver high before sampling CA2 as an input.
			v.driveCA2(true)
			if v.socketReadCA2 != nil {
				v.lastCA2 = v.socketReadCA2()
			}
		}
	}

	// Shift Register overrides CB2 whenever ACR[4:2] != 0.
	if v.srMode() != srModeDisabled {
		v.cb2PulsePending = false
		return
	}

	cb2Mode := v.cb2Mode()
	switch cb2Mode {
	case pcrC2OutManualLow:
		v.cb2PulsePending = false
		v.driveCB2(false)
	case pcrC2OutManualHigh:
		v.cb2PulsePending = false
		v.driveCB2(true)
	case pcrC2OutHandshake, pcrC2OutPulse:
		if srWasActive || !isC2OutputMode(prevCB2Mode) || prevCB2Mode == pcrC2OutManualLow {
			v.cb2PulsePending = false
			v.driveCB2(true)
		}
	default:
		v.cb2PulsePending = false
		if srWasActive || isC2OutputMode(prevCB2Mode) {
			// Release CB2 output driver high before sampling CB2 as an input.
			v.driveCB2(true)
			if v.socketReadCB2 != nil {
				v.lastCB2 = v.socketReadCB2()
			}
		}
	}
}

// onPortAHandshakeAccess applies MOS 6522 handshake semantics on a CPU Read OR Write of ORA/IRA ($01, NOT $0F):
// clears IFR bit 1 (CA1) and non-independent IFR bit 0 (CA2), and triggers CA2 handshake/pulse output if configured.
func (v *VIA) onPortAHandshakeAccess() {
	clearMask := uint8(ifrCA1)
	if !isC2IndependentMode(v.ca2Mode()) {
		clearMask |= ifrCA2
	}
	v.clearIFR(clearMask)

	switch v.ca2Mode() {
	case pcrC2OutHandshake:
		v.driveCA2(false)
	case pcrC2OutPulse:
		v.ca2PulsePending = true
		v.driveCA2(false)
	}
}

// onPortBHandshakeAccess applies MOS 6522 handshake semantics on a CPU Read or Write of ORB/IRB ($00):
// both Read and Write clear IFR bit 4 (CB1) and non-independent IFR bit 3 (CB2),
// whereas CB2 handshake (100) and 1-cycle pulse (101) outputs trigger ONLY on a Write to ORB ($00).
func (v *VIA) onPortBHandshakeAccess(isWrite bool) {
	clearMask := uint8(ifrCB1)
	if !isC2IndependentMode(v.cb2Mode()) {
		clearMask |= ifrCB2
	}
	v.clearIFR(clearMask)

	if isWrite && v.srMode() == srModeDisabled {
		switch v.cb2Mode() {
		case pcrC2OutHandshake:
			v.driveCB2(false)
		case pcrC2OutPulse:
			v.cb2PulsePending = true
			v.driveCB2(false)
		}
	}
}

// readPortAPins computes the live electrical pad level on Port A (ORA outputs combined with external input pins).
//
//go:nosplit
func (v *VIA) readPortAPins() uint8 {
	extA := uint8(0xff)
	if v.socketReadPortA != nil {
		extA = v.socketReadPortA()
	}
	return (v.pra & v.ddra) | (extA & ^v.ddra)
}

// ReadPortAValue returns the value seen by a CPU read of IRA ($01) or IRA_NH ($0F).
// On MOS 6522 silicon, Port A uses a transparent 8-bit pad latch that stays transparent while
// !(ACR[0] && IFR[CA1]) and freezes across all 8 bits while ACR[0]=1 and IFR[CA1]=1.
func (v *VIA) ReadPortAValue() uint8 {
	if (v.acr&acrPALatch) == 0 || (v.ifr&ifrCA1) == 0 {
		v.iraLatch = v.readPortAPins()
	}
	return v.iraLatch
}

// readExternalPortB fetches the live external pin levels on Port B.
//
//go:nosplit
func (v *VIA) readExternalPortB() uint8 {
	if v.socketReadPortB != nil {
		return v.socketReadPortB()
	}
	return 0xff
}

// readPortBValue returns the value seen by a CPU read of IRB ($00).
// Unlike Port A, MOS 6522 Port B always reads output bits directly from ORB (prb & ddrb) and uses
// the input latch (when ACR[1]=1 and IFR[CB1]=1) or live external pins ONLY for input bits (~ddrb).
// When ACR[7]=1, Timer 1's PB7 output flip-flop overrides bit 7 regardless of DDRB[7].
func (v *VIA) readPortBValue() uint8 {
	if (v.acr&acrPBLatch) == 0 || (v.ifr&ifrCB1) == 0 {
		v.irbLatch = v.readExternalPortB()
	}
	val := (v.prb & v.ddrb) | (v.irbLatch & ^v.ddrb)
	if (v.acr & acrT1PB7Enable) != 0 {
		if v.t1PB7 {
			val |= bit7
		} else {
			val &^= bit7
		}
	}
	return val
}

// stepControlLines processes 1-cycle CA2/CB2 pulse restoration, samples CA1/CA2/CB1/CB2 edges once per Phi2 cycle,
// updates Port A & B input latches on active edges when latching is enabled, restores handshake outputs on active C1 edges,
// and returns whether an external CB1 rising edge occurred during this cycle (for SR external clock modes 3 & 7).
//
//go:nosplit
func (v *VIA) stepControlLines() bool {
	// Complete any 1-cycle Phi2 pulse output started on the previous cycle.
	if v.ca2PulsePending {
		v.ca2PulsePending = false
		if v.ca2Mode() == pcrC2OutPulse {
			v.driveCA2(true)
		}
	}
	if v.cb2PulsePending {
		v.cb2PulsePending = false
		if v.srMode() == srModeDisabled && v.cb2Mode() == pcrC2OutPulse {
			v.driveCB2(true)
		}
	}

	// CA1
	currentCA1 := false
	if v.socketReadCA1 != nil {
		currentCA1 = v.socketReadCA1()
	}
	ca1Rising := currentCA1 && !v.lastCA1
	ca1Falling := !currentCA1 && v.lastCA1
	v.lastCA1 = currentCA1

	if ((v.pcr&bit0) == 0 && ca1Falling) || ((v.pcr&bit0) != 0 && ca1Rising) {
		// Capture Port A pads on the active CA1 edge only if latching is enabled and not already frozen by an unread CA1 flag.
		if (v.acr&acrPALatch) != 0 && (v.ifr&ifrCA1) == 0 {
			v.iraLatch = v.readPortAPins()
		}
		v.setIFR(ifrCA1)
		if v.ca2Mode() == pcrC2OutHandshake {
			v.driveCA2(true)
		}
	} else if (v.acr&acrPALatch) == 0 || (v.ifr&ifrCA1) == 0 {
		// While the latch is transparent (ACR[0]=0) or not frozen by an unread CA1 flag,
		// keep tracking the live Port A pad levels so a subsequent read sees them.
		v.iraLatch = v.readPortAPins()
	}

	// CA2 (when configured as input, PCR[3] = 0)
	if v.socketReadCA2 != nil {
		currentCA2 := v.socketReadCA2()
		ca2Rising := currentCA2 && !v.lastCA2
		ca2Falling := !currentCA2 && v.lastCA2
		v.lastCA2 = currentCA2

		if ca2Mode := v.ca2Mode(); !isC2OutputMode(ca2Mode) {
			ca2PosEdge := (ca2Mode & 0x02) != 0
			if (!ca2PosEdge && ca2Falling) || (ca2PosEdge && ca2Rising) {
				v.setIFR(ifrCA2)
			}
		}
	}

	// CB1
	srMode := v.srMode()
	extCB1Rising := false
	if !IsInternalClockMode(srMode) {
		currentCB1 := false
		if v.socketReadCB1 != nil {
			currentCB1 = v.socketReadCB1()
		}
		cb1Rising := currentCB1 && !v.lastCB1
		cb1Falling := !currentCB1 && v.lastCB1
		v.lastCB1 = currentCB1
		extCB1Rising = cb1Rising

		if ((v.pcr&bit4) == 0 && cb1Falling) || ((v.pcr&bit4) != 0 && cb1Rising) {
			if (v.acr&acrPBLatch) != 0 && (v.ifr&ifrCB1) == 0 {
				v.irbLatch = v.readExternalPortB()
			}
			v.setIFR(ifrCB1)
			if srMode == srModeDisabled && v.cb2Mode() == pcrC2OutHandshake {
				v.driveCB2(true)
			}
		} else if (v.acr&acrPBLatch) == 0 || (v.ifr&ifrCB1) == 0 {
			// While the latch is transparent (ACR[1]=0) or not frozen by an unread CB1 flag,
			// keep tracking the live Port B external pin levels so a subsequent read sees them.
			v.irbLatch = v.readExternalPortB()
		}
	} else {
		// While CB1 is driven internally by the Shift Register clock generator, keep lastCB1 tracking the internal pad level.
		v.lastCB1 = v.shiftRegister.cb1Out
		// Keep the Port B input latch transparent while not frozen, mirroring the external-mode behaviour.
		if (v.acr&acrPBLatch) == 0 || (v.ifr&ifrCB1) == 0 {
			v.irbLatch = v.readExternalPortB()
		}
	}

	// CB2 (when SR is disabled and PCR[7] = 0 configures CB2 as input)
	if v.socketReadCB2 != nil {
		currentCB2 := v.socketReadCB2()
		cb2Rising := currentCB2 && !v.lastCB2
		cb2Falling := !currentCB2 && v.lastCB2
		v.lastCB2 = currentCB2

		if srMode == srModeDisabled {
			if cb2Mode := v.cb2Mode(); !isC2OutputMode(cb2Mode) {
				cb2PosEdge := (cb2Mode & 0x02) != 0
				if (!cb2PosEdge && cb2Falling) || (cb2PosEdge && cb2Rising) {
					v.setIFR(ifrCB2)
				}
			}
		}
	}

	return extCB1Rising
}
