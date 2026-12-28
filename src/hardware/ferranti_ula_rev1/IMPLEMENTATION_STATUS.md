# Ferranti ULA Implementation Status

## Fase 4: Skeleton ✅ COMPLETATA

### File creati:
- `src/references/iferranti_ula.go` - Contratto interfaccia IFerrantiULA
- `src/hardware/ferranti_ula_rev1/ula.go` - Struttura base ULA
- `src/hardware/ferranti_ula_rev1/factory.go` - Factory per registrazione
- `src/hardware/ferranti_ula_rev1/ula_test.go` - Test base

### Caratteristiche implementate:
- ✅ Factory registration ("ula_ferranti")
- ✅ Configurazione board issue (2, 3, 4)
- ✅ Configurazione timing (Early/Late)
- ✅ Configurazione 48K/128K
- ✅ Reset (cold e warm)
- ✅ Contatori T-state e frame
- ✅ Stub per tutte le operazioni (Read, Write, In, Out, ecc.)

## Fase 5: Modello Funzionale ✅ COMPLETATA

### File creati:
- `src/hardware/ferranti_ula_rev1/ula.go` - routing NZB, porte $FE/$FF, tastiera, EAR/DAC audio
- `src/hardware/ferranti_ula_rev1/write_trigger.go` - trigger di scrittura (stile c64_pla_rev1)
- `src/hardware/ferranti_ula_rev1/video.go` - raster beam, LUT video/palette, border, audio decimator
- `src/hardware/ferranti_ula_rev1/ula_functional_test.go` - test funzionali

### Caratteristiche implementate:
- ✅ NZB routing: `memRead`/`memWrite` [4] dispatch per bank (0..3: RAM lo, RAM hi, ROM, extIO); `rebuildRouting` solo su cambio configurazione
- ✅ `ReadDirect`/`WriteDirect`/`Read`/`Write` con ROMCS, 128K banking (`bankOffset = (bank&1)<<15`, agisce solo su $4000-$7FFF)
- ✅ Porte: `$FE` read (tastiera+EAR con LUT feedback issue 2/3/4, default 0xBF), `$FE` write (border, micInput, earInput), `$FF` extIO passthrough
- ✅ Tastiera: matrice 8×5, `SetKey`/`SetMatrixKey`, righe di default 0x1F, `keyScanLUT` precomputata
- ✅ EAR feedback: Issue 2 = ear&&mic; Issue 3/4 = ear||tapeIn (`earFeedbackLUT[3][256][2]`)
- ✅ Audio: DAC 4 livelli, decimatore frazionario (~79 T-state/campione, chunk 882 campioni), `flushAudio`
- ✅ Video: LUT VRAM/palette secondo design.md §4.3 (bit0=blue, bit1=red, bit2=green, bit3=bright; 0x00/0xD8/0xFF), attr lineare $5800-$5AFF, bitmap $4000-$57FF
- ✅ `RenderLine` con scala orizzontale 4 (scanlinePx=352, lineBytes=5632 RGBA), border helper
- ✅ `SetTapeIn` per ingresso EAR esterno
- ✅ Write triggers: `Add/Remove/RemoveByAddress/Exec/Has/Len`
- ✅ Display opzionale (nil = nessuna renderizzazione) fino a Fase 7

### Fix applicati:
- `earFeedbackLUT` out-of-range: `issueIdx` clampato a 2..4, indicizzato `issueIdx-2`
- `flushAudio` nil-pointer quando display assente
- `paletteColor`/`renderAttrByte` riallineati a design.md (bit order bit1=red, bit2=green; ink bits 0..2, paper bits 3..5)
- `buildLUTs` riscritto con formule design.md
- Bank switching: `bankOffset = (bank&1)<<15` (bank 1 → $C000-$FFFF)

### Build Status: ✅ PASSING
- Build: OK (`go build ./...`)
- Vet: OK
- Test: 13/13 PASS (1 skeleton + 12 funzionali)

### Nota architetturale (Fase 5 → 6):
- Contenzione: la raster engine (video.go) prepara la mappa di contesa; il loop di contesa vive nella macchina a stati T-state (Fase 6)
- 128K: il bank switching è guidato dal bus Z80 (Fase 7); la ULA espone SetBank e riporta il bank attivo al RAM driver

## Fase 6: Timing Ciclo-Esatto ✅ COMPLETATA

### File creati:
- `src/hardware/ferranti_ula_rev1/timing_unit.go` - TimingUnit: contatori hcT/vc/fc, generatore /INT
- `src/hardware/ferranti_ula_rev1/contention_unit.go` - ContentionUnit: tabelle delay precomputed
- `src/hardware/ferranti_ula_rev1/ula_timing_test.go` - test timing (12 test)

### Caratteristiche implementate:
- ✅ Macchina a stati T-state: `Emulate()` = 1 T-state; ordine eventi per design.md §5.5
- ✅ Contatori: hcT (0..223), vc (0..311), fc (0..31); frame totale 69888 T-state
- ✅ /INT pulse: Late (vc=248, hcT=0..31) / Early (vc=248, hcT=1..32); larghezza 32 T-state
- ✅ IRQ trigger/clear su socket; VBlank notification una volta per frame
- ✅ Flash inversion: `flashActive = (frameCount/16)%2 == 1`; aggiornato al wrap di vc
- ✅ Contenzione memoria: `memDelay[vc][hcT] = 6-(hcT&7)` per vc 0..191, hcT 0..127
- ✅ Contenzione I/O: solo `ModeEvenHigh` contende; classificazione porte via `PortMode()`
- ✅ Reset: realizza hcT/vc/fc a 0; azzera /INT, stall, VBlank pending
- ✅ WarmReset: mantiene hcT/vc/fc; azzera solo stall state
- ✅ Audio accumulate estratto in `accumulateAudio()`; chiamato da `Emulate()`

### Test Timing: ✅ 12/12 PASS
- TestTimingCounters: contatori avanza correttamente per 1 frame
- TestTimingHalfFrame: valori a metà frame (vc=156, hcT=0)
- TestTimingScanlineBoundary: hcT wrap a 224, vc avanza
- TestTimingInterruptLate: /INT asserted a vc=248 hcT=0, release a hcT=32
- TestTimingInterruptEarly: /INT asserted a vc=248 hcT=1, release a hcT=33
- TestTimingInterruptPerFrame: /INT firing una volta per frame (2 frame = 2 IRQ)
- TestContentionMemDelay: pattern 6,5,4,3,2,1,0,0 su hcT 0..127 per vc 0..191
- TestContentionIOMode: classificazione porte ($FE, $40FE, $7FFE, $00FF, $40FF, $BFFE)
- TestContentionIODelay: solo ModeEvenHigh contende
- TestTimingReset: Reset realizza contatori a 0
- TestTimingWarmReset: WarmReset mantiene contatori, azzera stall
- TestTimingFlash: flashActive toggla ogni 16 frames

### Build Status: ✅ PASSING
- Build: OK (`go build ./...`)
- Vet: OK
- Test: 25/25 PASS (1 skeleton + 12 funzionali + 12 timing)

### Nota architetturale (Fase 6 → 7):
- Contenzione stall: `stallRemain`/`stallPending` presenti ma non ancora impostati; `socket.CPUStall()` non ancora chiamato
- Flash rendering: `flashActive` tracciato ma non ancora applicato in `renderAttrByte` (bit 7 XOR)
- NZB slot dispatch: `currLinePhases[hcT]` è no-op comment; Z80 guida accessi memoria direttamente

## Prossimi passi:
1. Fase 7: Integrazione con Z80 CPU, reflection export, contenzione enforcement, flash rendering, validazione VICE testbench

---
**Data completamento Fase 4:** 28 Dicembre 2026
**Data completamento Fase 5:** 28 Dicembre 2026
**Data completamento Fase 6:** 28 Dicembre 2026
**Versione:** v0.3-timing