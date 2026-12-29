# Ferranti ULA - Video Fetch Sequencer Implementation

**Date**: 28 dicembre 2026  
**Status**: ✅ Completato (base)  
**Reference**: design.md §5.3 (8-T-state video pipeline)

## Implementazione

### File creati/modificati

1. **`video_unit.go`** (nuovo)  
   Pipeline fetch video a microciclo di 8 T-state.

   **Struttura `VideoUnit`**:
   - `bitmapLatch`, `attrLatch`: latch per byte fetch da VRAM
   - `shiftReg`, `outputAttr`: registro shift per emissione pixel
   - Contatori fetch per debug/test

   **Metodi principali**:
   - `FetchPhase(phase, b)`: gestisce una fase della pipeline (0..7)
   - `GetFloatingBus(hcT, phase)`: restituisce byte FloatingBus corrente (0xFF fuori dalla finestra di fetch hcT 0..127)
   - `Reset()`: azzera lo stato
   - `GetFetchStats()`: statistiche fetch (per test)

   **Pipeline 8-T-state** (design.md §5.3):
   - **Phase 0**: Avvio ciclo DRAM (/RAS setup)
     - Se `b == 0` (hcT=0): emette 2 px bordo sinistro
     - Se `b > 0`: carica `shiftReg = bitmapLatch`, `outputAttr = attrLatch` (col1 del blocco b-1)
   - **Phase 1**: Indirizzamento DRAM (no-op)
   - **Phase 2**: Refresh DRAM (no-op)
   - **Phase 3**: Lettura BITMAP (colonna `2*b`)
     - Fetch `bitmapLatch` da `bitmapAddress(vc, 2*b)`
   - **Phase 4**: Shift & output pixel 2,3 (usa `shiftReg` già caricato)
   - **Phase 5**: Lettura ATTRIBUTES (colonna `2*b`)
     - Fetch `attrLatch` da `attributeAddress(vc, 2*b)`
   - **Phase 6**: Shift & output pixel 4,5
   - **Phase 7**: Fine ciclo (gap)

2. **`ula.go`** (modificato)
   - Aggiunto campo `videoUnit *VideoUnit` in struct `ULA`
   - Inizializzazione `videoUnit` in `NewULA()`
   - Reset `videoUnit` in `Reset()` e `WarmReset()`
   - **Wiring in `Emulate()`** (step 4, NZB slot dispatch):
     ```go
     if t.vc < visibleLines {
         b := t.hcT >> 3       // Blocco corrente (0..15)
         phase := t.hcT & 7    // Fase nel microciclo (0..7)
         u.videoUnit.FetchPhase(phase, b)
     }
     ```
   - Helper `bitmapAddress(y, col)` e `attributeAddress(y, col)` già presenti

3. **`ula_functional_test.go`** (modificato)
   - Aggiunta inizializzazione `u.videoUnit = NewVideoUnit(u)` in `newTestULA()`

4. **`video_unit_test.go`** (nuovo)
   - `TestVideoUnit_FetchStats`: verifica conteggio fetch su 1 frame completo
   - `TestVideoUnit_FloatingBus`: verifica valore FloatingBus per ogni fase
   - `TestVideoUnit_Reset`: verifica azzeramento stato
   - `TestULA_VRAMAddresses`: verifica formule indirizzi VRAM

### Formule VRAM (design.md §5.1)

**Bitmap**:
```
bitmapAddr(y, col) = 0x4000 | ((y & 0xC0) << 5) | ((y & 0x07) << 8) | ((y & 0x38) << 2) | col
```

**Attributi**:
```
attributeAddr(y, col) = 0x5800 | ((y >> 3) << 5) | col
```

### FloatingBus semantics

Per design.md §5.3, il FloatingBus varia in base alla fase:
- **Phase 0,1,2,7**: `0xFF` (gap)
- **Phase 3,4**: `bitmapLatch` (byte bitmap corrente)
- **Phase 5,6**: `attrLatch` (byte attributi corrente)

## Test risultati

```
$ go test -count=1 ./hardware/ferranti_ula_rev1
ok  	github.com/markel1974/symphony/src/hardware/ferranti_ula_rev1	0.251s

$ go test -count=1 -timeout 30m ./testbench
ok  	github.com/markel1974/symphony/src/testbench	49.166s
```

**Fetch stats su 1 frame**: total=43008, attr=5376, bitmap=5376  
(43008 = 69888 T-state totali - 26880 T-state per linee non visibili)

## TODO / Prossimi passi

1. **Pixel emission**: Attualmente la pipeline fa fetch da VRAM ma non emette pixel nel display buffer.
   - Implementare emissione pixel da `shiftReg` (phase 4,6) nel display buffer
   - Applicare `outputAttr` ai pixel emessi
   - Gestire flash (`flashActive`) sugli attributi

2. **FloatingBus integration**: Collegare `GetFloatingBus(hcT, phase)` al bus Z80 per letture floating bus.

3. **Contention integration**: Il fetch video deve rispettare i T-state corretti (già fatto via `Emulate()`).

4. **Benchmarks**: Aggiungere benchmark per `FetchPhase()` in `ula_bench_test.go` (gate Fase 7: `0 allocs/op`).

## Note implementative

- La pipeline fetch è separata dal raster beam (`video.go`) che gestisce la scansione verticale.
- Il fetch video avviene solo per linee visibili (`vc < visibleLines = 192`).
- I contatori fetch sono per debug/test; in produzione possono essere rimossi.
- Il registro `shiftReg` viene caricato in phase 0 (se `b > 0`) con il latch del blocco precedente.
- La formula per gli indirizzi VRAM è stata verificata e testata (vedi `TestULA_VRAMAddresses`).

## Riferimenti

- design.md §5.3: Pipeline fetch video 8-T-state
- design.md §5.1: Mappatura VRAM (bitmap e attributi)
- phases.md: Fase 7 deliverables