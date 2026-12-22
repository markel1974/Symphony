# C1541 — Piano d'azione per la fedeltà hardware

Audit di `mechanic/` e `disk/gcr/` rispetto al comportamento del 1541 reale.
Ogni azione che modifica timing/emulazione va confermata prima di essere applicata.

Stato: `[ ]` da fare · `[x]` fatto · `[?]` da decidere

---

## Da fare (riepilogo)

Solo ciò che resta aperto, in ordine di priorità. Il dettaglio è nelle sezioni delle singole azioni.

### Verifiche in sospeso
- [ ] **Build con UD2 (Azione 0.4) e `OscillatorTick` per evento**: `LOAD"$",8`, Performance Test, cartuccia di
      allineamento; via SSH controllare PB7 (nessun SYNC a motore spento) e UE3/UD2 durante la lettura.

### Catena di lettura/scrittura in chip (scheda lunga 1540001)
- [ ] **UD3** — 74LS165, shift register di scrittura (oggi `Head.ud3`): `ud3_socket.go`.
- [ ] **UC3** — 74LS245, buffer UD2 → VIA2 Port A, disabilitato in scrittura (oggi `VIA2Socket.paLatch`/`writing`).
- [ ] **UE4A/B, UF6** — 74LS74: estensione a 10 bit di UD2 (oggi nel socket di UD2) e flip-flop di scrittura
      (un 1 = inversione di flusso).
- [ ] **UC2** — 74LS133, rilevatore di SYNC (oggi nel socket di UD2).
- [ ] **UD4** — 9602, monostabile di sincronismo dei bit: azzera UF4 (MR) e ricarica UE7 a ogni flusso letto.
- [ ] **Porte** UE5 (74LS02), UF3 (74LS10), UC1 (74LS14), UF5 (74LS00): decidere se componenti o righe documentate
      nei socket (oggi: UF3A/B/C, UC1E, UC5B in `ue3_socket.go`, UE5c/d in `ue7_socket.go`).
- [ ] **BYTE READY → VIA2 CA1 come segnale vero** (flag IFR bit 1): oggi il latch di Port A è aggiornato
      direttamente da `Board.SetByteSync`, `VIA2Socket.ReadCA1` restituisce sempre false.
- [ ] **UC6** — 74LS197, quarzo 16 MHz ÷16 → clock CPU (per ultimo: è il passo base dell'emulazione).

### Azione 0 — Disco a bit (strutturale)
- [ ] Posizione angolare unica in tick a 16 MHz; traccia a bit; `IDisk` a bit (`ReadBit`/`WriteBit`).
- [ ] Linea dati dal separatore vero: flussi → UD4 → UF4 MR / UE7, UE5A (sostituisce `Head.DataBit`).
- [ ] Densità della ROM diversa da quella della traccia: bit duplicati/persi invece di velocità apparente diversa.
- [ ] Traccia vergine con bit deboli; mezze tracce a bit (lettura combinata, scrittura che influenza N±½).
- [ ] Indagare il gap da 11 isolato sulla traccia 25 nella formattazione della ROM.
- [ ] Rimuovere la meccanica `Sync` (non usata dalla board; senza BYTE READY la ROM resterebbe su `BVC *`).
- [ ] Quando ci saranno domini di clock a frequenze diverse: tornare al fronte singolo in `UE7Socket.OscillatorTick`.

### Altre differenze dall'hardware
- [ ] **`WriteProtectionState`** (`mechanic/async.go`, `sync.go`): logica invertita dopo la prima lettura ("BUG?");
      spostare l'inversione nel cablaggio (socket di VIA2, PB4) e far riportare alla meccanica lo stato fisico.
- [ ] **Motore**: spin-up a gradino (accettabile).

### Manutenzione
- [ ] `mos6510_rev1/cpu_test.go` non compila (riferimenti obsoleti: `IMos6510PicSocket`, `cpu.banks`, `cpu.stop`…).
- [ ] Generatore delle reflection (`symphony-generator`) nel repository: oggi le reflection dei chip TTL sono scritte a mano.
- [ ] `board/README.md` come indice della scheda (sigla → chip → funzione → file → stato) e intestazione uguale
      per ogni socket.
- [ ] Rimuovere il dump sempre attivo della testina (`dumpWrite`/`closeDump` in `mechanic/head.go`): crea
      `track*.gcr` anche durante i test.
- [ ] Commit di tutto il lavoro verificato (esclusi `src/.DS_Store`, `src/hardware/__MACOSX/`).

---

## Azione 0 — Modello del disco a BIT (priorità massima, strutturale)

**Perché.** Oggi la traccia è un array di byte GCR e la testina avanza di un byte per tempo-byte.
Sul 1541 reale il disco è un flusso di celle di bit; i byte esistono solo nello shift register
della testina, con un contatore di bit che si azzera durante il SYNC. Il modello a byte costringe
ad approssimazioni (SYNC contato a multipli di 8, densità ignorata, tempi per byte troncati,
mezze tracce indipendenti) che un modello a bit elimina per costruzione.

**Hardware di riferimento.**
- Cella di bit = `(16 - d) / 4` µs, con `d` = densità da VIA2 PB5–6 (scelta dalla ROM, non dalla traccia):
  d=3 → 3.25 µs (tracce 1–17), d=2 → 3.50, d=1 → 3.75, d=0 → 4.00 µs (tracce 31–35).
  In tick a 16 MHz: `4 × (16 - d)` = 52/56/60/64.
- Rotazione 300 RPM = 200 000 µs = 3 200 000 tick a 16 MHz per giro.
- Bit per traccia alla densità nominale: 61 538 / 57 142 / 53 333 / 50 000.
- SYNC = 10 bit consecutivi a 1 nello shift register (solo in lettura); durante il SYNC il contatore
  di bit resta azzerato, al primo 0 riparte e il byte si allinea da lì.
- BYTE READY dopo 8 bit (lettura: byte nel latch; scrittura: ricarica di PRA nello shift register).

**Progetto.**
- [ ] **Posizione angolare unica** per tutto il disco, in tick a 16 MHz modulo 3 200 000:
      il disco ruota per tempo, non per byte. La continuità di fase tra tracce e zone è automatica
      (sparisce `Track.Enter`).
- [ ] **Traccia a bit** (`disk/gcr/track.go`): bit impacchettati + lunghezza in bit alla densità
      nominale della traccia. Bit sotto la testina = `angolo × lunghezzaBit / 3 200 000`.
      `Load` da d64 = l'attuale codifica GCR convertita in bit (stesso contenuto, nessuna regressione).
- [ ] **Testina a celle** (`mechanic/head.go`): accumulatore in tick a 16 MHz (+16 per ciclo CPU);
      a ogni cella di `4 × (16 - d)` tick legge/scrive un bit. Shift register a 10 bit per il SYNC,
      contatore di bit 0–7, latch di lettura, ricarica di PRA in scrittura, impulso BYTE READY
      (interfaccia verso la board invariata: `ConsumeByteReady`, `ReadByte`, `WriteByte`).
- [x] **Densità dalla ROM** (fatto con l'Azione 0.1, 74LS193 UE7): `VIA2Socket.SignalPRB` passa PB5–6 alla meccanica (`SetDensity`).
      Leggere a densità diversa da quella di scrittura duplica/salta bit come sull'hardware.
- [ ] **Interfaccia `IDisk`** a bit: `ReadBit(angle)`, `WriteBit(angle, bit)` (o equivalente);
      rimossi `Rotate`/`Next`/`MicroSecPerByte`. Il motore fornisce solo l'avanzamento dell'angolo.
- [ ] **Traccia vergine**: zone senza flusso. Fase 1: bit a 0. Fase 2 (opzionale): dopo più di
      ~3 zeri consecutivi il circuito reale genera 1 casuali (bit deboli).
- [ ] **Mezze tracce a bit** (fase 2; la versione a byte è fatta, vedi Azione 4): la lettura su N+½ come combinazione delle tracce adiacenti; la
      scrittura su N influenza N±½.
- [ ] **Dump di debug** adattato (ricostruzione dei byte dallo shift register, o bit grezzi).
- [ ] **Test**: lunghezze in bit per zona, 300 RPM esatti per ogni densità, SYNC a 10 bit anche su
      byte che finiscono con 1, riallineamento dopo SYNC, BYTE READY ogni 8 celle, scrittura e
      rilettura bit-esatta, continuità angolare al cambio di traccia.
- [ ] **Rimozione meccanica `Sync`** (senza timing, non usata dalla board) per semplificare `IMechanic`.

**Effetti sulle altre azioni.** Riassorbe le voci "Densità", "SYNC a livello di byte", "Layout
tracce" (posizioni angolari corrette per tempo) e "Mezze tracce" dell'Azione 4. Le Azioni 1–3
restano valide come semantica (scrittura continua, BYTE READY a impulso, latch non distruttivo)
e vanno verificate prima, per avere una base funzionante da cui misurare il passaggio a bit.

---

## Azione 0.1 — Divisore di clock programmabile 74LS193 (primo componente della logica di collegamento)

- [x] **Nuovo chip generico `74ls193`** (`src/hardware/ttl74ls193_rev1`, interfaccia `references.I74LS193`):
      contatore sincrono a 4 bit avanti/indietro, caricamento asincrono P̅L̅ (attivo basso), reset MR
      (attivo alto), uscite Q0–Q3, T̅C̅U = NOT(Q=15 · CPU basso), T̅C̅D = NOT(Q=0 · CPD basso).
      Il chip conosce solo i propri pin; reflection scritta a mano secondo le convenzioni di symphony-generator.
- [x] **Socket `UE7Socket`** (`board/ue7_socket.go`) = cablaggio di UE7
      (scheda lunga 1540001) / UE6 (scheda corta 1540049):
      CPU ← quarzo 16 MHz (16 periodi per ciclo CPU emulato); CPD ← alto; D0–D1 ← VIA2 PB5–PB6; D2–D3 ← massa;
      T̅C̅U → UE5c/UE5d (74LS02) → P̅L̅; carry invertito → clock dell'encoder/decoder.
- [x] **Ritardo di propagazione modellato nel socket**: a 16 MHz il mezzo periodo (31 ns) è paragonabile
      al ritardo T̅C̅U + 2 NOR, quindi l'impulso di ricarica copre il fronte di salita successivo, che viene
      perso → divisione per **16−d** = 13/14/15/16 (tabella del service manual). Collegato senza ritardo,
      il chip da datasheet dividerebbe per 15−d (verificato nei test del chip).
- [x] **`OscillatorTick` per evento, non per fronte** (22/12): i 16 fronti del quarzo in un ciclo CPU sono
      serializzati (nient'altro gira tra l'uno e l'altro), quindi i valori intermedi del contatore non sono
      osservabili. Nuovo `I74LS193.ClockCPU(n)`: applica n impulsi in un colpo e si ferma subito dopo un cambio di
      T̅C̅U/T̅C̅D; il socket applica esplicitamente solo la ricarica ritardata (≤ 2 carry per µs). Uscite identiche
      (test di equivalenza nel chip, divisori 13/14/15/16 nel socket); catena UE7→UF4→UE3→UD2 da 146 a 49 ns per µs.
      **Provvisorio**: vale finché tutto avanza al passo del ciclo CPU. Quando ci saranno domini di clock a
      frequenze diverse (multiple tra loro) e il quarzo a 16 MHz sarà un clock vero, si torna al fronte singolo
      (`SetCPU` per ogni fronte, ancora presente nel chip) pilotato da quel dominio.
- [x] **VIA2 PB5–PB6 → D0–D1** (`VIA2Socket.SignalPRB`, `IDensityInput`): la densità ora è quella scelta
      dalla ROM, non dedotta dal numero di traccia.
- [x] **Meccanica**: il tempo-byte arriva dal clock dell'encoder/decoder (`IMechanic.ClockPulse`,
      32 impulsi = 4 per cella di bit (UF4) × 8 bit (UE3) → 26/28/30/32 µs). Rimossi `Motor.TryRotate`,
      `Motor.Rotate`, `rotationCycles`; `Async.Emulate` gestisce solo spin-up, seek e vibrazione.
- [x] Test: chip (`ttl74ls193_test.go`), socket e cablaggio VIA2 (`ue7_socket_test.go`:
      divisori 13/14/15/16, tempo-byte, cambio di densità), meccanica (`rotation_test.go`: 300 RPM per zona,
      nessun movimento a motore spento o in spin-up).
- [x] Verifica utente: Performance Test PASSED!; via SSH `74ls193.d` segue VIA2 PB6–PB5 in tutte le zone (1, 0, 2, 3) e il PCR alterna `$EE`/`$EC` = SOE (CA2) attivo/disattivo, sempre in lettura (CB2 alto); nota corretta il 22/12: inizialmente interpretato per errore come lettura/scrittura.
- Gap scritti dalla ROM in formattazione (misurati dal dump): 7 / 17 / 11–12 / 8 contro 8 / 17 / 12 / 9 del caricatore d64
  (formula ROM sulle capacità nominali): differenza ≤ 1 byte, dovuta all'incertezza della misura della traccia
  della ROM (metà giro × 2, bilanciamento entro 4 tick da 100 µs), in linea con i drive reali.
  Da indagare con il modello a bit: un gap da 11 isolato sulla traccia 25.

**Approssimazione residua (modello a byte).** La velocità dei byte segue la densità della ROM, ma la
lunghezza della traccia in byte è fissata dalla zona: con densità corretta il disco gira a 300 RPM esatti;
con densità sbagliata cambia la velocità apparente invece della densità dei bit letti. Si risolve con
l'Azione 0 (disco a bit con posizione angolare).

**Prossimi componenti della stessa catena** (Azione 0): UF4 (secondo 74LS193, contatore di celle di bit,
azzerato dal flusso in lettura: separatore dei dati), UE3 (74LS191, contatore di bit → BYTE READY),
UD2/UD3 (74LS164/165, shift register di lettura/scrittura), UC2 (rilevatore di SYNC), 9602 (sincronismo
di bit, azzera anche UE7 tramite UE5c/UE5d).

---

## Azione 0.2 — UF4: contatore delle celle di bit (seconda istanza del 74LS193)

- [x] **Nessun codice di chip nuovo**: seconda istanza `{"74ls193", 1}` in `_c1541hardware`; compare
      nell'albero SSH come `74ls193.1`.
- [x] **Socket `UF4Socket`** (`board/uf4_socket.go`) = cablaggio di UF4
      (scheda lunga 1540001): CPU ← carry invertito di UE7 (clock dell'encoder/decoder); CPD, P̅L̅ ← alto;
      MR ← impulso di lettura del 9602 (separatore dei dati: per ora basso, nessun impulso di flusso nel
      modello a byte; in scrittura il 9602 è comunque disabilitato); QB → clock delle celle di bit
      (UE3, UD2, UD3); QC/QD → UE5a (bit letto, per il modello a bit).
- [x] **UE7 → UF4 a livello di pin**: `UE7Socket` pilota il pin CPU di UF4 con il carry
      invertito (`IEncoderClockInput.SetEncoderClock`), non con un evento astratto.
- [x] **Chip**: il socket riceve anche i cambi delle uscite Q0–Q3 (`I74LS193Socket.SignalQ`), così UF4
      segue QB senza interrogare il chip; CPU/CPD ignorano le scritture allo stesso livello.
- [x] **Meccanica**: riceve il clock delle celle di bit (`IMechanic.BitCellClock`, fronte di salita di QB)
      e conta 8 celle per byte (lavoro di UE3, prossimo chip). Rimossi `ClockPulse`/`clockPulsesPerByte`.
- [x] Test: `uf4_socket_test.go` (QB ogni 4 impulsi; catena UE7 → UF4: cella di
      3.25/3.50/3.75/4.00 µs, byte di 26/28/30/32 µs), `TestSignalQOnEveryOutputChange` nel chip.
- [x] Verifica utente: coperta dalle verifiche dell'Azione 0.3 (allineamento 100%/0, Performance Test PASSED!).

---

## Azione 0.3 — UE3: contatore di bit 74LS191 (BYTE READY e aggancio dei byte)

- [x] **Nuovo chip generico `74ls191`** (`src/hardware/ttl74ls191_rev1`, interfaccia `references.I74LS191`):
      contatore sincrono a 4 bit avanti/indietro con clock unico CP, C̅E̅ (attivo basso), D/U̅ (basso = avanti),
      caricamento asincrono P̅L̅, uscite Q0–Q3, TC, R̅C̅; il chip notifica i cambi delle uscite al socket.
- [x] **Socket `UE3Socket`** (`board/ue3_socket.go`) = cablaggio di UE3 (scheda lunga 1540001, commenti di Pi1541):
      CP ← UF4 QB; C̅E̅, D/U̅, D0–D2 ← massa; P̅L̅ ← !BLOCK SYNC (UC2, solo in lettura): durante il SYNC il
      contatore resta a 0 e riparte dal primo bit a 0 (aggancio dei byte); Q0–Q2 → UF3A + UC1E = "byte completo".
- [x] **Porte nel socket** (combinatorie, da estrarre come chip in seguito):
      UF3B = NAND(byte completo, UF4 QA, UF4 QB) → LOAD di UD3 (carica PRA nello shift register di scrittura);
      UF3C = NAND(byte completo, NOT QB (UC5B), SOE) → !BYTE SYNC → SO del 6502 e CA1 di VIA2.
- [x] **Board**: `SetByteSync` (fronte di discesa di !BYTE SYNC) = SO del 6502 + aggancio di UD2 nel latch di
      Port A (CA1, latch abilitato dalla ROM con ACR = $41). Rimosso `Board.byteReady`; il gating SOE è in UF3C.
- [x] **Meccanica**: la testina non genera più BYTE READY né decide l'aggancio del byte. Fa scorrere un byte
      di traccia ogni 8 celle (UD2 `incoming`, UD3 `ud3`), rileva il SYNC e lo notifica (`SetSyncOutput` →
      UE3 P̅L̅). Nuovi `LatchByte` (UD2 → latch su BYTE SYNC, non in scrittura: UC3 disabilitato) e
      `LoadWriteRegister` (PRA → UD3 su UF3B). In scrittura viene scritto UD3, non PRA: il primo BYTE READY
      dopo una store significa "caricato in UD3", il secondo "scritto", come sull'hardware.
      Rimossi `ConsumeByteReady`, `byteReady`.
- [x] Test: chip (`ttl74ls191_test.go`), catena reale UE7 → UF4 → UE3 (`ue3_socket_test.go`: un BYTE SYNC e un
      caricamento di UD3 ogni 8 celle = 26/28/30/32 µs; SOE disabilitato blocca BYTE SYNC ma non il caricamento;
      SYNC blocca UE3 a 0 e il primo BYTE SYNC arriva dopo 8 bit di dati), testina (`TestHeadLatchByte`,
      `TestHeadReadWriteSync`, scrittura attraverso UD3).
- [x] Verifica utente (22/12/2026, build con UE7 → UF4 → UE3): cartuccia di allineamento **TRACK READ = TR,
      ON TRACK 100%, BETWEEN TRACK 0** su tutte le 35 tracce (drive perfettamente allineato). Via SSH a drive
      fermo: `74ls191` conta liberamente, P̅L̅ alto (nessun SYNC), VIA2 ACR = $41 (latch di Port A su CA1).
- [x] Performance Test **PASSED!** con questa build (scrittura attraverso UD3/UF3B verificata). Via SSH durante il
      test: PCR `$CE` (scrittura) / `$EE`-`$EC` (lettura, SOE on/off); UE3 P̅L̅ = 0 e `q` fermo a 0 durante i SYNC;
      `d` = 1 → 0 → 2 → 3 attraverso le zone.

**Nota.** La meccanica `Sync` (senza timing, non usata dalla board) non riceve più impulsi BYTE READY: con
quella meccanica la ROM resterebbe in attesa su `BVC *`. Conferma ulteriore che va rimossa (Azione 0).

---

## Azione 0.4 — UD2: shift register di lettura 74LS164, con UE4A/B e UC2 (SYNC a livello di bit)

- [x] **Nuovo chip generico `74ls164`** (`src/hardware/ttl74ls164_rev1`, `references.I74LS164`): ingressi seriali
      A·B, CP sul fronte di salita, M̅R̅ asincrono attivo basso, uscite Q0–Q7 notificate al socket.
- [x] **Socket `UD2Socket`** (`board/ud2_socket.go`): A ← VCC, B ← dati seriali (UE5A), CP ← UF4 QB, M̅R̅ ← VCC;
      Q0–Q7 → UC3 → VIA2 Port A e → UC2. Nel socket, fino all'estrazione come chip: UE4A/B (74LS74, estensione a
      10 bit) e UC2 (74LS133: 8 bit di UD2 + 2 di UE4 + R/W̅) → !BLOCK SYNC → UE3 P̅L̅ e VIA2 PB7.
- [x] **SYNC a livello di bit**: 10 bit a 1 consecutivi esatti (prima: multipli di 8 per byte `$FF`); rilasciato al
      primo 0; disabilitato in scrittura da R/W̅ (VIA2 CB2 → `UD2Socket.SetReadWrite`).
- [x] **Ordine di propagazione sul fronte di QB** (`UF4Socket.SignalQ`): UE3 conta con il SYNC precedente, UD2 fa
      entrare il bit della cella appena letta (UC2 può cambiare), poi la testina passa alla cella successiva.
- [x] **Latch di Port A in VIA2** (`VIA2Socket.LatchPortA` su !BYTE SYNC, invariato in scrittura: UC3 disabilitato);
      PB7 da UC2 invece che dalla meccanica.
- [x] **Meccanica**: la testina presenta solo la linea dati (`IMechanic.DataBit`: bit del byte sotto la testina,
      MSB per primo, uno per cella; 0 a motore fermo/in spin-up o in scrittura). Rimossi dalla meccanica
      rilevamento SYNC (`syncBits`, `HasSync`, `SyncFound`, `SetSyncOutput`), latch (`ReadByte`, `LatchByte`).
      `ReadWrite` → `ByteTime` (solo scrittura di UD3 e avanzamento).
- [x] Test: chip (`ttl74ls164_test.go`); `ud2_socket_test.go`: bit MSB per primo, SYNC esattamente al 10° bit a 1,
      rilascio al primo 0, niente SYNC in scrittura; **catena reale UE7 → UF4 → UE3/UD2** su un flusso con SYNC
      letto con 8 fasi di partenza diverse: dopo il SYNC i byte agganciati sono esattamente quelli che seguono.
- [ ] Verifica utente: `LOAD"$",8`, Performance Test, cartuccia di allineamento.

**Cambio di comportamento da verificare.** A motore spento la vecchia `Async.SyncFound` riportava SYNC attivo
(PB7 = 0); ora, come sull'hardware, a motore fermo non c'è flusso e quindi nessun SYNC (PB7 = 1).

---

## Azione 1 — Doppio avanzamento del cursore in scrittura (BUG, critico)

- [x] Rimuovere l'avanzamento del cursore da `Track.Write` (`disk/gcr/track.go`).
- [x] Aggiungere test che verifichino: `Write` non sposta il cursore; scrittura + `Rotate` = avanzamento di 1.
- [x] Verifica utente (22/12/2026): Performance Test della cartuccia **PASSED!** (formattazione, file sequenziale, U1/U2 su tracce 1 e 35); il dump contiene `track01.gcr` … `track35.gcr`.

**Problema.** In `Async.Emulate` ogni byte scritto faceva avanzare il cursore due volte:

```
head.ReadWrite → disk.Write  → Track.Write  → cursor++
motor.Rotate   → disk.Rotate → Track.Advance → cursor++
```

I byte finivano a posizioni alterne (byte nuovo / byte vecchio) → la verifica post-scrittura
della ROM fallisce, la formattazione si ferma dopo la traccia 1, ogni SAVE corrompe il disco.
Anche `Sync.WriteByte` (Write + Rotate) era affetto. Introdotto nel commit `92f7d076`.

**Fix.** La rotazione è responsabilità esclusiva del motore: `Track.Write` scrive solo
nella posizione corrente.

---

## Azione 2 — Scrittura continua dello shift register (impatto medio)

- [x] In modo scrittura, a ogni tempo-byte scrivere sul disco l'ultimo valore di PRA,
      anche se la CPU non ha caricato un nuovo byte.
- [x] `Head.pra` segue sempre il latch di Port A (anche in lettura); una store successiva
      sostituisce la precedente (prima veniva scartata se il buffer era "occupato").
- [x] Test: `TestHeadContinuousWrite`, `TestHeadWriteUsesLatchLoadedInReadMode`, `TestHeadWriteByte` aggiornato.
- [x] Verificata con il Performance Test (PASSED!).

**Effetto sul dump.** Ora il dump registra un byte per ogni tempo-byte in scrittura
(ciò che finisce realmente sul disco), quindi i file `track*.gcr` saranno più grandi.

**Nota.** BYTE READY in scrittura resta a livello (`dataWrite == notReady`): il passaggio
a impulso è l'Azione 3.

**Hardware.** Con la testina in scrittura, lo shift register ricarica PRA a ogni tempo-byte
e lo scrive comunque: se la CPU non aggiorna PRA, il byte precedente viene ripetuto.

**Emulazione attuale.** `Head.ReadWrite` scrive solo se `dataWrite != notReady`;
altrimenti il disco mantiene il contenuto vecchio.

**Ambito.** Solo `mechanic/head.go`.

---

## Azione 3 — BYTE READY / SO come impulso (impatto alto, tocca CPU e board)

- [x] CPU (`mos6510_rev1/cpu.go`): nuovo `SetOverflow()` = fronte sul pin SO → `V=1`
      (aggiunto a `references.IMos6510`).
- [x] Testina (`mechanic/head.go`): un impulso BYTE READY a ogni tempo-byte
      (`byteReady`, letto e azzerato da `ConsumeByteReady()`):
      in scrittura a ogni ricarica dello shift register, in lettura a ogni byte agganciato fuori da SYNC.
- [x] Board (`board/board.go` `byteReady()`): dopo `mec.Emulate`, se c'è un impulso e VIA2 abilita SOE
      (`pcr & 0x0E == 0x0E`, `VIA2Socket.SOEnabled`) → `cpu.SetOverflow()`. Un impulso con SOE disabilitato va perso.
- [x] Rimosso il campionamento a livello: la board non chiama più `SetOverflowBranch`
      (`CPUSocket` non ha più `ICPUSocketConnections`).
- [x] Latch di lettura non distruttivo: `ReadByte()` restituisce l'ultimo byte agganciato
      senza azzerarlo (Port A reale); rimossi `dataRead`/`dataWrite`/`notReady`.
- [x] SYNC solo in lettura (`HasSync` falso in scrittura) e rilevatore azzerato al cambio di modo
      (era una voce dell'Azione 4).
- [x] `Sync` (meccanica senza timing): `ConsumeByteReady()` sempre vero, la CPU non attende mai.
- [x] Test: `TestHeadByteReadyPulse`, `TestHeadReadWriteSync`, `TestHeadSetWritingModeResetsSync`,
      `TestAsyncConsumeByteReady`, `TestCPU_SetOverflow` (quest'ultimo non eseguibile: `cpu_test.go`
      non compila già prima della modifica, per riferimenti obsoleti).
- [x] Verificata con il Performance Test (PASSED!).

**Compatibilità.** Rimosso del tutto il vecchio campionamento a livello (22/12, dopo l'eliminazione di
`c1541_board_rev1_backup`): `SetOverflowBranch` (interfaccia `IMos6510`, campo e metodo della CPU), i controlli in
`BVC`/`BVS` e il relativo test. Il pin SO si pilota solo con `SetOverflow()` (fronte), come sull'hardware.

**Hardware.** BYTE READY è un impulso ogni 8 bit; il fronte su SO imposta il flag V;
la ROM attende con `BVC *` e azzera con `CLV`.

**Prima.** Livello letto solo dentro `BVC`/`BVS`: in lettura restava vero finché la CPU non
leggeva `$1C01` (i cicli `BVC; CLV; DEX; BNE` che saltano N byte senza leggere terminavano
subito); in scrittura era vero appena il byte veniva consumato.

**Non fatto (seguito possibile).** Sul 1541 BYTE READY arriva anche a CA1 di VIA2 (flag IFR bit 1);
`VIA2Socket.ReadCA1` restituisce sempre false. La ROM standard non lo usa.

---

## Azione 4 — Differenze minori

- [x] **Densità (PB5–6).** Fatto con l'Azione 0.1 (74LS193).
- [x] **SYNC in scrittura.** Fatto con l'Azione 3.
- [x] **SYNC a livello di byte.** Fatto con l'Azione 0.4 (UD2/UC2: SYNC esattamente al 10° bit a 1).
- [x] **Layout tracce in `Track.Load`.** Ora identico a quello prodotto dalla routine di
      formattazione della ROM (DOS 2.6, verificata sulla ROM integrata `c1541_roms_rev1/builtin.go`):
  - gap tra settori = `(capacità - n × $166) / n` (ROM `$FBE0`–`$FC24`, `$166` = 358):
    zona 3 = 8, zona 2 = 17, zona 1 = 12, zona 0 = 9 byte (valori reali osservati: 8–9 / 17–19 / 12–13 / 9–10);
  - coda prima del settore 0 = resto della traccia: 90 / 91 / 78 / 76 byte (prima: 90 / 262 / 150 / 93);
  - **settori in ordine fisico 0, 1, …, n-1**: prima venivano disposti con l'interleave
    (salto 10, salto 3 sulla traccia 18), ma l'interleave è una regola di allocazione del DOS,
    non la disposizione fisica (la ROM a `$FC3F` crea gli header con SECT = 0..n-1 e li scrive in sequenza);
  - gap dopo l'header 9 byte (`$FCD0 LDX #$09`, ROM 901229-03+), confermato.
  - `gcrSectorLen` ora è il settore senza gap (354 byte); rimossi `gapInterSectorLen`, `zoneNGap`,
    `getInterleaveTable`; nuova `interSectorGap`.
  - Test: `layout_test.go` (gap/coda per zona; su tutte le 35 tracce decodifica di header, ordine
    dei settori, gap, coda, inizio del blocco dati).
  - Il "dump traccia 1: 6 byte" era falsato dal bug dell'Azione 1 (misura della traccia della ROM sbagliata).
  - Nota: la ROM a `$FCB1` scrive il SYNC con un solo `STA $1C01` e poi conta 5 BYTE READY:
    conferma la necessità delle Azioni 2 e 3.
- [x] **Mezze tracce (lettura fra le tracce).** Nuovo `disk/gcr/track_between.go` (`betweenTrack`):
  - nessun buffer per le mezze tracce dispari: la lettura su N-½ combina in tempo reale le tracce
    N-1 e N alla stessa posizione angolare (riscalata tra zone diverse); bit uguali letti come sono,
    bit diversi casuali; traccia mancante/vergine = nessun flusso (bit 0);
  - le scritture su una traccia sono subito visibili dalle mezze tracce adiacenti;
  - scrittura con la testina fra le tracce → sulla traccia inferiore (approssimazione; modello
    completo con l'Azione 0);
  - **angolo di partenza per traccia** (`Track.skew`, deterministico con seed = numero traccia):
    la ROM formatta una traccia alla volta partendo da dove si trova il disco, quindi gli header
    di tracce adiacenti non sono allineati;
  - rimosso `ApplyNoise` (rumore con percentuali arbitrarie 3%/10%); `Disk` ora ha `tracks` (fisiche)
    e `halfTracks` (viste della testina).
  - Test (`track_between_test.go`): leggibilità fra le tracce 0.00% (0/5312 header in 4 giri × 34
    posizioni) contro 100% sulle tracce; bit concordi/discordi; scritture visibili; bordi
    (mezza traccia 1 e ultima); angolo di partenza deterministico e non allineato.
  - Atteso sulla cartuccia: BETWEEN TRACK vicino a 0 (verde), come un drive reale perfettamente
    allineato. Seguito possibile: un parametro di disallineamento della testina (segnale di una
    traccia prevalente) per riprodurre i valori fluttuanti dei drive reali.
- [ ] **Motore.** Spin-up a gradino (300 ms fermo, poi velocità piena). Accettabile.

---

## Verificato corretto

- Ordine header `$08, checksum, settore, traccia` — confermato decodificando il dump della ROM.
- Gap dopo header 9 byte `$55`; blocco dati inizia con `$07`.
- Capacità tracce 7692/7140/6666/6247 (reali ≈ 7692/7142/6666/6250).
- Tempo per byte 26/28/30/32 µs → 300 RPM.
- Tabella GCR, layout settore 362 byte, checksum, range mezze tracce.

---

## Pulizia finale

- [ ] Rimuovere il dump sempre attivo della testina (`dumpWrite`/`closeDump` in `mechanic/head.go`).
- [ ] Ripetere test cartuccia di allineamento e formattazione BASIC; se ok, commit.
