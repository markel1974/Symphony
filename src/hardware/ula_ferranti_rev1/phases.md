# Piano Operativo Completo delle Fasi — Ferranti ULA (`ula_ferranti_rev1`)

Documento operativo che declina in dettaglio tutte le fasi previste da `skill_ferranti_ula_from_c64_pla.md` (Sezioni 7, 8, 9 e 10) sulla base del modello consolidato in `design.md` (**Ferranti `6C001E-7`**, **ZX Spectrum 48K PAL**, **`Emulate() = 1 T-state` @ 3.5 MHz**, paradigma **C64 PLA + NZB**).

---

## Panoramica e Stato Avanzamento Fasi

```mermaid
flowchart LR
    F1["Fase 1: Ricognizione PLA & Symphony\n(COMPLETATA)"] --> F2["Fase 2: Identificazione & Specifica HW\n(COMPLETATA)"]
    F2 --> F3["Fase 3: Design Architetturale\n(COMPLETATA)"]
    F3 --> F4["Fase 4: Scheletro Symphony & Reflector\n(DA ESEGUIRE)"]
    F4 --> F5["Fase 5: Modello Funzionale Sottosistemi\n(DA ESEGUIRE)"]
    F5 --> F6["Fase 6: Modello Temporale Ciclo-Esatto\n(DA ESEGUIRE)"]
    F6 --> F7["Fase 7: Integrazione Z80, Validazione, Profiling & Docs\n(DA ESEGUIRE)"]
```

| Fase | Titolo | Stato | Deliverable Principale | Gate di Uscita (Verifica) |
| :---: | :--- | :---: | :--- | :--- |
| **1** | Ricognizione C64 PLA e repository | **Completata** | Mappa architetturale PLA (`design.md` §2) | Tutti i 10 file di `c64_pla_rev1`, `exporter.go`, `vic` e `z80` verificati sul codice. |
| **2** | Identificazione e ricerca hardware | **Completata** | Specifica hardware `6C001E-7` (`design.md` §3–§4) | Varianti, fonti primarie, fatti/deduzioni/ipotesi e 5 decisioni confermate. |
| **3** | Design del package | **Completata** | Documento `design.md` (§5–§9) + `phases.md` | Approvazione esplicita dell'utente prima di scrivere codice di emulazione. |
| **4** | Scheletro Symphony | Da eseguire | Contratto `iferranti_ula.go`, factory, unità interne, `reflect_*.go` | Compilazione pulita, generator `-g` eseguito, `ula_lifecycle_test.go` verde. |
| **5** | Modello funzionale | Da eseguire | Routing 4×16 KB + `WriteTriggers`, `IOAudioUnit`, `VideoUnit` + `RasterBeam`, `ContentionUnit` statica | `ula_functional_test.go` verde su memoria, `ROMCS`, porta `0xFE`, tastiera AND, Issue 2/3, VRAM/palette, audio. |
| **6** | Modello temporale (`Emulate() = 1 T`) | Da eseguire | `TimingUnit`, pipeline 8-T, `/INT` 32 T, contesa `65432100` + 4 modi I/O, Floating Bus | `ula_timing_test.go` verde su invariante 1-clock, `69.888` T/frame, Early/Late, contesa e floating bus. |
| **7** | Integrazione, validazione, profiling e documentazione | Da eseguire | Hook I/O opzionale in `z80/bus.go`, test Z80+ULA, benchmark NZB, `README.md` (14 punti) | `go test ./...` verde, benchmark `0 allocs/op`, `README.md` completo. |

---

## Fase 1 — Ricognizione *(Completata)*

### Obiettivo
Ricostruire dal codice reale del repository il paradigma architetturale Symphony a partire da `src/hardware/c64_pla_rev1` e confrontarlo con i componenti ciclici esistenti (`mos6569_vic_rev1`, `z80`, `quartz_rev1`) e con il generator di reflection (`src/kernel/component/exporter.go`).

### Attività Svolte
1. Lettura integrale di `pla.go`, `bank_switcher.go`, `ports.go`, `factory.go`, `write_trigger.go`, `emulator_id.go`, `reflect_pla.go`, `reflect_ports.go`, `reflect_bankswitcher.go` e `README.md` (rilevando anche le differenze tra `README.md` e i file effettivi).
2. Verifica del meccanismo di auto-registrazione (`registry.RegisterComponentFactory` + blank import in `src/hardware/factory.go`) e di costruzione dell'`HardwareId` (`references.IdInternalComponent` e `InterfaceName`).
3. Verifica del lifecycle reale (`New...` $\rightarrow$ `Setup` $\rightarrow$ `ISocket.Wire` / `Bind` $\rightarrow$ `Connect` $\rightarrow$ `Reset` $\rightarrow$ `EmulationRequired` / `Emulate`) in `src/hardware/c64_board_rev1/board/board.go` e `pla_socket.go`.
4. Analisi del pattern **NZB** nel PLA (`_bankSwitching` dichiarativo $\rightarrow$ `BankSwitcher.WriteConfig` change-detector $\rightarrow$ `applyMemoryConfig` compilatore di `bankRead[16]`/`bankWrite[16]` + iniezione condizionale di `WriteTriggers`) e nel VIC-II (`Sequencer` circolare + `RasterBeam` RGBA su `IDisplayBuffer`).
5. Analisi di `src/kernel/component/exporter.go` (`main.go -g`) per la generazione automatica di `reflect_<lowercasestruct>.go` e di `src/renderers/audio/oto_render` (`44.100 Hz`, 50 chunk/s da `882` `float32`).
6. Analisi di `src/hardware/z80` (`z80.go`, `bus.go`, `interrupts.go`, `DESIGN.md`), individuando il punto di estensione opzionale in `z80/bus.go` per separare `/MREQ` (`Read`/`Write`) da `/IORQ` (`In`/`Out`) e `InterruptAcknowledge`.

### Deliverable Prodotto
- Sezione 2 di `design.md` (*Mappa Architetturale del C64 PLA Reale e Convenzioni Symphony*).

---

## Fase 2 — Identificazione e Ricerca Hardware *(Completata)*

### Obiettivo
Identificare senza ambiguità il chip Ferranti e la revisione della macchina, raccogliere le fonti primarie e separare rigorosamente fatti documentati, deduzioni e ipotesi operative.

### Attività Svolte
1. Confronto tra le varianti Ferranti ULA (`5C102E` Issue 1, `5C112E` Issue 2, `6C001E-6` Issue 3, `6C001E-7` Issue 4+, `7K010E-5` 128K) e conferma con l'utente del target **`6C001E-7` (ZX Spectrum 48K PAL)** con profili configurabili *Late/Early* (`14336`/`14335` T) e *Issue 3/Issue 2*.
2. Raccolta e incrocio delle fonti primarie:
   - Chris Smith, *The ZX Spectrum ULA: How to Design a Microcomputer* (contatori `C[8:0]` `0..447`, `V[8:0]` `0..311`, `FC[4:0]` `0..31`, impulso `/INT` 32 T-state, pipeline 8-T-state, arresto `CLKCPU`).
   - *Sinclair ZX Spectrum Service Manual* (isolamento resistivo $470\,\Omega$, matrice tastiera a diodi su `A8..A15`, circuito `EAR`/`MIC`).
   - Documentazione tecnica su Contended Memory (`6,5,4,3,2,1,0,0`), Contended I/O (4 pattern) e Floating Bus (`0xFF, 0xFF, 0xFF, B0, A0, B1, A1, 0xFF`).
3. Classificazione esplicita `[FATTO]` / `[DEDUZIONE]` / `[IPOTESI]` (inclusa l'assenza del pin `/RESET` sul silicio reale e la distinzione tra `Reset()` power-on deterministico e `WarmReset()`).

### Deliverable Prodotto
- Sezioni 1.2, 3 e 4 di `design.md`.

---

## Fase 3 — Design Architetturale *(Completata)*

### Obiettivo
Definire l'architettura completa del package `src/hardware/ula_ferranti_rev1` secondo il paradigma del C64 PLA, distinguendo ciò che deriva da Symphony/PLA da ciò che è specifico della ULA, e pianificare test e benchmark prima della scrittura del codice.

### Attività Svolte
1. Definizione della gerarchia dei componenti:
   - Coordinatore top-level `ULA` (`Internal() = false`, `EmulationRequired() = true`).
   - Unità interne (`Internal() = true`): `TimingUnit`, `ContentionUnit`, `VideoUnit`, `RasterBeam`, `IOAudioUnit`, più helper `WriteTriggers`.
2. Progettazione delle tabelle **NZB** precalcolate:
   - Routing memoria `memRead[4]` / `memWrite[4]` (`addr >> 14`).
   - Routing I/O `ioRead[2]` / `ioWrite[2]` (`port & 1`) + `contendIOFn[4]`.
   - Sequenziamento per linea `activeDisplayLine[224]func()`, `visibleBorderLine[224]func()`, `blankingLine[224]func()`.
   - LUT indirizzi VRAM `vramBitmapAddr[192][32]`, `vramAttrAddr[192][32]`.
   - LUT pixel `attrPairRGBA[2][256][4][8]uint8` e `borderPairRGBA[8][8]uint8`.
   - LUT tastiera `keyScanLUT[256]uint8` e LUT feedback `earFeedbackLUT[2][32][2]uint8`.
3. Definizione dei contratti in `src/references/iferranti_ula.go` e dell'integrazione non invasiva con `src/hardware/z80/bus.go`.

### Deliverable Prodotto
- `design.md` (Sezioni 5–9) e il presente documento `phases.md`.

---

## Fase 4 — Scheletro Symphony *(Da eseguire dopo approvazione)*

### Obiettivo
Creare l'ossatura completa del componente Symphony, registrata nella factory centrale, dotata di tutti i componenti interni, contratti `references`, lifecycle completo (`Setup`, `Bind`, `Connect`, `Reset`, `WarmReset`, `Internal`, `EmulationRequired`, `Emulate` minimale 1-step), e reflection generata tramite `exporter.go`, senza ancora introdurre logica hardware non validata.

### File Coinvolti
1. **`src/references/iferranti_ula.go`** *(nuovo)*:
   - `IFerrantiULASocket` (`IRQTrigger()`, `IRQClearTrigger()`, `CPUStall(bool)`, `VBlank()`).
   - `IFerrantiULARom` (`Read(uint16) uint8`).
   - `IFerrantiULARam` (`Read(uint16) uint8`, `Write(uint16, uint8)`, `Size() int`).
   - `IFerrantiULAExternalIO` (`IORead(uint16) (uint8, bool)`, `IOWrite(uint16, uint8) bool`).
   - `IFerrantiULA` (metodi lifecycle, bus `Read`/`Write`/`ReadDirect`/`WriteDirect`, I/O `In`/`Out`/`InterruptAcknowledge`, segnali `IsCPUClockStopped`/`IsIRQActive`/`SetROMCS`/`SetKeyRow`/`SetKey`/`SetTapeIn`, configurazione `SetEarlyTiming`/`SetBoardIssue`, trigger `SetWriteTrigger`/`RemoveRamTrigger`).
   - `IdIFerrantiULA(...)` e `ComponentToIFerrantiULA(...)`.
2. **`src/hardware/ula_ferranti_rev1/factory.go`** *(nuovo)*:
   - `Identifier() -> "ula_ferranti"`, struct `Factory`, `Create(...) -> NewULA(...)`, `init()` con `registry.RegisterComponentFactory(NewFactory())`.
3. **`src/hardware/factory.go`** *(modifica minimale: 1 riga)*:
   - Aggiunta blank import `_ "github.com/markel1974/symphony/src/hardware/ula_ferranti_rev1"`.
4. **Strutture base e componenti interni in `src/hardware/ula_ferranti_rev1/`** *(nuovi)*:
   - `ula.go` (`ULA` con `*component.BaseComponent`, campi stato principali, `Setup`, `Bind`, `Connect`, `Reset`, `WarmReset`, `Internal() -> false`, `EmulationRequired() -> true`).
   - `timing_unit.go` (`TimingUnit`, `Internal() -> true`).
   - `contention_unit.go` (`ContentionUnit`, `Internal() -> true`).
   - `video_unit.go` (`VideoUnit`, `Internal() -> true`).
   - `raster_beam.go` (`RasterBeam`, `Internal() -> true`).
   - `io_audio_unit.go` (`IOAudioUnit`, `Internal() -> true`).
   - `write_trigger.go` (`WriteTriggers`, replicando il pattern a costo zero di `c64_pla_rev1/write_trigger.go` con contatore accurato su `Add`/`Remove`).
5. **Generazione Reflection Symphony:**
   - Esecuzione del comando ufficiale del progetto:
     ```bash
     go run . -g src/hardware/ula_ferranti_rev1
     ```
   - Verifica della creazione automatica di `reflect_ula.go`, `reflect_timingunit.go`, `reflect_contentionunit.go`, `reflect_videounit.go`, `reflect_rasterbeam.go`, `reflect_ioaudiounit.go` e aggancio dei costruttori `New...Reflect(...)`.
6. **`src/hardware/ula_ferranti_rev1/ula_lifecycle_test.go`** *(nuovo)*:
   - Test istanziazione via `hardware.NewFactory(...)`.
   - Test navigazione albero (`GetChildren`, `GetChildByHardwareId`, `Internal()`).
   - Test `Setup()`, `Bind(...)` (anche in modalità headless con display/audio mock o `null`), `Connect()`, `Reset()`, `WarmReset()`.
   - Test `DumpAll()` / `RestoreAll()`, `PropertyGet`/`PropertySet` (incluse proprietà `readonly`) e `CommandExec`.

### Gate di Uscita Fase 4
- `go test -v ./src/hardware/ula_ferranti_rev1 -run TestLifecycle` passa al 100%.
- Nessun file `reflect_*.go` modificato manualmente.

---

## Fase 5 — Modello Funzionale dei Sottosistemi *(Da eseguire)*

### Obiettivo
Implementare e testare isolatamente ciascun sottosistema funzionale e combinatorio/configurativo della ULA, applicando il principio **NZB** (pre-calcolo delle LUT e delle dispatch table fuori dal percorso caldo).

### Sottosistemi e Ordine Incrementale

#### 5.1 Sottosistema Routing Memoria e `ROMCS` (`ula.go`, `write_trigger.go`)
- Compilatore NZB `applyMemoryConfig()`:
  - Banco `0` (`0x0000–0x3FFF`): `romRead` se `!romcs`, altrimenti `readOpenBus` (restituisce `floatingBusByte`); in scrittura sempre `writeROMSink` (no-op).
  - Banco `1` (`0x4000–0x7FFF`): `readContendedRAM` / `writeContendedRAM` (o variante con `wTriggers.Exec` solo se `wTriggers.Len() > 0`).
  - Banchi `2` e `3` (`0x8000–0xFFFF`): `ramRead` diretto / `ramWrite` diretto (o variante con `wTriggers.Exec` solo se `wTriggers.Len() > 0`).
- Metodi ispettivi `ReadDirect(addr)` e `WriteDirect(addr, data)` che leggono/scrivono senza alterare stato di contesa né innescare cicli bus.
- Change-detection: `SetROMCS(high bool)` ricostruisce `memRead` solo se il valore di `romcs` cambia effettivamente.

#### 5.2 Sottosistema Porta `0xFE`, Tastiera `8×5` e Audio 1-bit (`io_audio_unit.go`)
- Scrittura porta pari (`A0 == 0`): estrazione `borderColor = data & 0x07` (notificato a `VideoUnit`), `mic = (data >> 3) & 1`, `ear = (data >> 4) & 1`, aggiornamento immediato tramite LUT di `earBit6Mask` e `currentAudioSample`.
- Matrice tastiera `8×5` (`keyRows[0..7]`, 5 bit attivi bassi, default `0x1F`):
  - Ricalcolo di `keyScanLUT[256]uint8` ad ogni variazione tasto (`SetKeyRow` / `SetKey`): per ogni maschera `highByte` (`0..255`), combina in AND tutte le `keyRows[i]` per cui `(highByte & (1 << i)) == 0`.
  - Lettura porta pari (`A0 == 0`) branchless: `0xA0 | earBit6Mask | keyScanLUT[port >> 8]`.
- Soglia feedback `EAR/MIC` (`earFeedbackLUT[2][32][2]`):
  - `BoardIssue3` (`default`): bit 6 (`0x40`) alto se `tapeIn == 1 || ear == 1`.
  - `BoardIssue2`: bit 6 (`0x40`) alto se `tapeIn == 1 || ear == 1 || mic == 1`.
- Routing porte dispari (`A0 == 1`): interroga eventuale `extIORead(port)`; se assente o `ok == false`, restituisce `video.FloatingBusByte()`.
- Sintesi audio beeper/MIC/tape:
  - Tabella DAC a 4 livelli normalizzati `[-1.0, 1.0]` per `(ear, mic)` + contributo `tapeIn`.
  - Decimatore intero `3.500.000 Hz -> 44.100 Hz` con box-averaging sul passo frazionario e filtro DC-blocker del primo ordine, emissione chunk da `882` campioni `float32` verso `IAudioRender.Write`.

#### 5.3 Sottosistema Video, LUT VRAM e `RasterBeam` (`video_unit.go`, `raster_beam.go`)
- Costruzione a `Setup` delle tabelle statiche:
  - `vramBitmapAddr[192][32]uint16` (`0x4000..0x57FF` con permutazione hardware `Y7 Y6 | Y2 Y1 Y0 | Y5 Y4 Y3 | X4..X0`).
  - `vramAttrAddr[192][32]uint16` (`0x5800..0x5AFF`).
  - Palette PAL 16 colori RGBA (ordine bit `G R B` + `Bright`, con `Black` sempre `0x00, 0x00, 0x00, 0xFF`).
  - `attrPairRGBA[2][256][4][8]uint8` (`[flashInvert][attrByte][twoPixelBits]` $\rightarrow$ 8 byte RGBA pronti per `copy` diretto nel buffer scanline!) e `borderPairRGBA[8][8]uint8`.
- `RasterBeam` (`352` pixel $\times 4 = 1408$ byte RGBA per scanline, `288` linee visibili):
  - Scrittura di 2 pixel (8 byte RGBA) all'offset corrente `xOffsetRGBA` e `Commit()` su `IDisplayBuffer.SetArray(lineOffsetRGBA, scanline, 1408)` a fine scanline visibile, azzerando `lineOffsetRGBA` a inizio nuovo frame visibile.

#### 5.4 Rigenerazione Reflector e Test Funzionali (`ula_functional_test.go`)
- Riesecuzione `go run . -g src/hardware/ula_ferranti_rev1` se sono stati aggiunti campi/metodi esportati.
- Test unitari esaustivi in `ula_functional_test.go` per tutti i comportamenti di 5.1, 5.2 e 5.3.

### Gate di Uscita Fase 5
- `go test -v ./src/hardware/ula_ferranti_rev1 -run "TestLifecycle|TestFunctional"` passa al 100%.

---

## Fase 6 — Modello Temporale Ciclo-Esatto *(Da eseguire)*

### Obiettivo
Implementare e validare la macchina temporale sincrona della ULA rispettando senza alcuna eccezione **`Emulate() = 1 T-state`**, l'ordine causale degli eventi nel ciclo, la pipeline video/floating-bus a 8 T-state, l'impulso `/INT` da 32 T-state e la contesa memoria/I/O.

### Attività Operative

1. **`TimingUnit` (`timing_unit.go`):**
   - Contatori `hcT` (`0..223`), `vc` (`0..311`), `fc` (`0..31`), `frameTState` (`0..69887` per diagnostica/ispezione `readonly`).
   - Profilo `TimingLate` (`intStartHC = 0`, `intEndHC = 32` su `vc == 248` $\rightarrow$ `14336` T-state fino a `(vc=0, hcT=0)`) e `TimingEarly` (`intStartHC = 1`, `intEndHC = 33` su `vc == 248` $\rightarrow$ `14335` T-state fino a `(vc=0, hcT=0)`).
   - Generazione esatta dell'impulso `/INT`: chiama `irqTrigger()` sul fronte di inizio e `irqClear()` esattamente 32 T-state dopo.
2. **Catene NZB di Scanline (`video_unit.go` + `ula.go`):**
   - Costruzione a `Setup`/`Bind` dei 3 array `[224]func()`:
     - `activeDisplayLine[224]`:
       - `hcT = 0..3`: pre-fetch blocco `0` (`phase 0..2`: `floatingBus = 0xFF`; `phase 3`: fetch `Bitmap(0)`, `floatingBus = Bitmap(0)`) + emissione ultimi 8 px bordo SX (`x = 40..47`).
       - `hcT = 4..127`: esecuzione pipeline 8-T-state (`phase 4`: fetch `Attr(2b)` + load `shiftReg`/`outputAttr` + emit 2 px; `phase 5`: fetch `Bitmap(2b+1)` + shift/emit 2 px; `phase 6`: fetch `Attr(2b+1)` + shift/emit 2 px; `phase 7`: `floatingBus = 0xFF` + shift/emit 2 px; `phase 0` per `b > 0`: `floatingBus = 0xFF` + load `shiftReg`/`outputAttr` di `2b-1` + emit 2 px; `phase 1..2`: `floatingBus = 0xFF` + shift/emit 2 px; `phase 3`: fetch `Bitmap(2b)` + shift/emit 2 px).
       - `hcT = 128..131`: `floatingBus = 0xFF`, svuotamento ultimi 8 px della colonna `31` (`x = 296..303`).
       - `hcT = 132..155`: emissione 48 px bordo DX (`x = 304..351`) + `RasterBeam.Commit()` a `hcT == 155`.
       - `hcT = 156..203`: HBlank / HSync (`floatingBus = 0xFF`).
       - `hcT = 204..223`: apertura nuova riga visibile (se la riga `vc+1` rientra nelle 288 visibili) ed emissione primi 40 px bordo SX (`x = 0..39`).
     - `visibleBorderLine[224]`: emette `borderColor` su `hcT = 204..223` e `hcT = 0..155` (con `Commit()` a `hcT == 155`), HBlank su `156..203`, `floatingBus = 0xFF`.
     - `blankingLine[224]`: `floatingBus = 0xFF` (e apertura bordo SX a `hcT = 204` su `vc == 263`, subito prima della prima riga di top border visibile `vc == 264`!).
   - Tabella `lineProfile[312]` precalcolata a `Setup` che al cambio riga `vc` imposta in $O(1)$ senza branch `currLinePhases` e `currDelayRow`.
3. **`ContentionUnit` (`contention_unit.go`):**
   - `lineDelayActive[224]` con pattern `6, 5, 4, 3, 2, 1, 0, 0` su `hcT = 0..127` e `0` su `128..223`; `lineDelayIdle[224]` tutto a `0`.
   - Contesa Memoria su banco `1` (`0x4000–0x7FFF`): legge `d := currDelayRow[hcT]`, se `d > 0` incrementa `cpuStallRemaining += d` e asserisce `cpuStallFn(true)`.
   - Contesa I/O tramite dispatch table `[4]func(vc uint16, hcT uint8) uint8` per i 4 casi hardware (`N:4`, `N:1 C:3`, `C:1 C:1 C:1 C:1`, `C:1 C:3`), calcolando la somma esatta dei T-state di stallo lungo i 4 passi del ciclo I/O senza avanzare i contatori della ULA (l'avanzamento avviene **esclusivamente** tramite le successive chiamate a `ULA.Emulate()`!).
4. **Verifica Rigorosa in `ula_timing_test.go`:**
   - Test invariante `Emulate() = 1 T-state` (singoli passi, non-interferenza di `Read`/`Write`/`In`/`Out` sui contatori, `69.888` T-state per frame, toggle `FLASH` a `16 * 69.888 = 1.118.208` T-state).
   - Test `/INT` (asserito esattamente per 32 T-state, sia in `TimingLate` sia in `TimingEarly`).
   - Test esaustivo contesa memoria (`14336` Late e `14335` Early) su tutte le 312 × 224 coordinate e test dei 4 pattern di contesa I/O.
   - Test ciclo-per-ciclo del `FloatingBus` e dell'allineamento pixel nel framebuffer `352×288` (incluso cambio `OUT (0xFE)` mid-scanline!).

### Gate di Uscita Fase 6
- `go test -v ./src/hardware/ula_ferranti_rev1 -run "TestTiming"` passa al 100%.

---

## Fase 7 — Integrazione, Validazione, Profiling e Documentazione Finale *(Da eseguire)*

### Obiettivo
Integrare la ULA con la CPU Z80 ciclo-accurata (`src/hardware/z80`) in esecuzione headless ciclo-per-ciclo, validare l'interazione reale CPU $\leftrightarrow$ ULA (interrupt IM1/IM2, HALT2INT, contesa codice/dati/IO, floating bus, tastiera, video), misurare le prestazioni NZB con benchmark e redigere la documentazione finale completa.

### Attività Operative

1. **Hook Opzionale I/O in `src/hardware/z80/bus.go` + Test Z80 (`src/hardware/z80/bus_io_test.go`):**
   - Aggiunta type-assertion opzionale in `Bus.Bind(bus IZ80Bus)` per `In(uint16) uint8`, `Out(uint16, uint8)` e `InterruptAcknowledge(uint16) uint8` (lasciando `src/references/iz80.go` intatto come richiesto da `z80/DESIGN.md`).
   - Verifica che l'intera suite esistente `go test ./src/hardware/z80/...` continui a passare senza regressioni, più nuovo test `TestBusOptionalIOAndIntAck`.
2. **Integrazione Macchina Headless Z80 + ULA (`ula_integration_test.go`):**
   - Costruzione di una mini-board di test Symphony (`Z80` + `ULA` + `ROM 16KB` + `RAM 48KB` + `Quartz` + `DisplayBuffer` + `AudioRender`), con loop master sincrono a 3.5 MHz:
     ```go
     // 1 tick di sistema = 1 T-state (3.5 MHz)
     ula.Emulate()
     if !ula.IsCPUClockStopped() {
         cpu.Emulate()
     }
     quartz.Emulate()
     ```
   - Scenari software Z80 reali eseguiti e verificati al T-state:
     - **Scenario A (`IM 1` + `EI; HALT`):** risveglio sul fronte `/INT` della ULA, push del `PC` sullo stack e salto esatto al vettore `0x0038`, scrittura in VRAM e verifica pixel RGBA risultanti nel `DisplayBuffer`.
     - **Scenario B (Finestra `/INT` di 32 T-state):** CPU in `DI` per 40 T-state a cavallo di `tFrame = 0..31` seguito da `EI`: verifica che l'interrupt scaduto **non** venga servito (fedeltà all'impulso hardware di 32 T-state).
     - **Scenario C (Contesa Memoria & Porta `0xFE`):** esecuzione dello stesso loop Z80 in RAM alta `0x8000` (0 T-state di stallo) vs RAM contesa `0x4000` durante finestra attiva (verifica del numero esatto di T-state extra impiegati per via del blocco `CLKCPU`).
     - **Scenario D (Floating Bus Sniffing):** programma Z80 sincronizzato con `HALT` che esegue `IN A,(0xFF)` nella finestra attiva e cattura i byte attributo presenti in `0x5800`.
     - **Scenario E (Reset & WarmReset di Sistema):** reset coordinato CPU + ULA e verifica ripartenza deterministica da `PC = 0x0000`.
3. **Rigenerazione Finale Reflection & Controllo Pulizia:**
   - Riesecuzione di `go run . -g src/hardware/ula_ferranti_rev1` e verifica che `git diff` sui file generati sia stabile e riproducibile.
4. **Benchmark e Profiling NZB (`ula_bench_test.go`):**
   - Esecuzione di `go test -bench=. -benchmem ./src/hardware/ula_ferranti_rev1` (e profiling `cpu.prof` / `mem.prof` se necessario) su:
     - `BenchmarkULAEmulateSingleCycle`
     - `BenchmarkULAEmulateFullFrame69888`
     - `BenchmarkULAReadContendedAndUncontended`
     - `BenchmarkULAWriteVRAM`
     - `BenchmarkULAPortFEInAndOut`
   - Verifica `0 B/op` e `0 allocs/op` in tutti i percorsi caldi.
5. **Documentazione Finale (`src/hardware/ula_ferranti_rev1/README.md`):**
   - Redazione del `README.md` del componente coprendo tutti i **14 punti obbligatori della Sezione 10** di `skill_ferranti_ula_from_c64_pla.md`:
     1. Chip e revisione (`Ferranti 6C001E-7`, profili Issue 2/3 e Early/Late);
     2. Fonti tecniche;
     3. Livello di accuratezza effettivamente raggiunto e validato (T-state level a 3.5 MHz con output 2 px/T a 7 MHz, senza dichiarare gate/transistor-level non simulati);
     4. Ruolo del componente principale `ULA`;
     5. Responsabilità dei componenti interni (`TimingUnit`, `ContentionUnit`, `VideoUnit`, `RasterBeam`, `IOAudioUnit`);
     6. Ingressi e uscite;
     7. Modello temporale (`Emulate() = 1 T-state`);
     8. Stato interno;
     9. Lifecycle Symphony;
     10. Binding e integrazione con `Z80` e futura board ZX Spectrum;
     11. Proprietà e comandi esposti via reflection;
     12. Test e benchmark eseguiti con risultati reali misurati;
     13. Limitazioni note (es. granularità 1 T-state = 2 pixel anziché mezzo pixel clock a 14 MHz, assenza emulazione analogica PAL YUV composita/dot-crawl);
     14. Ipotesi operative documentate (es. stato deterministico di Power-On in `Reset()`).

### Gate di Uscita Finale (Fase 7)
- Tutte le suite `go test ./src/hardware/ula_ferranti_rev1/...` e `go test ./src/hardware/z80/...` superate.
- `go build ./...` dell'intero repository Symphony completato senza errori o warning.
- Benchmark eseguiti e riportati con metriche reali nel `README.md`.
