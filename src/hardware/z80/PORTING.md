# Porting to real chains

## Principio (regola d'oro)

**Tutte le OP che usano le catene fake (`T<N>Chain0`, `nopMicro`, padding
generico) devono migrare a catene reali, con step reali e azioni reali,
come da silicio.** Non ci sono scorciatoie: ogni T-state deve fare
l'azione che fa il vero Z80 in quel T-state (fetch bus, refresh, lavoro
interno, close del ciclo). Niente catene che "saltano" T-state o che
contano i cicli senza fare nulla.

## Come si migra un'istruzione (procedura)

1. Identify the opcode and its real silicon T-state budget (from SST /
   hardware docs). Example: `LD A,n` = 7T total.
2. Replace every `GetT<N>Chain0()` / `nopMicro` padding call in the handler
   with a real per-instruction chain, e.g. `er.GetM2Chain0()`.
3. Each micro-op in the chain must perform the real action of its T-state:
   - M1 T1: opcode fetch (`bus.Read(pc)`, `pc++`, R++ low 7 bits)
   - MR/MW: address phase, then MREQ+RD/WR, then close
   - IOR/IOW: port phase, wait, IORQ+RD/WR, close
   - work T-states: the actual register/flag computation
4. The accessor for the new chain must be a direct struct field on
   `ControlUnit`, built in `NewControlUnit`. No maps, no nil-checks, no
   global caches.
5. The chain ends with `ReturnToDispatcher` (computes Q, sets
   `atInstructionBoundary`).
6. Never invent generic padding helpers (`PadTo` was rejected).

## M1 fetch: 4T

Real silicon M1 = 4 T-states:

| T | Action |
|---|--------|
| T0 | Interrupt sample (`cpu.compute()`), halt check, index prefix reset, `prevF` snapshot |
| T1 | Opcode fetch: `bus.Read(cpu.pc)`, `pc++`, R++ (low 7 bits, bit 7 preserved) |
| T2 | Refresh (no bus access) |
| T3 | Dispatch via `er.modeTable[cpu.opReg]` |

`InstOpINI` is the M1 entry point. It must be split so that the fetch is a
separate micro-op of the M1 chain, not done inline in the dispatcher. ED /
DD / FD prefixes keep their current handling until group 7.

## Instruction example (LD A,n = 7T)

- T0–T3: M1 chain (fetch opcode 0x3E)
- T4: MR — fetch immediate byte n (`bus.Read(pc)`, `pc++`)
- T5–T6: work / close
- T7: `ReturnToDispatcher`

## Groups (simplest → hardest)

Spunta (`[x]`) un gruppo solo quando è completo: catene reali, verifica
esatta al ciclo (isCycleExact) e suite verde.

- [ ] **Gruppo 1 — M1 4T + ops interne 4T**
  NOP, LD r,r', ALU r, INC/DEC r, RLCA/RRCA/RLA/RRA, DAA, CPL, SCF, CCF,
  EX DE,HL, EX AF,AF', EXX, DI, EI, HALT, JP (HL).
- [ ] **Gruppo 2 — Immediati**
  LD r,n (7T), ALU n (7T), LD rr,nn (10T), JP (10T), JR (12T),
  DJNZ (13T/8T).
- [ ] **Gruppo 3 — Famiglia LD memoria diretta/indiretta**
  LD A,(BC)/LD A,(DE), LD (BC),A / LD (DE),A, LD HL,nn,
  LD (nn),HL / LD HL,(nn), LD A,(HL) e LD (HL),r / r,(HL).
- [ ] **Gruppo 4 — Stack e subroutine**
  PUSH rr, POP rr, CALL nn, CALL cc, RET, RET cc, RST n, EX (SP),HL.
- [ ] **Gruppo 5 — I/O**
  IN A,(n), OUT (n),A, IN r,(C), OUT (C),r (11T/12T).
- [ ] **Gruppo 6 — Prefissi CB/ED**
  CB complete (ROT/SHIFT/BIT/RES/SET), ED: blocco INI/IND/INIR/INDR/
  OUTI/OUTD/OTIR/OTDR, CPI/CPD/CPIR/CPDR, LDI/LDD/LDIR/LDDR, RRD/RLD (18T),
  LD (nn),I / LD I,(nn) / LD A,I / LD A,R / NEG / RETN / RETI / im 0/1/2.
- [ ] **Gruppo 7 — Prefissi DD/FD**
  DD/FD complete, DD CB / FD CB, IXH/IXL e IYH/IYL.

## Validation

- Exact-cycle comparison in `sst_test.go`, gated by `isCycleExact(name)`:
  only converted fixtures get `g.Cycle == e.cycle` compared. Expand the list
  per converted group.
- Full suite must stay green (1.600.000/1.600.000) at every step.
- After each group: `go build ./src/hardware/z80/...` then run the suite.

## SST harness notes

- `isCycleExact(name)` in sst_test.go: list of converted fixtures.
- R check: `cpu.r&0x7f`. ioLog compared against `c.Ports`.
- Full-flag (0xFF) + WZ + Q verification.
- Run a single fixture:
  `GOROOT=... go test -count=1 ./src/hardware/z80/... -run '^TestSST/<file>$' -v`
  (anchor carefully: `37.json` matches `cb_37.json`, `dd_37.json`, ...).