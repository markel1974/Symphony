# Skill: Ferranti ULA basata sul paradigma del C64 PLA

## Missione

Realizzare una Ferranti ULA come componente Symphony, usando il package
/hardware/c64_pla_rev1 fornito dall'utente come riferimento architetturale e
implementativo. Il PLA è il modello di come progettare, comporre,
collegare, configurare, ispezionare e integrare un componente hardware
nel framework. **Non è il modello funzionale della ULA**: la logica
interna della ULA deve essere ricostruita sulla base del chip Ferranti
effettivamente scelto e della relativa documentazione.

Il primo risultato richiesto è un'analisi progettuale verificabile. Non
iniziare scrivendo codice di emulazione.

------------------------------------------------------------------------

## 1. Prima attività: comprendere il PLA reale

Esaminare integralmente nel repository il package C64 PLA, non soltanto
`pla.go`. Individuare e leggere i corrispondenti file:

-   `pla.go`
-   `bank_switcher.go`
-   `ports.go`
-   `factory.go`
-   `reflect_pla.go`
-   `reflect_ports.go`
-   `reflect_bank_switcher.go`
-   `write_trigger.go`
-   `emulator_id.go`
-   `README.md`
-   eventuali file di mapping/configurazione e test.

Verificare il codice effettivo: il README orienta, ma non sostituisce la
lettura delle implementazioni.

Ricostruire almeno questi aspetti:

1.  Creazione e registrazione tramite factory.
2.  Lifecycle Symphony: `Setup()`, `Bind(...)`, `Connect()`, `Reset()`,
    `Emulate()`, `EmulationRequired()`, `Internal()`.
3.  Uso di `BaseComponent` e del sistema di registrazione.
4.  Composizione con componenti interni, ad esempio `Ports` e
    `BankSwitcher`.
5.  Dipendenze acquisite tramite interfacce/socket e trasformate, dove
    appropriato, in function values.
6.  Dispatch table nel percorso critico (`bankRead`, `bankWrite`,
    `u15Read`, `u15Write`).
7.  Separazione tra configurazione dichiarativa e configurazione
    operativa applicata.
8.  Evitare ricostruzioni non necessarie quando la configurazione non
    cambia.
9.  Reflection: proprietà, comandi, identificatori e componenti interni.
10. Meccanismi accessori come `WriteTriggers`.
11. Integrazione headless con il resto della macchina.

Produrre una breve mappa architetturale, citando file e metodi concreti.
Non dichiarare di aver compreso il paradigma basandosi soltanto sul
README.

------------------------------------------------------------------------

## 2. Paradigma software da preservare

### 2.1 Componente Symphony autonomo e headless

La ULA deve essere un normale componente Symphony:

-   creata e registrata tramite le factory previste;
-   integrata attraverso i contratti e le convenzioni già presenti;
-   indipendente da frontend, renderer o UI;
-   collegata agli altri componenti hardware tramite interfacce, socket
    e binding espliciti;
-   dotata di stato e responsabilità proprie.

Non introdurre un sistema parallelo di gestione dei componenti.

### 2.2 Lifecycle

Seguire le convenzioni effettive del repository per `Setup`, `Bind`,
`Connect`, `Reset`, `Emulate`, `EmulationRequired` e `Internal`.

Ogni metodo deve avere una responsabilità coerente con il framework. Non
spostare arbitrariamente inizializzazione, connessione o reset in metodi
estranei.

**Contratto temporale inderogabile: una chiamata a `Emulate()` equivale
esattamente a un singolo ciclo di clock.** Non rappresenta
un'istruzione, un frame, un intervallo arbitrario o più cicli aggregati.

`EmulationRequired()` può indicare che un componente non necessita di
essere invocato in un determinato contesto; non modifica in alcun modo
la semantica di `Emulate()`. Se `Emulate()` viene chiamato, quella
chiamata rappresenta sempre un solo ciclo. Nel PLA, il fatto che
`Emulate()` sia vuoto e `EmulationRequired()` restituisca `false`
significa soltanto che quel componente non ha aggiornamenti da eseguire
in quel ciclo: non definisce un contratto temporale diverso.

Per la ULA, ogni invocazione che ne avanza lo stato deve elaborare
esattamente un ciclo. Tutti gli eventi, i campionamenti, le transizioni
e gli aggiornamenti interni devono essere collocati correttamente
all'interno di quel ciclo. Non accorpare più cicli in una chiamata e non
introdurre avanzamenti temporali nascosti o aggiuntivi.

### 2.3 Componentizzazione interna

Il PLA è un componente coordinatore composto da unità interne con
responsabilità distinte. Applicare lo stesso principio alla ULA:

-   componente principale che coordina;
-   componenti interni per responsabilità hardware realmente distinte;
-   stato locale dove necessario;
-   connessioni esplicite;
-   registrazione e introspezione secondo le convenzioni Symphony.

Non creare componenti artificiali per aumentare il numero di file. La
scomposizione deve derivare dall'analisi del chip concreto.

### 2.4 Binding e dipendenze

Identificare ingressi, uscite e dipendenze della ULA prima di definire
le interfacce.

Verificare sempre le interfacce/socket esistenti nel repository. Non
inventare API, nomi o firme. Acquisire le dipendenze attraverso i
contratti Symphony e conservare function values quando appropriato, come
fa il PLA per le operazioni nel percorso caldo.

Evitare accessi globali, dipendenze nascoste e accoppiamento non
necessario con implementazioni concrete.

### 2.5 NZB --- Near Zero Branch

La ULA deve seguire il principio **NZB (Near Zero Branch)**, prendendo
il PLA C64 come pattern architetturale concreto. L'obiettivo è ridurre
al minimo le ramificazioni condizionali nel percorso critico di
esecuzione, evitando catene ripetute di `if`/`switch` durante il lavoro
che si svolge a ogni ciclo.

Applicare il principio con criterio:

-   preferire dispatch table, function values e tabelle precalcolate
    quando rappresentano in modo chiaro le alternative operative;
-   risolvere le scelte dipendenti dalla configurazione nella fase di
    setup, binding o riconfigurazione, quando possibile, anziché
    rivalutarle a ogni ciclo;
-   mantenere esplicita e tracciabile la relazione tra configurazione e
    percorso operativo selezionato;
-   evitare branch superflui nel percorso caldo e lavoro condizionale
    ripetuto che può essere preparato in anticipo;
-   usare branch quando sono necessari per la correttezza, la chiarezza
    o la gestione di eventi realmente variabili: NZB non significa
    eliminarli indiscriminatamente;
-   verificare con benchmark e profiling che una scelta riduca davvero
    il costo, senza compromettere fedeltà hardware, temporalità o
    manutenibilità.

Il PLA è il modello da cui derivare il paradigma software Symphony: non
copiare meccanicamente le sue tabelle, ma riconoscere dove la ULA può
beneficiare dello stesso approccio. La struttura delle tabelle e dei
dispatch deve derivare dalle funzioni reali del chip.

### 2.6 Dispatch e percorsi critici

Il PLA usa tabelle di function values per il dispatch di letture e
scritture, evitando condizioni ripetute nel percorso critico.
Riutilizzare questo principio solo dove è pertinente:

-   identificare i percorsi effettivamente caldi;
-   valutare tabelle di dispatch o function values se semplificano e
    accelerano il percorso;
-   preparare le strutture quando cambia la configurazione, non ad ogni
    accesso;
-   mantenere tracciabile il rapporto tra configurazione e comportamento
    attivo;
-   misurare prima di dichiarare un vantaggio prestazionale.

Non copiare meccanicamente `bankRead`, `bankWrite`, `u15Read` o
`u15Write`: appartengono alla logica del PLA C64. La ULA deve avere
strutture equivalenti soltanto se il suo funzionamento le giustifica.

### 2.7 Configurazione e stato

Nel PLA, dati di configurazione e dispatch attivo sono distinti; il
`BankSwitcher` rileva i cambiamenti e permette di evitare ricostruzioni
inutili.

Applicare questo principio quando serve: separare descrizione e
applicazione della configurazione, rilevare i cambiamenti effettivi,
evitare lavoro ridondante e rendere ispezionabile lo stato rilevante.
Non introdurre un configuratore se la ULA non ne ha bisogno.

### 2.8 Reflection e generator

Seguire il sistema di reflection di Symphony:

-   registrazione del componente e degli elementi interni;
-   identificatori coerenti;
-   proprietà significative;
-   comandi utili per controllo e diagnosi;
-   uso del generator previsto dal repository.

Non modificare manualmente codice generato se esiste un processo di
generazione. Individuare ed eseguire il processo corretto. Non esporre
indiscriminatamente ogni campo privato.

### 2.9 Reset

Definire il reset sulla base delle fonti hardware. Stabilire quali
registri, latch, contatori, stati e segnali vengono inizializzati e
quali componenti interni devono essere resettati. Non scegliere valori
di reset per comodità: devono essere documentati o esplicitamente
classificati come ipotesi.

------------------------------------------------------------------------

## 3. Distinzione inderogabile: paradigma software ≠ struttura fisica

La Ferranti ULA non è una PLA C64. Il riuso riguarda il paradigma di
progettazione software e l'integrazione Symphony, non la topologia o la
funzione del chip.

È vietato:

-   modellare la ULA come una PLA;
-   riutilizzare la mappa di memoria C64;
-   copiare il `BankSwitcher` senza una necessità dimostrata;
-   assumere ingressi, uscite o segnali identici al PLA;
-   ridurre tutto a una funzione monolitica
    `Evaluate(inputs) -> outputs`;
-   appiattire comportamenti temporali in un calcolo combinatorio se
    servono stati, latch, contatori, sincronismi o ritardi;
-   imporre alla ULA il modello `cpu.next` o il sequencer della CPU.

La CPU ha un proprio modello computazionale. La ULA deve avere il
proprio. Non generalizzare automaticamente alla ULA un paradigma
temporale progettato per una CPU.

La somiglianza con il PLA deve risiedere in componentizzazione,
lifecycle, binding, dispatch appropriato, configurazione, introspezione
e integrazione.

------------------------------------------------------------------------

## 4. Identificare esattamente il chip Ferranti

Non assumere che la dicitura "Ferranti ULA" identifichi automaticamente
una particolare revisione dello ZX Spectrum.

Prima di progettare, stabilire:

-   macchina di riferimento;
-   modello e revisione della macchina;
-   sigla/revisione del chip, se disponibile;
-   eventuali differenze tra varianti;
-   documentazione tecnica disponibile;
-   livello di fedeltà richiesto.

Se le informazioni non sono nel repository o nel contesto fornito
dall'utente, chiedere il chiarimento essenziale. Non nascondere
l'incertezza dietro un'ipotesi.

### Fonti

Preferire, nell'ordine:

1.  schemi elettrici e documentazione primaria della macchina;
2.  datasheet o documentazione del chip;
3.  studi hardware attendibili;
4.  emulatori esistenti, solo come confronto;
5.  test hardware o ROM di test.

Distinguere sempre tra fatto documentato, deduzione, ipotesi,
comportamento implementato e comportamento validato. Se le fonti sono
discordanti, documentare la discordanza. Non presentare una deduzione
come dato certo.

------------------------------------------------------------------------

## 5. Specifica hardware prima del codice

Dopo aver identificato il chip, scrivere una specifica del modello.

### Interfaccia esterna

Elencare soltanto i segnali realmente previsti dal chip e dalla
macchina:

-   ingressi;
-   uscite;
-   segnali bidirezionali;
-   collegamenti con CPU;
-   RAM e memoria video;
-   clock;
-   sottosistema video/output;
-   altri componenti interessati.

Per ogni segnale indicare direzione, significato, condizioni di validità
e relazione temporale, quando note.

### Stato interno

Individuare sulla base delle fonti gli eventuali registri, latch,
contatori, divisori, sincronizzatori, stati di scansione, stati di
accesso alla memoria e altri elementi sequenziali. Questa è una lista di
categorie da verificare, non una descrizione presunta del chip.

### Modello temporale

L'unità di avanzamento di `Emulate()` è fissata: **esattamente un ciclo
di clock per chiamata**. Non è una decisione progettuale da rimettere in
discussione né può essere sostituita da un passo temporale più
grossolano.

Definire:

-   relazione tra il singolo ciclo di `Emulate()` e il clock della
    macchina;
-   eventi che avvengono in quel singolo ciclo;
-   quando vengono campionati gli ingressi;
-   quando cambiano le uscite;
-   eventi combinatori e sequenziali;
-   fronti, ritardi e sincronismi;
-   ordine degli eventi e riproducibilità.

Derivare dalle fonti la collocazione degli eventi all'interno dei cicli,
non la granularità di `Emulate()`, che è già vincolata a un singolo
clock. Se nello stesso ciclo avvengono più eventi interni,
rappresentarli e ordinarli correttamente senza trasformare una chiamata
in più cicli. Preservare la possibilità di osservare gli eventi
significativi quando il livello di accuratezza lo richiede.

### Logica combinatoria e sequenziale

Separare queste responsabilità quando riflettono il comportamento
hardware:

-   combinatoria: calcolo a partire da ingressi e stato corrente;
-   sequenziale: aggiornamento dello stato agli eventi temporali
    previsti;
-   interfaccia: ricezione ed esposizione dei segnali;
-   coordinamento: orchestrazione dei componenti interni.

La separazione deve rappresentare la causalità reale, non diventare una
stratificazione astratta.

------------------------------------------------------------------------

## 6. Architettura del package

Definire i file in base alle responsabilità effettive. Valutare, senza
imporre una struttura rigida:

-   componente principale `ULA`;
-   componenti interni per funzioni hardware distinte;
-   segnali e contratti;
-   logica combinatoria;
-   logica sequenziale e stato;
-   gestione temporale;
-   binding e integrazione;
-   factory;
-   reflection;
-   test e documentazione.

Il componente principale deve coordinare, non assorbire tutta la logica.
I componenti interni devono essere testabili e avere responsabilità
circoscritte.

Non creare un framework generico per tutte le ULA o per tutti i chip
logici. Non introdurre astrazioni speculative.

------------------------------------------------------------------------

## 7. Piano di lavoro incrementale

### Fase 1 --- Ricognizione

Leggere il PLA completo e almeno un altro componente Symphony
rappresentativo. Verificare factory, socket, interfacce, lifecycle,
generator, segnali, clock e ordine di esecuzione.

Deliverable: mappa architetturale del paradigma PLA, con riferimenti a
file e metodi.

### Fase 2 --- Identificazione e ricerca hardware

Identificare chip, macchina e revisione. Raccogliere fonti, ingressi,
uscite, stato ed eventi temporali. Separare fatti, deduzioni e ipotesi.

Deliverable: specifica preliminare hardware e lista delle informazioni
mancanti.

### Fase 3 --- Design

Definire componente principale, componenti interni, responsabilità,
socket, dipendenze, lifecycle, modello temporale, stato, dispatch
eventuale, reflection e piano test.

Indicare esplicitamente quali scelte derivano dal paradigma PLA e quali
sono specifiche della ULA.

Deliverable: documento di design approvabile prima dell'implementazione.

### Fase 4 --- Scheletro Symphony

Implementare package, componente, factory, lifecycle, binding,
componenti interni iniziali e reflection secondo le convenzioni del
repository. Non simulare ancora comportamenti non compresi.

Deliverable: componente creato, registrato, collegato e resettato
correttamente.

### Fase 5 --- Modello funzionale

Implementare i sottosistemi progressivamente. Ogni sottosistema deve
avere responsabilità, stato, ingressi/uscite, comportamento documentato
e test.

### Fase 6 --- Modello temporale

Implementare il modello temporale rispettando rigorosamente il contratto
**una chiamata a `Emulate()` = un solo ciclo di clock**. Verificare che
ogni invocazione consumi esattamente quel ciclo, senza accorpare cicli e
senza produrre avanzamenti temporali aggiuntivi. Collocare e ordinare
correttamente nel ciclo gli eventi, il campionamento, gli aggiornamenti
di stato, i sincronismi, gli accessi memoria e le eventuali contese.

Non introdurre aggiornamenti temporali impliciti in metodi che
dovrebbero soltanto leggere o calcolare output.

### Fase 7 --- Integrazione e validazione

Collegare la ULA alla macchina, verificare ordine di esecuzione, reset,
riavvio e interazioni. Eseguire test unitari, temporali e di
integrazione. Confrontare con fonti e test di riferimento. Profilare
soltanto dopo aver stabilito la correttezza.

------------------------------------------------------------------------

## 8. Vincoli di qualità per l'agente

1.  **Non fare refactoring estraneo.** Modificare CPU, bus, memoria o
    altri componenti solo quando necessario; spiegare ogni modifica
    esterna e aggiungere test.
2.  **Non inventare API.** Verificare firme, interfacce e convenzioni
    nel repository.
3.  **Non appiattire il modello hardware.** Non confondere simulazione
    funzionale e temporale; preservare gli stati intermedi
    significativi.
4.  **Non sovra-astrarre.** Niente framework generici, interfacce vuote
    o livelli di indirezione senza una motivazione concreta.
5.  **Prestazioni misurabili.** Nessuna affermazione di performance
    senza benchmark; mai sacrificare la correttezza temporale per
    micro-ottimizzazioni.
6.  **NZB.** Ridurre i branch nel percorso critico, usando dispatch,
    function values e configurazioni precalcolate dove appropriato,
    secondo il pattern del PLA. Non eliminare branch necessari e non
    sacrificare correttezza o leggibilità per un'interpretazione
    letterale del principio.
7.  **Codice idiomatico.** Rispettare stile Go, convenzioni Symphony,
    gestione errori, dipendenze esplicite e assenza di stato globale
    mutabile non necessario.
8.  **Invarianti espliciti.** Rispettare sempre `Emulate() = 1 clock`.
    Nessuna micro-operazione o funzione interna deve consumare o
    produrre clock aggiuntivi, né una chiamata può avanzare più di un
    ciclo. Non aggirare silenziosamente gli invarianti.
9.  **Codice generato.** Usare il generator del progetto; non modificare
    a mano output generati.
10. **Test reali.** Non dichiarare test superati se non sono stati
    eseguiti. Ogni bug corretto deve diventare un test riproducibile.
11. **Incertezza visibile.** Non trasformare ipotesi in fatti. Fermarsi
    e chiedere chiarimenti quando manca un dato che cambia architettura
    o correttezza.

------------------------------------------------------------------------

## 9. Test richiesti

Il piano va adattato al chip, ma deve coprire quando applicabile:

### Lifecycle

-   factory e registrazione;
-   setup, binding e connect;
-   reset;
-   componenti interni;
-   reflection, proprietà e comandi.

### Funzionali

-   combinazioni di ingressi;
-   transizioni di stato;
-   registri e uscite;
-   casi limite documentati.

### Temporali

-   una invocazione di `Emulate()` corrisponde a esattamente un ciclo;
-   nessuna invocazione accorpa più cicli o genera clock aggiuntivi;
-   ordine degli eventi all'interno del ciclo;
-   avanzamento;
-   campionamento;
-   ritardi e sincronismi;
-   eventi nello stesso intervallo;
-   ripetibilità.

### Integrazione

-   CPU;
-   memoria;
-   sottosistema video;
-   clock;
-   reset macchina;
-   software e ROM di test.

### Regressione

Ogni correzione deve avere un test osservabile e riproducibile. I test
devono verificare il comportamento, non soltanto i dettagli interni
dell'implementazione.

------------------------------------------------------------------------

## 10. Documentazione finale

Documentare:

1.  chip e revisione;
2.  fonti tecniche;
3.  livello di accuratezza effettivamente raggiunto;
4.  ruolo del componente principale;
5.  responsabilità dei componenti interni;
6.  ingressi e uscite;
7.  modello temporale;
8.  stato interno;
9.  lifecycle Symphony;
10. binding e integrazione;
11. proprietà e comandi;
12. test eseguiti;
13. limitazioni;
14. ipotesi ancora non verificate.

Non dichiarare accuratezza cycle-level, gate-level o transistor-level se
il modello non la implementa e non la valida.

------------------------------------------------------------------------

## 11. Primo incarico all'avvio della skill

Eseguire esattamente questo ordine:

1.  individuare e leggere il package C64 PLA completo;
2.  ricostruire il paradigma Symphony dal codice;
3.  verificare le convenzioni correnti nel repository;
4.  identificare il chip Ferranti e la macchina di riferimento;
5.  raccogliere fonti tecniche primarie;
6.  redigere la specifica preliminare;
7.  proporre l'architettura del package secondo il paradigma PLA;
8.  elencare dubbi e decisioni che richiedono conferma.

**Il primo deliverable è l'analisi e il design, non il codice di
emulazione.**

------------------------------------------------------------------------

## Invarianti architetturali inderogabili

1.  **Clock:** `Emulate()` = esattamente un ciclo di clock. Una
    chiamata, un clock. Mai un'istruzione, un frame o più cicli
    aggregati. `EmulationRequired()` non cambia questo contratto.
2.  **NZB (Near Zero Branch):** minimizzare i branch nel percorso
    critico, usando il PLA C64 come pattern di riferimento per dispatch,
    function values e configurazioni precalcolate dove appropriato. Non
    eliminare branch necessari indiscriminatamente.

Entrambi gli invarianti devono essere verificati nel design, nel codice
e nei test.

## Principio conclusivo

La Ferranti ULA deve essere un componente Symphony realizzato con lo
stesso paradigma architetturale del C64 PLA, applicando il principio NZB
(Near Zero Branch) nel percorso critico e rispettando senza eccezioni il
contratto temporale **`Emulate()` = esattamente un ciclo di clock per
chiamata**. Deve però modellare la Ferranti ULA e non il PLA.

Riutilizzare il modo di progettare, comporre, collegare, configurare,
ispezionare e integrare i componenti, nonché l'approccio al dispatch e
alla riduzione dei branch superflui. Ricostruire invece, sulla base
delle fonti hardware, la logica e il comportamento specifici del chip.
