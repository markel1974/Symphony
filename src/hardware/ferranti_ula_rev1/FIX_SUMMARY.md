# Riepilogo correzioni Ferranti ULA - 28/12/2026

## Modifiche eseguite

### 1. Contention memoria (ula.go)
- **Problema**: La contention veniva applicata a tutti gli indirizzi, anche ROM e RAM non contesa.
- **Soluzione**: Aggiunta verifica `(addr & 0xC000) == 0x4000` prima di applicare lo stall in `Read()` e `Write()`.
- **File**: `src/hardware/ferranti_ula_rev1/ula.go` (righe ~325-370)

### 2. Contention I/O (contention_unit.go, ula.go)
- **Problema**: `IODelay()` non distingueva le linee visibili dal blanking verticale.
- **Soluzione**: 
  - Modificata signature: `IODelay(mode ContentionMode, vc uint16, hcT uint16)`
  - Aggiunto check: se `vc >= visibleLines`, restituisce 0 (no stall durante blanking)
  - Aggiornati i call sites in `In()` e `Out()` per passare `u.timing.vc`
- **File**: 
  - `src/hardware/ferranti_ula_rev1/contention_unit.go` (righe ~90-105)
  - `src/hardware/ferranti_ula_rev1/ula.go` (righe ~427-439)

### 3. Early/Late timing (ula.go)
- **Problema**: `SetEarlyTiming()` modificava solo `u.earlyTiming`, ma il generatore interrupt leggeva `u.timing.earlyTiming`.
- **Soluzione**: `SetEarlyTiming()` ora imposta entrambi: `u.earlyTiming` e `u.timing.earlyTiming`.
- **File**: `src/hardware/ferranti_ula_rev1/ula.go` (riga ~592)

### 4. Stato stall (timing_unit.go)
- **Problema**: `stallStep()` poteva restituire `true` dopo aver decrementato `stallRemain` a zero, creando incoerenza con `IsCPUClockStopped()`.
- **Soluzione**: Modificato `stallStep()` per restituire `t.stallRemain > 0` dopo il decremento, quindi restituisce `false` quando `stallRemain` arriva a zero.
- **File**: `src/hardware/ferranti_ula_rev1/timing_unit.go` (righe ~114-124)

### 5. Test correctness (ula_test.go, stall_test.go)
- **Nuovi test**:
  - `TestContendedRAM_OnlyInTargetRange`: Verifica che la contention sia applicata solo a `$4000-$7FFF`
  - `TestContendedRAM_128KInactiveBank`: Verifica che la banca inattiva non sia contesa in modalità 128K
  - `TestContentionIODelay`: Verifica che `IODelay()` restituisca 0 durante il blanking verticale
  - `TestIODelay_PortModeClassification`: Verifica la classificazione delle porte I/O
  - `TestTimingInterrupt_EarlyVsLate`: Verifica il T-state esatto di attivazione dell'interrupt (55552/55553)
  - `TestTimingInterrupt_LateTiming`: Verifica l'interrupt in modalità Late
  - `TestStall_StateConsistency`: Verifica la coerenza tra `stallStep()` e `IsCPUClockStopped()`
- **File**: 
  - `src/hardware/ferranti_ula_rev1/ula_test.go` (nuovo file, ~270 righe)
  - `src/hardware/ferranti_ula_rev1/stall_test.go` (nuovo file, ~50 righe)

### 6. Documentazione (TODO.txt, ULA_TEST_COVERAGE.md)
- **TODO.txt**: Aggiornato per riflettere lo stato attuale (problemi risolti e da fare)
- **ULA_TEST_COVERAGE.md**: Nuovo documento che mappa i test ai problemi risolti

## Test eseguiti

Tutti i test passano:
- `src/hardware/ferranti_ula_rev1/`: ✓ (0.109s)
- `src/testbench/`: ✓ (44.560s)

## Prossimi passi

1. **Video sequencer**: Integrare il generatore video nella macchina temporale tramite un sequencer dei fetch video (design.md §5.3, microciclo a 8 T-state).
   - Attualmente `RenderLine()` elabora la scanline a blocchi a fine linea
   - Serve un componente che acquisisca bitmap e attributi nei rispettivi T-state
   - Implementare il sequencer in `video.go` e integrarlo in `Emulate()`

2. **Fase 7**: Completare l'integrazione con la board Spectrum
   - Test di integrazione headless (scenari A-E da phases.md)
   - Benchmark performance
   - README del componente
   - Aggiornare IMPLEMENTATION_STATUS.md

## Note tecniche

- La contention della memoria segue il pattern del C64 PLA: precomputed LUTs/dispatch tables fuori dal hot path
- Lo stall della CPU rallenta il Z80, non il generatore video della ULA (che continua a 3.5 MHz)
- La banca 128K è configurabile via `Set128K(bool)` / `Is128K()`
- L'interrupt /INT si attiva a `vc=248, hcT=0` (Late) o `hcT=1` (Early), per 32 T-states
- La contesa I/O segue la tabella a 4 casi: `ioMode = (highContended << 1) | evenPort`