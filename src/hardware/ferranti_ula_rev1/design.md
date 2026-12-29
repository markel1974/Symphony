# Ferranti ULA (`6C001E-7`) — Documento di Analisi Architetturale, Specifica Hardware e Design Symphony

## Indice

1. [Scopo e Decisioni Architetturali Consolidate](#1-scopo-e-decisioni-architetturali-consolidate)
2. [Fase 1 — Mappa Architetturale del C64 PLA Reale e Convenzioni Symphony](#2-fase-1--mappa-architetturale-del-c64-pla-reale-e-convenzioni-symphony)
3. [Fase 2 — Identificazione del Chip, Varianti e Fonti Tecniche](#3-fase-2--identificazione-del-chip-varianti-e-fonti-tecniche)
4. [Specifica Hardware Completa — Ferranti `6C001E-7` (ZX Spectrum 48K PAL)](#4-specifica-hardware-completa--ferranti-6c001e-7-zx-spectrum-48k-pal)
5. [Modello Temporale Rigoroso (`Emulate() = 1 T-state`)](#5-modello-temporale-rigoroso-emulate--1-t-state)
6. [Fase 3 — Architettura Software del Package `ula_ferranti_rev1` (Paradigma PLA + NZB)](#6-fase-3--architettura-software-del-package-ula_ferranti_rev1-paradigma-pla--nzb)
7. [Contratti, Interfacce e Integrazione con `src/hardware/z80`](#7-contratti-interfacce-e-integrazione-con-srchardwarez80)
8. [Reflection, Generator e Proprietà/Comandi Esposti](#8-reflection-generator-e-proprietàcomandi-esposti)
9. [Piano di Verifica, Test e Benchmark](#9-piano-di-verifica-test-e-benchmark)

---

## 1. Scopo e Decisioni Architetturali Consolidate

Questo documento definisce il modello completo, verificabile e approvabile prima della codifica del componente **``** nel framework **Symphony**, conformemente a `skill_ferranti_ula_from_c64_pla.md`.

### 1.1 Invarianti Architetturali Inderogabili

1. **Invariante Temporale (`Emulate() = 1 clock`):**
   Ogni singola chiamata a `ULA.Emulate()` avanza lo stato interno della ULA di **esattamente un singolo ciclo di clock di sistema (1 T-state a 3.5000 MHz = 2 pixel clock a 7.0000 MHz)**. Nessuna chiamata può accorpare più cicli (né un carattere da 4 T-state, né un blocco di fetch da 8 T-state, né una scanline da 224 T-state, né un frame da 69.888 T-state), e nessun metodo di lettura/scrittura memoria o I/O può far avanzare di nascosto i contatori temporali della ULA.
2. **Invariante NZB (*Near Zero Branch*):**
   Il percorso caldo eseguito a ogni ciclo (`Emulate()`) e a ogni accesso bus (`Read`, `Write`, `In`, `Out`) minimizza le ramificazioni condizionali tramite **dispatch table di function values**, **tabelle di lookup (LUT) precalcolate** e **risoluzione delle varianti hardware in fase di `Setup`/`Bind`/riconfigurazione**, prendendo `src/hardware/c64_pla_rev1` (e per la scansione raster `src/hardware/mos6569_vic_rev1`) come riferimento architetturale concreto.

### 1.2 Decisioni di Progetto Confermate

| # | Decisione | Scelta Consolidata |
| :---: | :--- | :--- |
| **D1** | **Chip e Macchina di riferimento** | **Ferranti `6C001E-7`** su **Sinclair ZX Spectrum 48K PAL** (`69.888` T-state/frame), con opzioni configurabili a setup (senza branch runtime) per: **(a)** timing *Late* (`14336 T`, default `6C001E-7`) vs *Early* (`14335 T`), e **(b)** feedback `EAR/MIC` *Issue 3+* (`6C001E-6/-7`, default) vs *Issue 2* (`5C112E`). |
| **D2** | **Dominio di clock di `Emulate()`** | **3.5000 MHz (1 T-state CPU)** per chiamata, allineato 1:1 con `z80.Emulate()`. In ciascun T-state la ULA processa l'attività di bus/contesa/interrupt del T-state ed emette **2 pixel** a 7.0000 MHz. |
| **D3** | **Ruolo sul Bus Memoria e I/O** | La ULA funge anche da **router memoria a 4 banchi da 16 KB** (`addr >> 14`, implementando `references.IZ80Bus` + `WriteTriggers` a costo zero quando inattivi) e da **router I/O** (`port & 1`), integrandosi con `src/hardware/z80` tramite interfaccia opzionale asserita in `z80/bus.go` senza modificare `references.IZ80Bus`. |
| **D4** | **Output Video e Audio** | Framebuffer **`352×288` RGBA** (`256×192` area attiva centrata con `48 px` di bordo PAL sui 4 lati) verso `references.IDisplayBuffer`, più lo stato del nodo **audio `EAR`/`MIC`/`TAPE_IN`** (pin 28) notificato sul socket (`AudioOut(t, ear, mic, tape)`, solo ai cambiamenti più una sincronizzazione per frame, `t` = T-state assoluto). Tensioni del nodo, risposta analogica e ricampionamento a `44.100 Hz` verso `references.IAudioRender` appartengono allo stadio audio della board (`zx48_board_rev1`, `audio_stage.go`). |
| **D5** | **Semantica di Reset** | `Reset()` esegue un **Power-On Reset deterministico** (azzera/riallinea contatori `HC/VC/FC`, latch porta `0xFE`, pipeline video, `/INT`, `FloatingBus = 0xFF` e contesa); `WarmReset()` preserva i contatori video free-running (`HC/VC/FC`) come sul silicio reale privo di pin `/RESET`, azzerando solo gli stati transitori di stallo CPU. |

---

## 2. Fase 1 — Mappa Architetturale del C64 PLA Reale e Convenzioni Symphony

L'intero package `src/hardware/c64_pla_rev1` è stato ispezionato direttamente dal codice sorgente (`pla.go`, `bank_switcher.go`, `ports.go`, `factory.go`, `write_trigger.go`, `emulator_id.go`, `reflect_pla.go`, `reflect_ports.go`, `reflect_bankswitcher.go`, `README.md`), insieme a `src/references/ic64_pla.go` e `src/hardware/c64_board_rev1/board/pla_socket.go`.

### 2.1 Rilievi dal Codice Effettivo del PLA

1. **Discrepanza README vs Codice:** `c64_pla_rev1/README.md` menziona `memorymap.go` (`_memoryMap`) e `writetrigger.go`, mentre nel codice reale la tabella statica delle 32 configurazioni è `_bankSwitching` in `bank_switcher.go` e i trigger risiedono in `write_trigger.go`.
2. **Factory e Auto-Registrazione (`factory.go`, `src/hardware/factory.go`):**
   - `Identifier()` restituisce l'identificatore univoco del tipo componente (`"c64_pla"`).
   - `Factory.Create(parent, factory, label, instance)` delega a `NewPLA(...)`.
   - `init()` invoca `registry.RegisterComponentFactory(NewFactory())`, attivato via blank import `_ "github.com/markel1974/symphony/src/hardware/..."` in `src/hardware/factory.go`.
3. **`BaseComponent` e Registrazione tramite Reflector:**
   - Ogni componente (principale o interno) embedda `*component.BaseComponent` (`component.NewBaseComponent()`).
   - La registrazione nel `Node` dell'albero Symphony **non** è chiamata a mano nel costruttore, bensì delegata al costruttore generato `New<Struct>Reflect(self, factory, parent, identifier, instance, hardwareId)` che chiama internamente `r.BaseComponent.Register(...)` e registra proprietà (`PropertyAdd`) e comandi (`CommandAdd`).
   - Per il componente principale: `identifier = Identifier()` e `hardwareId = references.IdI<Name>(self, label, instance)` (formato `label:I<Name>:instance`).
   - Per i componenti interni: `identifier = "<camelName>"` e `hardwareId = references.IdInternalComponent(label, instance, "<PascalName>")` (formato `label:<PascalName>:instance`).
4. **Lifecycle Symphony:**
   - `New...`: alloca la struct, le slice/array di dispatch e registra il componente tramite `New...Reflect`.
   - `Setup() error`: recupera `cfg := b.GetFactory().GetConfig()` e istanzia i **componenti figli interni** (`NewBankSwitcher`, `NewPorts`).
   - `Bind(...) error`: invocato dal `Socket.Wire()` della `Board` durante `Board.Connect()`. Riceve interfacce tipizzate dei componenti collegati ed **estrae function values diretti** (`ram.Read`, `ram.Write`, `roms.KernalRead`, `vaSignals.GetVASignal`, `cs12.WriteRegister`, ecc.) per eliminare il costo di dispatch su interfaccia nel percorso critico.
   - `Connect() error`: hook post-binding.
   - `Internal() bool`: `false` sul componente principale (`PLA`), `true` sui sotto-componenti interni (`BankSwitcher`, `Ports`).
   - `EmulationRequired() bool` ed `Emulate()`: `Board.rebuildEmulation()` raccoglie `comp.Emulate` nella slice `Board.emulation` per tutti i componenti nella sequenza hardware con `EmulationRequired() == true`. Nel `PLA` vale `false` (chip puramente reattivo); in `VIC`, `Z80`, `MOS6510`, `Quartz` — e nella nostra **Ferranti ULA** — vale `true`.
   - `Reset()`: ripristina i componenti interni e ricostruisce la configurazione operativa attiva.
5. **Separazione Configurazione Dichiarativa vs Dispatch Operativo (Pattern NZB):**
   - `BankSwitcher.WriteConfig(idx)` confronta il nuovo indice mascherato con `m.index`: se identico, restituisce `(nil, false)` evitando ricostruzioni inutili.
   - `PLA.applyMemoryConfig` funge da "compilatore NZB": legge la riga dichiarativa e popola `bankRead[16]` e `bankWrite[16]`.
   - `WriteTriggers` viene inserito come closure wrapper in `bankWrite` **solo** quando `wTriggers.Len() > 0`; quando `Len() == 0`, `bankWrite` punta direttamente a `ram.Write` senza alcun `if` per accesso.

---

## 3. Fase 2 — Identificazione del Chip, Varianti e Fonti Tecniche

### 3.1 Identificazione del Chip Scelto

- **Produttore e Famiglia:** Ferranti Electronics Ltd., serie ULA (*Uncommitted Logic Array*) bipolare RTL/CML su processo **6C**.
- **Sigla esatta del chip:** **Ferranti `6C001E-7`** (package DIP-40), montato sulle schede madri Sinclair ZX Spectrum 48K PAL **Issue 4A, 4B, 5 e 6** (funzionalmente equivalente a livello logico alla `6C001E-6` delle schede **Issue 3 / 3B**, con margini `/RAS` stabilizzati).
- **Varianti supportate tramite configurazione statica a `Setup` (zero costo runtime):**
  1. **`TimingProfile`:**
     - `TimingLate` *(default `6C001E-7`)*: primo T-state conteso del frame a **`T = 14336`** rispetto al fronte di discesa di `/INT`.
     - `TimingEarly` *(`5C112E` / parte delle `6C001E-6`)*: primo T-state conteso del frame a **`T = 14335`** rispetto al fronte di discesa di `/INT`.
  2. **`BoardIssueProfile`:**
     - `BoardIssue3` *(default Issue 3 / 3B / 4A / 4B / 5 / 6)*: in assenza di segnale `TAPE_IN` esterno, il bit 6 letto da `IN A,(0xFE)` vale `1` solo se `EAR == 1` (`PortFE[4] == 1`); con `EAR == 0, MIC == 1` legge `0`.
     - `BoardIssue2` *(Issue 2 con `5C112E`)*: in assenza di segnale `TAPE_IN` esterno, il bit 6 letto da `IN A,(0xFE)` vale `1` se `EAR == 1` **oppure** `MIC == 1` (`(PortFE & 0x18) != 0`).

### 3.2 Fonti Tecniche e Convenzione di Classificazione Epistemica

Le specifiche del presente documento si fondano, nell'ordine di priorità richiesto, su:

1. **Chris Smith**, *The ZX Spectrum ULA: How to Design a Microcomputer*, ZX Design and Media, 2010 *(analisi gate-level dal die fotografato della Ferranti `6C001E-6`/`6C001E-7` e schemi interni dei contatori, pipeline video e arbitraggio clock)*.
2. **Sinclair Research Ltd.**, *ZX Spectrum Service Manual* (schemi elettrici ufficiali Issue 2, Issue 3B, Issue 4B).
3. **World of Spectrum / Sinclair ZX Spectrum Technical Reference** (sezioni *48KZX Spectrum Technical Information*, *Contended Memory*, *Contended I/O*, *Floating Bus*), misure hardware di **Philip Kendall**, **Richard Chandler** e **Mark Woodmass** (`HALT2INT`).
4. **Suite di validazione hardware:** Brendan Alford *ZX Spectrum Diagnostics ROM*, test `fusetest`, `floatingbus`, `halt2int`.

Nel seguito ogni elemento del modello è classificato esplicitamente come:
- **[FATTO]:** comportamento documentato direttamente sulle fonti hardware primarie (1–3).
- **[DEDUZIONE]:** conseguenza matematica/logica necessaria della traduzione del circuito continuo nel passo discreto di 1 T-state (`3.5 MHz`).
- **[IPOTESI]:** convenzione operativa adottata laddove l'hardware fisico è non-deterministico (es. stato di power-on dei flip-flop privi di linea `/RESET`).

---

## 4. Specifica Hardware Completa — Ferranti `6C001E-7` (ZX Spectrum 48K PAL)

### 4.1 Interfaccia Esterna del Chip e Segnali Modellati

Sul piano elettrico reale (**[FATTO]**), lo ZX Spectrum 48K divide i 64 KB di spazio di indirizzamento Z80 in:
- `0x0000–0x3FFF` (16 KB): **ROM di sistema** (abilitata da `/ROMCS` generato dalla ULA quando `A15=0, A14=0, /MREQ=0`, inibibile da periferiche esterne che tirano alta la linea `ROMCS`).
- `0x4000–0x7FFF` (16 KB): **DRAM bassa contesa** (8 chip 4116 gestiti direttamente dalla ULA tramite bus `MA0..MA6`, `/RAS`, `/CAS`, `/WE`, separati dal bus dati/indirizzi Z80 da resistori di isolamento da $470\,\Omega$ e multiplexer).
- `0x8000–0xFFFF` (32 KB): **DRAM alta non contesa** (chip 4532/4164 collegati direttamente al bus Z80 senza arbitraggio ULA).

| Segnale / Canale | Direzione (lato ULA) | Condizione di Attivazione e Semantica Hardware | Classificazione |
| :--- | :--- | :--- | :---: |
| `CLK14` $\rightarrow$ `PixelClk` / `CLKCPU` | In $\rightarrow$ Out | Master clock `14.000000 MHz` $\rightarrow$ pixel shift `7.000000 MHz` $\rightarrow$ clock Z80 `3.500000 MHz`. Durante la contesa la ULA mantiene `CLKCPU` fermo a livello alto (`1..6` T-state). | **[FATTO]** |
| `A15`, `A14`, `/MREQ`, `/RD`, `/WR` | Ingresso $\leftarrow$ Z80 | Decodifica `0x0000–0x3FFF` (ROM, scritture ignorate), `0x4000–0x7FFF` (RAM contesa), `0x8000–0xFFFF` (RAM non contesa). | **[FATTO]** |
| `A0`, `A8..A15`, `/IORQ`, `/RD`, `/WR` | Ingresso $\leftarrow$ Z80 | Qualsiasi porta I/O pari (`A0 == 0` con `/IORQ == 0`) seleziona la ULA e innesca la contesa I/O sul ciclo `T2` dell'accesso I/O. Le linee `A14=1, A15=0` durante `/IORQ == 0` causano inoltre contesa sui cicli dell'operazione I/O anche per `A0 == 1`. | **[FATTO]** |
| `/INT` | Uscita $\rightarrow$ Z80 | Impulso attivo basso generato una volta per frame (`vc == 248`) della durata fissa di **32 T-state** (`64` cicli a 7 MHz). Non ha latch di acknowledge: se la CPU tiene `IFF1=0` (`DI`) per tutti i 32 T-state, l'interrupt va perso. | **[FATTO]** |
| `K0..K4` (Matrice Tastiera `8×5`) | Ingresso $\leftarrow$ Tastiera | 8 mezze-righe (`Row 0..7`, selezionate dai bit `A8..A15` posti a `0`) × 5 colonne (`Bit 0..4`, logica attiva bassa: `0` = premuto, `1` = rilasciato). Se più linee tra `A8..A15` sono a `0`, il risultato sui bit `0..4` è l'**AND bit-a-bit** di tutte le mezze-righe selezionate. | **[FATTO]** |
| `PortFE` Write (`D0..D4`) | Ingresso $\leftarrow$ Z80 | Su `OUT` con `A0 == 0`: `D2..D0` = colore bordo (`0..7`, sempre `Bright = 0`); `D3` = uscita `MIC`; `D4` = uscita `EAR` (beeper). I bit `D7..D5` non sono memorizzati dalla ULA. | **[FATTO]** |
| `PortFE` Read (`D0..D7`) | Uscita $\rightarrow$ Z80 | Su `IN` con `A0 == 0`: `D4..D0` = colonne tastiera `K4..K0`; `D5 = 1`; `D6` = livello pin `EAR/TAPE_IN` (combinato col feedback `EAR`/`MIC` secondo Issue 2 o Issue 3); `D7 = 1`. *(Maschera fissa bit 5 e 7: `0xA0`)*. | **[FATTO]** |
| `FloatingBus` (`IN` con `A0 == 1`) | Uscita $\rightarrow$ Z80 | Quando la CPU legge da una porta dispari non pilotata da periferiche esterne (`A0 == 1`, es. `0xFF`), attraverso i resistori da $470\,\Omega$ legge il byte presente in quell'esatto T-state sul bus DRAM interno della ULA (`Bitmap` o `Attr` negli slot di fetch, `0xFF` negli slot liberi, nei bordi e nei blanking). | **[FATTO]** |
| `VRAM` DMA (`0x4000–0x5AFF`) | Lettura diretta RAM | La ULA legge direttamente dalla RAM bassa il bitmap (`0x4000–0x57FF`, 6144 byte) e gli attributi (`0x5800–0x5AFF`, 768 byte) con priorità assoluta rispetto alla CPU. | **[FATTO]** |

### 4.2 Stato Interno Sequenziale e Registri

1. **Contatore Orizzontale `hcT` (`uint8`, range `0..223`):**
   Rappresenta i bit `C8..C1` del contatore hardware a 9 bit `C[8:0]` (`0..447` a 7 MHz, dove `C = 2*hcT` nel primo semipasso a 7 MHz e `2*hcT + 1` nel secondo semipasso a 7 MHz) **[DEDUZIONE]**.
2. **Contatore Verticale `vc` (`uint16`, range `0..311`):**
   Contatore hardware `V[8:0]` a 9 bit che avanza di `+1` quando `hcT` passa da `223` a `0`, e riparte da `0` dopo `311` (312 linee totali) **[FATTO]**.
3. **Contatore Flash `fc` (`uint8`, range `0..31`):**
   Contatore hardware a 5 bit incrementato di `+1` (modulo 32) una volta a frame (alla transizione `vc: 311 -> 0` o inizio frame). Il bit `fc >> 4` (`0` o `1`, inversione ogni 16 frame) pilota lo scambio `INK`/`PAPER` per le celle con `Attr[7] == 1` **[FATTO]**.
4. **Pipeline Video Hardware:**
   - `bitmapLatch` (`uint8`): latch temporaneo per il byte pixel pre-caricato dalla VRAM **[FATTO]**.
   - `attrLatch` (`uint8`): latch temporaneo per il byte attributo pre-caricato dalla VRAM **[FATTO]**.
   - `shiftReg` (`uint8`): registro a scorrimento caricato ogni 4 T-state (8 pixel) con `bitmapLatch` e shiftato a sinistra di 2 bit per T-state (`bit 7` = primo pixel a 7 MHz, `bit 6` = secondo pixel a 7 MHz) **[FATTO]**.
   - `outputAttr` (`uint8`): attributo attivo sincronizzato con gli 8 pixel in uscita da `shiftReg` (`bits 2..0` = `INK`, `bits 5..3` = `PAPER`, `bit 6` = `BRIGHT`, `bit 7` = `FLASH`) **[FATTO]**.
   - `borderColor` (`uint8`, `0..7`): colore attivo del bordo caricato da `OUT` su porta pari (`data & 0x07`) **[FATTO]**.
   - `floatingBusByte` (`uint8`): valore corrente sul data bus interno ULA/DRAM (`0xFF` quando la ULA non sta leggendo un byte dalla VRAM) **[FATTO]**.
5. **Registri I/O, Tastiera e Audio:**
   - `portFELatch` (`uint8`): ultimi 5 bit scritti sulla porta ULA (`data & 0x1F`) **[FATTO]**.
   - `keyRows` (`[8]uint8`): stato corrente delle 8 mezze-righe della matrice tastiera (`bits 4..0`, `0x1F` = nessun tasto premuto) **[FATTO]**.
   - `tapeIn` (`bool` / `uint8`): livello corrente del segnale esterno `EAR/TAPE_IN` proveniente dal registratore **[FATTO]**.
6. **Stato Interrupt e Contesa:**
   - `intActive` (`bool`): vero durante i 32 T-state in cui `/INT` è asserito basso **[FATTO]**.
   - `cpuStallRemaining` (`uint8`): numero di T-state residui per i quali `CLKCPU` rimane bloccato a livello alto a seguito di un accesso conteso **[DEDUZIONE]**.

### 4.3 Indirizzamento Non Lineare della VRAM e Palette PAL

- **Formula Hardware Indirizzo Bitmap (`y = 0..191`, colonna carattere `col = 0..31`):** **[FATTO]**
  $$\text{BitmapAddr}(y, col) = \texttt{0x4000} \;\mid\; ((y \ \& \ \texttt{0xC0}) \ll 5) \;\mid\; ((y \ \& \ \texttt{0x07}) \ll 8) \;\mid\; ((y \ \& \ \texttt{0x38}) \ll 2) \;\mid\; col$$
  *(Composizione bit: `0 1 0 | Y7 Y6 | Y2 Y1 Y0 | Y5 Y4 Y3 | X4 X3 X2 X1 X0`, range `0x4000..0x57FF`).*
- **Formula Hardware Indirizzo Attributo (`y = 0..191`, `col = 0..31`):** **[FATTO]**
  $$\text{AttrAddr}(y, col) = \texttt{0x5800} \;\mid\; ((y \gg 3) \ll 5) \;\mid\; col$$
  *(Composizione bit: `0 1 0 1 1 0 | Y7 Y6 Y5 Y4 Y3 | X4 X3 X2 X1 X0`, range `0x5800..0x5AFF`).*
- **Palette 16 Colori RGBA (8 Normali + 8 Bright, ordine hardware `GRB` sui bit `2, 1, 0`):** **[FATTO]**
  - `bit 0` = **Blue**, `bit 1` = **Red**, `bit 2` = **Green** (`0` = Black, `1` = Blue, `2` = Red, `3` = Magenta, `4` = Green, `5` = Cyan, `6` = Yellow, `7` = White).
  - Livelli RGB standard: `0x00` (off), `0xD8` (normale, `Bright=0`), `0xFF` (intenso, `Bright=1`); `Black` resta `(0x00, 0x00, 0x00, 0xFF)` sia con `Bright=0` sia con `Bright=1` **[FATTO]**.

### 4.4 Semantica di `Reset()` vs `WarmReset()`

- Sul chip fisico `6C001E-7` **non esiste un pin `/RESET`** (**[FATTO]**): premendo un tasto di reset collegato allo Z80 i contatori `HC`, `VC`, `FC` continuano a scorrere liberamente.
- **`ULA.Reset()` (Power-On Reset deterministico — [IPOTESI OPERATIVA CONFERMATA D5]):**
  - Posiziona `(vc, hcT)` esattamente sull'origine del frame relativa a `/INT` (`vc = 248`, `hcT = 0` per *Late timing* `14336 T`; `vc = 248`, `hcT = 1` per *Early timing* `14335 T`), così che il primo ciclo `Emulate()` dopo `Reset()` corrisponda a **`tFrame = 0`** (asserzione `/INT`), allineandosi alla convenzione universale delle test suite ZX Spectrum.
  - Azzera `fc = 0`, `portFELatch = 0x00`, `borderColor = 0`, `bitmapLatch = 0`, `attrLatch = 0`, `shiftReg = 0`, `outputAttr = 0`, `floatingBusByte = 0xFF`, `cpuStallRemaining = 0`, `intActive = false`, `tapeIn = 0`, rilascia la matrice `keyRows = [8]uint8{0x1F, ...}` e svuota i buffer scanline/audio.
- **`ULA.WarmReset()` (Reset caldo macchina — [FATTO] + [DEDUZIONE]):**
  - Non altera `hcT`, `vc`, `fc` né i latch video in scansione; azzera esclusivamente `cpuStallRemaining = 0` (rilascio immediato `CLKCPU`).

---

## 5. Modello Temporale Rigoroso (`Emulate() = 1 T-state`)

### 5.1 Coordinate Temporali del Frame PAL (`69.888` T-state)

La relazione tra i contatori hardware interni `(vc, hcT)` e il contatore T-state di frame `tFrame` (`0..69887`, con `tFrame = 0` sul fronte di discesa di `/INT`) è una biiezione esatta:

- **Struttura verticale (`vc = 0..311`, 312 linee da 224 T-state):**
  - `vc = 0..191` (**192 linee**): righe dell'area display attiva (`256×192`), soggette a fetch VRAM e contesa memoria/I/O.
  - `vc = 192..239` (**48 linee**): bordo inferiore visibile nel viewport `352×288`.
  - `vc = 240..247` (**8 linee**): margine inferiore fuori viewport / pre-blanking.
  - `vc = 248..255` (**8 linee**): **Vertical Blank (`VBlank`)** e **Vertical Sync (`VSync` su `vc = 248..251`)**.
  - `vc = 256..263` (**8 linee**): post-blanking / margine superiore fuori viewport.
  - `vc = 264..311` (**48 linee**): bordo superiore visibile nel viewport `352×288`.
  - *Verifica somma:* $192 + 48 + 8 + 8 + 8 + 48 = \mathbf{312\text{ linee}}$; linee visibili nel framebuffer: $48\text{ (top)} + 192\text{ (paper)} + 48\text{ (bottom)} = \mathbf{288\text{ linee}}$ (tutte strettamente esterne a `VBlank`)!

- **Origine di `/INT` e spiegazione fisica esatta di *Late (`14336`)* vs *Early (`14335`)*:**
  - Dalla riga `vc = 248` alla riga `vc = 311` inclusa intercorrono esattamente $(311 - 248 + 1) = 64\text{ linee} = 64 \times 224 = \mathbf{14.336\text{ T-state}}$.
  - **Profilo `TimingLate` (`6C001E-7` default):** `/INT` è asserito basso per 32 T-state da `(vc = 248, hcT = 0)` a `(vc = 248, hcT = 31)` e deasserito a `(vc = 248, hcT = 32)`. La distanza dall'inizio di `/INT` al primo ciclo conteso `(vc = 0, hcT = 0)` è esattamente **`14.336` T-state** **[FATTO]**.
  - **Profilo `TimingEarly` (`14335`):** a causa del ritardo interno di 1 T-state sulla generazione di `/INT` rispetto a `CLKCPU`, `/INT` è asserito basso per 32 T-state da `(vc = 248, hcT = 1)` a `(vc = 248, hcT = 32)` e deasserito a `(vc = 248, hcT = 33)`. I contatori video/DRAM `(vc, hcT)` sono identici, ma la distanza dall'inizio di `/INT` a `(vc = 0, hcT = 0)` diventa $14336 - 1 = \mathbf{14.335\text{ T-state}}$ **[FATTO]**.

### 5.2 Struttura Orizzontale di una Scanline (`hcT = 0..223`, 224 T-state = 448 pixel)

Tenendo conto della latenza hardware di pipeline di **4 T-state (8 pixel)** tra l'inizio della finestra di contesa/fetch (`hcT = 0`) e l'uscita del primo pixel attivo dallo `ShiftRegister` (`hcT = 4`):

| Intervallo `hcT` | Durata (T-state) | Pixel (7 MHz) | Attività Video e Bus della ULA | Mapping Orizzontale nel Framebuffer `352×288` |
| :---: | :---: | :---: | :--- | :--- |
| `204..223` *(linea prec.)* + `0..3` | `20 + 4 = 24 T` | `48 px` | Emissione **Bordo Sinistro** (`borderColor`). Nei T-state `hcT = 0..3` (su `vc = 0..191`) inizia in parallelo la contesa e il pre-fetch della colonna `0`! | `x = 0..47` (`48 px` bordo SX) |
| `4..127` | `124 T` | `248 px` | Su `vc = 0..191`: emissione pixel attivi (`x = 48..295`) dallo `ShiftRegister` + fetch VRAM colonne `0..31` e contesa attiva. Sulle linee di bordo: emissione `borderColor`. | `x = 48..295` |
| `128..131` | `4 T` | `8 px` | Su `vc = 0..191`: contesa terminata (`delay = 0`, `floatingBus = 0xFF`), lo `ShiftRegister` completa l'emissione degli ultimi 8 pixel della colonna `31` (`x = 296..303`). | `x = 296..303` *(totale area attiva `x = 48..303` = `256 px`)* |
| `132..155` | `24 T` | `48 px` | Emissione **Bordo Destro** (`borderColor`). Al termine di `hcT = 155`: **`RasterBeam.Commit()`** della scanline visibile `yOut` (`0..287`) su `IDisplayBuffer`. | `x = 304..351` (`48 px` bordo DX) |
| `156..203` | `48 T` | `96 px` | **Horizontal Retrace / HBlank + HSync** (nessuna scrittura sul viewport visibile `352×288`; a `hcT = 204` si apre il buffer della riga visibile successiva). | *(Fuori viewport: HBlank/HSync)* |

*Verifica somma orizzontale:* $24 + 124 + 4 + 24 + 48 = \mathbf{224\text{ T-state}}$ ($448\text{ pixel}$); pixel visibili per riga: $48\text{ (SX)} + 256\text{ (attivi)} + 48\text{ (DX)} = \mathbf{352\text{ pixel}}$ centrati simmetricamente!

### 5.3 Pipeline Micro-Ciclica di 8 T-state (`vc = 0..191`, `hcT = 0..127`)

Per ciascuno dei 16 blocchi `b = hcT >> 3` (`b = 0..15`, colonne carattere `col0 = 2*b` e `col1 = 2*b + 1`), con `phase = hcT & 7`:

| `phase` (`hcT & 7`) | `tFrame` Blocco 0 (*Early* / *Late*) | Ritardo Contesa (`delay`) | Operazione Bus VRAM ULA | Valore `FloatingBus` (`IN` dispari) | Operazione `ShiftRegister` & Emissione 2 Pixel |
| :---: | :---: | :---: | :--- | :---: | :--- |
| **`0`** | `14335` / `14336` | **`6`** | Avvio ciclo DRAM (`/RAS` setup) | `0xFF` | Se `b == 0` (`hcT == 0`): emette 2 px bordo SX.<br>Se `b > 0` (`hcT == 8,16..120`): carica `shiftReg = bitmapLatch`, `outputAttr = attrLatch` (di `col1` del blocco `b-1`) ed emette px `0,1`. |
| **`1`** | `14336` / `14337` | **`5`** | Indirizzamento DRAM | `0xFF` | Se `b == 0`: 2 px bordo SX; altrimenti shift ed emette px `2,3`. |
| **`2`** | `14337` / `14338` | **`4`** | Arbitraggio / Pre-CAS | `0xFF` | Se `b == 0`: 2 px bordo SX; altrimenti shift ed emette px `4,5`. |
| **`3`** | `14338` / `14339` | **`3`** | **Fetch `Bitmap(2*b)`** $\rightarrow$ `bitmapLatch` | **`Bitmap(2*b)`** | Se `b == 0`: ultimi 2 px bordo SX (`x=46,47`); altrimenti shift ed emette px `6,7`. |
| **`4`** | `14339` / `14340` | **`2`** | **Fetch `Attr(2*b)`** $\rightarrow$ `attrLatch` | **`Attr(2*b)`** | **Carica `shiftReg = bitmapLatch`, `outputAttr = attrLatch`** (colonna `2*b`) ed emette px `0,1`! |
| **`5`** | `14340` / `14341` | **`1`** | **Fetch `Bitmap(2*b+1)`** $\rightarrow$ `bitmapLatch` | **`Bitmap(2*b+1)`** | Shift `shiftReg` ed emette px `2,3` di `2*b`. |
| **`6`** | `14341` / `14342` | **`0`** | **Fetch `Attr(2*b+1)`** $\rightarrow$ `attrLatch` | **`Attr(2*b+1)`** | Shift `shiftReg` ed emette px `4,5` di `2*b`. *(Delay `0`: un nuovo ciclo CPU qui andrebbe a `/MREQ` in `phase 7` libero)*. |
| **`7`** | `14342` / `14343` | **`0`** | Bus DRAM libero | `0xFF` | Shift `shiftReg` ed emette px `6,7` di `2*b`. |

E nei 4 T-state di coda `hcT = 128..131` (subito dopo `b = 15, phase = 7`):
- `hcT = 128`: `floatingBusByte = 0xFF`, carica `shiftReg = bitmapLatch` (`Bitmap(31)`), `outputAttr = attrLatch` (`Attr(31)`), emette px `0,1` della colonna `31`.
- `hcT = 129..131`: `floatingBusByte = 0xFF`, shift ed emette px `2..7` della colonna `31`.

### 5.4 Regole di Contesa Memoria e Contesa I/O

1. **Contesa Memoria (`0x4000–0x7FFF`, cioè `(addr & 0xC000) == 0x4000`):** **[FATTO]**
   Quando la CPU avvia un accesso in lettura o scrittura su `0x4000–0x7FFF` al T-state `(vc, hcT)`, subisce uno stallo di `CLKCPU` pari a `delayTable[vc][hcT]` (`6, 5, 4, 3, 2, 1, 0, 0` per `vc \in [0..191]` e `hcT \in [0..127]`, `0` ovunque altrove).
2. **Contesa I/O (ciclo macchina I/O Z80 da 4 T-state `T1, T2, Tw, T3` su porta 16-bit `port`):** **[FATTO]**
   Definiti `highContended = ((port & 0xC000) == 0x4000)` e `evenPort = ((port & 0x0001) == 0)`, la tabella hardware a 4 casi (`ioMode = (highContended << 1) | evenPort`) è:

| Indice `ioMode` | `port & 0xC000` | `port & 1` (`A0`) | Pattern Hardware sui 4 T-state I/O | Spiegazione Elettrica |
| :---: | :---: | :---: | :--- | :--- |
| `0` (`00b`) | $\neq \texttt{0x4000}$ | `1` (dispari) | **`N:4`** | Nessuna contesa (`0` T-state aggiuntivi). |
| `1` (`01b`) | $\neq \texttt{0x4000}$ | `0` (pari, ULA) | **`N:1, C:3`** | `T1` libero; su `T2` (`/IORQ=0, A0=0`) la ULA applica la contesa del T-state `t + 1`. |
| `2` (`10b`) | `== 0x4000` | `1` (dispari) | **`C:1, C:1, C:1, C:1`** | `A15=0, A14=1` sul bus indirizzi induce contesa ULA a ognuno dei 4 T-state del ciclo I/O. |
| `3` (`11b`) | `== 0x4000` | `0` (pari, ULA) | **`C:1, C:3`** | Contesa su `T1` (per `A14=1,A15=0`), avanza 1 T-state, poi contesa su `T2` (per `A0=0, /IORQ=0`). |

### 5.5 Ordine Esatto degli Eventi Dentro un Singolo `ULA.Emulate()`

Ogni chiamata a `ULA.Emulate()` esegue nell'ordine:

1. **Decremento eventuale contatore stallo CPU (`cpuStallRemaining`):** se `> 0`, decrementa di 1 T-state (rilasciando la linea `CLKCPU` inhibit quando raggiunge `0`).
2. **Gestione linea `/INT`:** tramite funzione di linea pre-selezionata (attiva solo su `vc == 248`), asserisce `irqTrigger()` all'inizio della finestra di 32 T-state e invoca `irqClear()` al termine del 32° T-state.
3. **Esecuzione dello slot NZB `currLinePhases[hcT]()`:**
   - Aggiorna `floatingBusByte` (ed effettua eventuale fetch `ramLowRead(vramAddr)` in `bitmapLatch` o `attrLatch`).
   - Carica/shifta `shiftReg` e depone esattamente **2 pixel RGBA** nel buffer di scanline di `RasterBeam` (oppure `Commit()` a `hcT == 155`, o no-op video durante HBlank/VBlank).
4. **Audio:** nessun lavoro per T-state. Il nodo `EAR`/`MIC`/`TAPE_IN` è notificato sul socket (`AudioOut`) dai percorsi porta `0xFE` / `SetTapeIn` solo quando cambia, con il T-state assoluto; al wrap di frame viene ri-notificato per far avanzare il tempo dello stadio analogico della board.
5. **Avanzamento Contatori (`hcT++`):**
   - Se `hcT < 224`: termina il ciclo.
   - Se `hcT == 224`: `hcT = 0`, avanza `vc` (`0..311`), aggiorna i puntatori precalcolati della nuova scanline (`currLinePhases`, `currContentionRow`, `currVRAMRow`, `yOut`); al wrap di fine frame incrementa `fc = (fc + 1) & 0x1F`, aggiorna il puntatore LUT palette `currAttrLUT = &attrPairRGBA[fc >> 4]`, ri-notifica il nodo audio (`AudioOut`) e notifica `vBlankTrigger()`.

---

## 6. Fase 3 — Architettura Software del Package `ula_ferranti_rev1` (Paradigma PLA + NZB)

### 6.1 Distinzione Esplicita: Riuso Paradigma PLA vs Logica Specifica ULA

- **Elementi riutilizzati dal paradigma `c64_pla_rev1`:**
  - Struttura `Factory` + auto-registrazione `init()` in `src/registry` + blank import in `src/hardware/factory.go`.
  - Embedding `*component.BaseComponent` e generazione automatica dei file `reflect_*.go` tramite `component.Generator` (`exporter.go`).
  - Gerarchia **Coordinatore (`Internal() = false`) + Unità Interne (`Internal() = true`)** istanziate in `Setup()` e collegate in `Bind(...)`.
  - Estrazione di **function values diretti** in `Bind(...)` per azzerare chiamate su interfaccia nei percorsi critici.
  - Dispatch table di memoria (`memRead[4]`, `memWrite[4]`) compilate da `applyMemoryConfig()` + `WriteTriggers` opzionali installati **solo** quando `wTriggers.Len() > 0`.
- **Elementi vietati (non copiati dal PLA/CPU) e sostituiti dal modello reale della ULA:**
  - Nessuna mappa C64 a 16 banchi da 4 KB, nessun `_bankSwitching[32][16]`, nessun `Ports` `$00/$01` MOS 6510, nessun write-through sotto la ROM (`0x0000–0x3FFF` scarta le scritture).
  - Nessun modello `cpu.next` a micro-op di istruzione: la ULA usa un **modello sincrono raster a contatori e tabelle di fase per scanline** (`[224]func()`).

### 6.2 Componenti Interni e Responsabilità

```mermaid
flowchart TD
    Board["Board / Socket"] -->|Bind| ULA["ULA (ula.go)\nCoordinatore, Router Memoria 4x16KB + I/O 2-way NZB\nInternal() = false | EmulationRequired() = true"]
    ULA --> TU["TimingUnit (timing_unit.go)\nContatori hcT (0..223), vc (0..311), fc (0..31)\nProfili Early/Late e generazione /INT (32 T)"]
    ULA --> CU["ContentionUnit (contention_unit.go)\ndelayTable[312][224], calcolo contesa Mem & IO (4 modi)\nStato cpuStallRemaining e callback CLKCPU inhibit"]
    ULA --> VU["VideoUnit (video_unit.go)\nPipeline 8-T, shiftReg, bitmap/attrLatch, borderColor,\nfloatingBusByte, LUT indirizzi VRAM e LUT 2-pixel RGBA"]
    VU --> RB["RasterBeam (raster_beam.go)\nBuffer scanline 352x4 byte RGBA\nCommit riga su IDisplayBuffer"]
    ULA --> IAU["IOAudioUnit (io_audio_unit.go)\nLatch 0xFE, matrice tastiera 8x5 + LUT AND 256 maschere?\nSoglia Issue 2/3, decimatore audio 3.5MHz -> 44.1kHz"]
```

1. **`ULA` (`ula.go` — `Internal() == false`):**
   - Coordina le unità interne, espone `Emulate()` (1 T-state), `Read(addr)` / `Write(addr, val)` (`memRead[addr>>14]` / `memWrite[addr>>14]`), `In(port)` / `Out(port, val)` (`ioRead[port&1]` / `ioWrite[port&1]`), `InterruptAcknowledge(pc)` (`0xFF` sul bus dati libero dello ZX Spectrum per IM0/IM2 senza periferiche vettoriali), `Reset()`, `WarmReset()` e `SetWriteTrigger` / `RemoveRamTrigger`.
2. **`TimingUnit` (`timing_unit.go` — `Internal() == true`):**
   - Mantiene `hcT`, `vc`, `fc`, `frameCount`, `timingProfile` (`Late`/`Early`), `intStartHC` (`0` o `1`), `intEndHC` (`32` o `33`), `intActive`.
   - Gestisce l'avanzamento atomico di 1 T-state e notifica a `ULA` esclusivamente i cambi di riga (`hcT == 0`) e di frame (`vc == 248, hcT == intStartHC` / `vc == 0`).
3. **`ContentionUnit` (`contention_unit.go` — `Internal() == true`):**
   - Precalcola `lineDelayActive[224]` (`6,5,4,3,2,1,0,0` ripetuto 16 volte su `0..127`, `0` su `128..223`) e `lineDelayIdle[224]` (tutti `0`), puntando `currDelayRow` alla riga corrente senza moltiplicazioni né `if` su `vc`/`hcT`!
   - Espone `ContendMemory(hcT)` (`delay := currDelayRow[hcT]`) e `ContendIO(port, vc, hcT)` tramite dispatch array `[4]func(vc uint16, hcT uint8) uint8` indicizzato da `((port & 0xC000 == 0x4000) << 1) | (port & 1 == 0)`.
   - Mantiene `cpuStallRemaining` e notifica la linea di clock-inhibit `onCPUStall(bool)` verso CPU/Socket.
4. **`VideoUnit` (`video_unit.go` — `Internal() == true`) & `RasterBeam` (`raster_beam.go` — `Internal() == true`):**
   - Precalcola a `Setup`:
     - `vramBitmapAddr[192][32]uint16` e `vramAttrAddr[192][32]uint16` (zero bit-twiddling in `Emulate()`!).
     - `attrPairRGBA[2][256][4][8]uint8`: per `flashState \in {0, 1}`, `attr \in [0..255]` e coppia di 2 bit pixel `pair \in [0..3]` (`(shiftReg >> 6) & 3`), fornisce direttamente gli **8 byte RGBA** dei 2 pixel emessi in 1 T-state (**zero branch su `FLASH`, `BRIGHT`, `INK`, `PAPER` nel ciclo caldo!**).
     - `borderPairRGBA[8][8]uint8`: per `borderColor \in [0..7]`, fornisce direttamente gli **8 byte RGBA** di 2 pixel di bordo.
     - Le tabelle di 224 funzioni `activeDisplayLine[224]func()`, `visibleBorderLine[224]func()` e `blankingLine[224]func()` selezionate una sola volta a inizio scanline!
5. **`IOAudioUnit` (`io_audio_unit.go` — `Internal() == true`):**
   - Mantiene `portFELatch`, `keyRows[8]`, `tapeIn`, `issueProfile` (`Issue3` / `Issue2`).
   - **Ottimizzazione NZB Tastiera:** mantiene una LUT `keyScanLUT[256]uint8` ricalcolata **solo** quando cambia lo stato di un tasto (`SetKeyRow` / `SetKey`, evento umano raro a $<100\text{ Hz}$) che per ogni possibile byte alto `A8..A15` (`port >> 8`) contiene già il risultato combinato in AND delle 8 mezze-righe (`bits 4..0`)! Di conseguenza `ReadPortFE(port)` diventa una singola istruzione branchless:
     `return 0xA0 | u.earBit6Mask | u.keyScanLUT[port>>8]`!
   - **Ottimizzazione NZB Audio & Feedback `EAR/MIC`:** una LUT `earFeedbackLUT[2][32][2]uint8` (`[issueProfile][portFELatch][tapeIn]`) aggiorna `earBit6Mask` (`0x00` o `0x40`) e `currentAudioSample` (`float32` da tabella DAC a 4 livelli `[EAR][MIC]`) **solo** quando cambia `OUT (0xFE)` o `SetTapeIn`, rendendo sia `IN (0xFE)` sia il campionamento audio per T-state privi di `if`!
   - **Uscita audio:** la ULA espone solo lo stato del pin 28 (`AudioOut` sul socket, a fronti). Lo stadio analogico fa parte della board (`zx48_board_rev1`, `audio_stage.go`), non è un componente separato: tensioni del nodo per Issue, filtro RC del circuito altoparlante risolto in forma chiusa tra i fronti, media esatta per finestra di campione a `44.100 Hz`, DC blocker e chunk da `882` `float32` verso `IAudioRender`.

### 6.3 Routing Memoria a 4 Banchi da 16 KB (Pattern PLA)

Lo spazio a 64 KB è partizionato in 4 banchi da 16 KB (`bank := addr >> 14`, mask `0x03`):

| Banco (`addr >> 14`) | Intervallo Indirizzi | `memRead[bank]` | `memWrite[bank]` (senza trigger) | `memWrite[bank]` (con `WriteTriggers` attivi) |
| :---: | :---: | :--- | :--- | :--- |
| **`0`** | `0x0000–0x3FFF` | `romRead(addr)` *(o open-bus/periferica se `romcs == true`)* | `writeROMSink` *(no-op)* | `writeROMSink` *(la ROM non è scrivibile)* |
| **`1`** | `0x4000–0x7FFF` | `readContendedRAM` *(applica contesa + `ramRead(addr)`)* | `writeContendedRAM` *(applica contesa + `ramWrite(addr, d)`)* | `writeContendedRAMTriggered` *(contesa + `ramWrite` + `wTriggers.Exec`)* |
| **`2`** | `0x8000–0xBFFF` | `ramRead(addr)` *(diretto, 0 contesa)* | `ramWrite(addr, d)` *(diretto, 0 contesa)* | `writeUncontendedRAMTriggered` |
| **`3`** | `0xC000–0xFFFF` | `ramRead(addr)` *(diretto, 0 contesa)* | `ramWrite(addr, d)` *(diretto, 0 contesa)* | `writeUncontendedRAMTriggered` |

Se una periferica esterna alza la linea `SetROMCS(true)`, `applyMemoryConfig()` sostituisce `memRead[0]` con il lettore esterno o open-bus, esattamente come `PLA.applyMemoryConfig` nel C64!

---

## 7. Contratti, Interfacce e Integrazione con `src/hardware/z80`

### 7.1 Nuovo Contratto `src/references/iferranti_ula.go`

Seguiremo rigorosamente le convenzioni di `src/references/ic64_pla.go` e `src/references/imos6569_vic.go`:

- `IFerrantiULASocket`: callback verso la `Board` / CPU:
  - `IRQTrigger()` / `IRQClearTrigger()` (collegati a `z80.TriggerIRQ` / `z80.ClearIRQ`)
  - `CPUStall(stalled bool)` (notifica inibizione/rilascio `CLKCPU` durante i T-state di contesa)
  - `VBlank()` (notifica fine frame video)
- `ISpectrumMemory` / interfacce RAM e ROM (o riuso di interfacce minimali `Read(uint16) uint8` / `Write(uint16, uint8)`):
  - `IFerrantiULARom`: `Read(addr uint16) uint8` (`0x0000–0x3FFF`)
  - `IFerrantiULARam`: `Read(addr uint16) uint8`, `Write(addr uint16, data uint8)`, `Size() int` (`0x4000–0xFFFF` o 64 KB)
  - `IFerrantiULAExternalIO` *(opzionale, `nil`-safe)*: `IORead(port uint16) (uint8, bool)`, `IOWrite(port uint16, data uint8) bool` per periferiche esterne (Kempston `0x1F`, AY-3-8912, Interface 1, ecc.); se nessuna periferica reclama una porta dispari, `ULA.In(port)` restituisce `floatingBusByte`!
- `IFerrantiULA`:
  - Lifecycle: `Setup() error`, `Bind(...) error`, `Connect() error`, `Reset()`, `WarmReset()`, `Emulate()`
  - Bus Memoria (`IZ80Bus` compatibile): `Read(addr uint16) uint8`, `Write(addr uint16, data uint8)`, `ReadDirect(addr uint16) uint8`, `WriteDirect(addr uint16, data uint8)` (accesso ispettivo senza innescare contesa CPU!)
  - Bus I/O & Interrupt Ack: `In(port uint16) uint8`, `Out(port uint16, data uint8)`, `InterruptAcknowledge(addr uint16) uint8`
  - Segnali Hardware: `IsCPUClockStopped() bool`, `IsIRQActive() bool`, `SetROMCS(high bool)`, `SetKeyRow(row uint8, mask uint8)`, `SetKey(row uint8, col uint8, pressed bool)`, `SetTapeIn(level bool)`
  - Configurazione Varianti: `SetTimingProfile(early bool)`, `SetBoardIssue(issue int)`
  - Strumentazione: `SetWriteTrigger(addr uint16, fn func(uint16, uint8)) int`, `RemoveRamTrigger(addr uint16, id int)`
  - Helper Symphony: `IdIFerrantiULA(v IFerrantiULA, label string, instance int) string` e `ComponentToIFerrantiULA(component IComponent) (IFerrantiULA, error)`.

### 7.2 Modifica Minimale e Documentata a `src/hardware/z80/bus.go`

In conformità a `src/hardware/z80/DESIGN.md` (*"Do NOT add methods to the IZ80Bus interface; the concrete `*Bus` implements extra optional interfaces via interface assertion inside the CPU package"*):

1. `src/references/iz80.go` **non viene modificato**.
2. In `src/hardware/z80/bus.go` definiamo un'interfaccia locale opzionale:
   ```go
   type z80IOBus interface {
       In(port uint16) uint8
       Out(port uint16, value uint8)
   }
   type z80IntAckBus interface {
       InterruptAcknowledge(addr uint16) uint8
   }
   ```
3. In `Bus.Bind(bus references.IZ80Bus)`:
   - Se `bus` implementa `z80IOBus` (come farà `ULA`), `b.In = ioBus.In` e `b.Out = ioBus.Out`; altrimenti mantiene il fallback esistente su `bus.Read`/`bus.Write` (preservando al 100% la compatibilità con `sst_test.go` e ogni test esistente!).
   - Se `bus` implementa `z80IntAckBus`, `b.InterruptAcknowledge = ackBus.InterruptAcknowledge`.
4. Verrà aggiunto un test unitario dedicato in `src/hardware/z80/` che verifica il routing separato `MREQ` (`Read`/`Write`) vs `IORQ` (`In`/`Out`) e `InterruptAcknowledge` tramite `Bus.Bind`.

---

## 8. Reflection, Generator e Proprietà/Comandi Esposti

Tutti i file `reflect_*.go` del package `` saranno generati **esclusivamente** eseguendo il generator ufficiale del repository:

```bash
go run . -g src/hardware/ula_ferranti_rev1
```

Nessun file `reflect_*.go` verrà editato manualmente. Per sfruttare correttamente `src/kernel/component/exporter.go`:
- Ogni componente (`ULA`, `TimingUnit`, `ContentionUnit`, `VideoUnit`, `RasterBeam`, `IOAudioUnit`) embedderà `*component.BaseComponent` e importerà `github.com/markel1974/symphony/src/references`.
- I campi di stato significativi di tipo primitivo o slice consentito (`hcT`, `vc`, `fc`, `frameCount`, `intActive`, `cpuStallRemaining`, `totalStallCycles`, `earlyTiming`, `boardIssue`, `romcs`, `borderColor`, `portFELatch`, `bitmapLatch`, `attrLatch`, `shiftReg`, `outputAttr`, `floatingBusByte`, `tapeIn`) saranno annotati con commenti descrittivi (usando `readonly` per i registri/contatori derivati o di sola ispezione, e definendo metodi `Set...` dove la modifica da shell richiede il ricalcolo delle LUT NZB, es. `SetEarlyTiming`, `SetBoardIssue`, `SetROMCS`, `SetBorderColor`).

---

## 9. Piano di Verifica, Test e Benchmark

### 9.1 Struttura dei File del Package

```text
src/references/
  iferranti_ula.go
src/hardware/factory.go                 # + blank import ula_ferranti_rev1
src/hardware/z80/bus.go                 # + optional interface assertion z80IOBus / z80IntAckBus
src/hardware/z80/bus_io_test.go         # + test dedicato separazione MREQ / IORQ in Z80 Bus
src/hardware/ula_ferranti_rev1/
  design.md                             # Il presente documento di specifica e design
  skill_ferranti_ula_from_c64_pla.md    # Specifica di riferimento fornita
  factory.go                            # Factory Symphony ("ula_ferranti")
  ula.go                                # Coordinatore ULA, lifecycle, Emulate()=1 T, routing NZB
  timing_unit.go                        # Contatori hcT/vc/fc, profili Early/Late, impulso /INT (32 T)
  contention_unit.go                    # Tabelle contesa memoria e 4 modi I/O, gestione stallo CLKCPU
  video_unit.go                         # Pipeline fetch 8-T, ShiftRegister, FloatingBus, LUT VRAM e RGBA
  raster_beam.go                        # Scanline RGBA 352x288 e Commit su IDisplayBuffer
  io_audio_unit.go                      # Porta 0xFE, LUT tastiera 8x5, Issue 2/3, audio 44.1kHz -> IAudioRender
  write_trigger.go                      # WriteTriggers opzionali a costo zero quando inattivi
  reflect_ula.go                        # Generato da exporter.go
  reflect_timingunit.go                 # Generato da exporter.go
  reflect_contentionunit.go             # Generato da exporter.go
  reflect_videounit.go                  # Generato da exporter.go
  reflect_rasterbeam.go                 # Generato da exporter.go
  reflect_ioaudiounit.go                # Generato da exporter.go
  ula_lifecycle_test.go                 # Test factory, albero, Setup/Bind/Connect/Reset/WarmReset, reflection
  ula_functional_test.go                # Test routing 4x16KB, ROM sink, ROMCS, tastiera AND, Issue 2/3, VRAM/FLASH/BRIGHT, audio
  ula_timing_test.go                    # Invariante Emulate()=1 T, 69888 T, /INT=32 T, contesa 65432100 Early/Late, I/O contention, Floating Bus
  ula_integration_test.go               # Integrazione ciclo-per-ciclo Z80 + ULA + RAM + ROM (IM1 @ 0x0038, HALT2INT, contesa reale, floating bus via IN Z80)
  ula_bench_test.go                     # Benchmark percorso caldo Emulate(), Read/Write, In/Out (0 allocs/op)
  README.md                             # Documentazione tecnica finale (14 punti Sezione 10 della skill)
```

### 9.2 Matrice di Copertura dei Test

1. **Test Lifecycle & Reflection (`ula_lifecycle_test.go`):**
   - Creazione tramite `hardware.NewFactory(...)` con identificatore `"ula_ferranti"`.
   - Verifica gerarchia figli interni (`Internal() == true` sulle unità interne, `false` su `ULA`).
   - Dump/Restore snapshot Symphony (`DumpAll` / `RestoreAll`), `PropertyGet`/`PropertySet` e `CommandExec` generati dal reflector.
   - Differenza osservabile tra `Reset()` (riallinea `vc, hcT, fc` all'origine) e `WarmReset()` (mantiene `vc, hcT, fc` invariati ma azzera `cpuStallRemaining`).
2. **Test Funzionali (`ula_functional_test.go`):**
   - Scritture su `0x0000–0x3FFF` ignorate; letture servite dalla ROM; attivazione `SetROMCS(true)` disabilita la ROM interna.
   - Letture/scritture su `0x4000–0x7FFF` e `0x8000–0xFFFF` + verifica attivazione/rimozione dinamica `WriteTriggers`.
   - Decodifica parziale `A0=0` su porte pari (`0xFE`, `0x00`, `0x7FFE`, ecc.); scansione singola riga e AND multi-riga (`IN` con `0x00FE` rileva tasti su qualunque riga).
   - Verifica tabellare completa `Issue 2` vs `Issue 3` sul bit 6 per tutte le combinazioni `(EAR, MIC, TAPE_IN)` e bit 5,7 sempre a `1`.
   - Indirizzamento non lineare dei 3 terzi dello schermo (`y = 0, 1, 8, 64, 128, 191`), palette 16 colori (`Bright 0/1`, `Black` invariante) e inversione `FLASH` esattamente al 16° frame (`16 * 69888` T-state).
   - Generazione chunk audio `float32` (`882` campioni/frame) su onda quadra beeper `OUT (0xFE)`.
3. **Test Temporali (`ula_timing_test.go`):**
   - **Invariante 1:** 1 chiamata `Emulate()` = `+1` T-state esatto; `Read`, `Write`, `In`, `Out` non alterano mai `hcT`, `vc`, `fc`.
   - Durata impulso `/INT`: attivo esattamente per 32 chiamate `Emulate()` (`tFrame = 0..31`), disattivo a `tFrame = 32..69887`, riattivo esattamente a `tFrame = 69888`.
   - Verifica esaustiva del pattern di contesa `6, 5, 4, 3, 2, 1, 0, 0` a partire da `T = 14336` (*Late*) e `T = 14335` (*Early*) su tutte le 192 linee × 128 T-state, e `0` nei restanti 96 T-state della linea e sulle 120 linee non-paper.
   - Verifica dei 4 pattern di contesa I/O (`N:4`, `N:1 C:3`, `C:1 C:1 C:1 C:1`, `C:1 C:3`).
   - Verifica ciclo-per-ciclo del `FloatingBus` (`0xFF, 0xFF, 0xFF, Bitmap0, Attr0, Bitmap1, Attr1, 0xFF`) con valori distinti in VRAM.
4. **Test di Integrazione Headless Z80 + ULA (`ula_integration_test.go`):**
   - Loop sincrono a singolo T-state (`ula.Emulate()`; se `!ula.IsCPUClockStopped()` allora `cpu.Emulate()`).
   - Esecuzione codice macchina Z80 reale in ROM/RAM: `EI; HALT` risvegliato dall'impulso `/INT` della ULA in `IM 1` con salto a `0x0038`; perdita dell'interrupt se la CPU resta in `DI` oltre i 32 T-state; allungamento misurato in T-state di codice eseguito in RAM contesa `0x4000` rispetto a RAM non contesa `0x8000`; lettura di attributi VRAM tramite `IN A,(0xFF)` sul floating bus.
5. **Benchmark NZB (`ula_bench_test.go`):**
   - Misura `ns/op` e `0 B/op, 0 allocs/op` per singolo ciclo `Emulate()`, per frame intero (`69.888` cicli), e per accessi `Read`, `Write`, `In`, `Out`.
