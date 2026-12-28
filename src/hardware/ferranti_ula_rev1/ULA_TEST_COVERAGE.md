# ULA Test Coverage Summary

## Test File: `ula_test.go`

This file contains tests for the correctness issues identified in `TODO.txt`. Each test serves as a specification for fixing the corresponding bug.

## Test Cases

### 1. `TestContendedRAM_OnlyInTargetRange`
**TODO Issue**: Memory contention missing address check  
**Tests**: Memory contention should only apply to `$4000-$7FFF` region  
**Expected Behavior**:
- `$0000` (ROM): no stall
- `$2000` (low RAM): no stall  
- `$4000-$7FFF` (contended RAM): stall at T-state 0
- `$8000+`: no stall

**Current Status**: ❌ FAILING - contention applied to all addresses

---

### 2. `TestIODelay_BlankingDuringVBlank`
**TODO Issue**: I/O contention `currIORow` unused  
**Tests**: I/O contention should be blanked during vertical blank (vc >= 192)  
**Expected Behavior**: `IODelay()` returns 0 when `vc >= 192`  
**Current Status**: ❌ FAILING - returns delay even during vblank

---

### 3. `TestContendedRAM_128KInactiveBank`
**TODO Issue**: 128K mode should not contend inactive banks  
**Tests**: Memory contention respects active/inactive bank selection  
**Expected Behavior**:
- Active bank: contended
- Inactive bank: not contended
- ROM: never contended

**Current Status**: ❌ FAILING - inactive bank still contended

---

### 4. `TestTimingInterrupt_EarlyVsLate`
**TODO Issue**: Early/Late unresolved - two sources of truth  
**Tests**: `SetEarlyTiming(true)` causes interrupt 1 T-state earlier  
**Expected Behavior**:
- Late: /INT starts at hcT=0 of vc=248 (T-state 14336)
- Early: /INT starts at hcT=1 of vc=248 (T-state 14335)

**Current Status**: ❌ FAILING - `SetEarlyTiming()` doesn't affect interrupt generator

---

### 5. `TestTimingInterrupt_LateTiming`
**TODO Issue**: Early/Late unresolved  
**Tests**: Late timing (default) interrupts at expected T-state  
**Expected Behavior**: /INT asserts at T-state 14336  
**Current Status**: ❌ FAILING - same root cause as Early/Late issue

---

### 6. `TestIODelay_PortModeClassification`
**Tests**: I/O port classification for contention modes  
**Expected Behavior**:
- Port `$FE` (odd, low): ModeOddLow
- Port `$EF` (odd, high): ModeOddHigh  
- Port `$FB` (odd, low): ModeOddLow

**Current Status**: ❌ FAILING - `PortMode()` function classification is inverted

---

## Test Infrastructure

### Helpers
- `newTestULAWithBank(t *testing.T, bank128 bool) *ULA`
  - Creates test ULA with optional 128K mode
- `runToVC(u *ULA, target int)`
  - Advances ULA until vc >= target

### Test Pattern
Each test follows this pattern:
1. Set ULA position (hcT, vc)
2. Perform operation (Read/Write)
3. Check stall state: `u.timing.stallPending || u.timing.stallRemain > 0`
4. Verify expected behavior

---

## Next Steps

1. **Fix `ula.go` Read/Write methods** (lines 329-345):
   - Add address range check: `(addr & 0xC000) == 0x4000`
   - Check active bank in 128K mode
   - Only request stall if address is in contended region AND active

2. **Fix `contention_unit.go` I/O delay**:
   - `IODelay()` should check if `vc >= visibleLines` and return 0
   - Update `updateRow()` to handle blanking correctly

3. **Fix Early/Late timing**:
   - Consolidate into single source of truth in `TimingUnit`
   - `SetEarlyTiming()` should update `TimingUnit.earlyTiming`
   - Interrupt generator should use `TimingUnit.earlyTiming`

4. **Fix `PortMode()` classification**:
   - Review the logic in `contention_unit.go:105-117`
   - Ensure high/low and even/odd classification is correct

---

## Running the Tests

```bash
export GOROOT=/opt/homebrew/Cellar/go/1.27.5/libexec
cd src
$GOROOT/bin/go test -count=1 -v ./hardware/ferranti_ula_rev1/
```

Expected output after fixes: **All tests PASS** ✅