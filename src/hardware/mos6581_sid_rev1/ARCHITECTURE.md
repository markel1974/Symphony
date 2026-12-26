# SID MOS 6581 Register Map

The SID MOS 6581 exposes 29 active registers in the Commodore 64 I/O address space at `$D400`–`$D41C` (mirrored every 32 bytes across `$D400`–`$D7FF`). Registers `$D400`–`$D418` are **write-only** (reading them returns the SID internal data bus latch), while `$D419`–`$D41C` are **read-only**.

## Registers by Address

* **`$D400` (54272) - `FREQ_LO_1` (W):** Voice 1 frequency low byte (`F7..F0`).
* **`$D401` (54273) - `FREQ_HI_1` (W):** Voice 1 frequency high byte (`F15..F8`).
* **`$D402` (54274) - `PW_LO_1` (W):** Voice 1 pulse width low byte (`PW7..PW0`).
* **`$D403` (54275) - `PW_HI_1` (W):** Voice 1 pulse width high nibble (`PW11..PW8`, bits `7..4` unused).
* **`$D404` (54276) - `CR_1` (W):** Voice 1 control register (`NOISE | PULSE | SAW | TRI | TEST | RING | SYNC | GATE`).
* **`$D405` (54277) - `AD_1` (W):** Voice 1 Attack (`7..4`) / Decay (`3..0`).
* **`$D406` (54278) - `SR_1` (W):** Voice 1 Sustain (`7..4`) / Release (`3..0`).
* **`$D407` (54279) - `FREQ_LO_2` (W):** Voice 2 frequency low byte.
* **`$D408` (54280) - `FREQ_HI_2` (W):** Voice 2 frequency high byte.
* **`$D409` (54281) - `PW_LO_2` (W):** Voice 2 pulse width low byte.
* **`$D40A` (54282) - `PW_HI_2` (W):** Voice 2 pulse width high nibble (`PW11..PW8`).
* **`$D40B` (54283) - `CR_2` (W):** Voice 2 control register (`NOISE | PULSE | SAW | TRI | TEST | RING | SYNC | GATE`).
* **`$D40C` (54284) - `AD_2` (W):** Voice 2 Attack (`7..4`) / Decay (`3..0`).
* **`$D40D` (54285) - `SR_2` (W):** Voice 2 Sustain (`7..4`) / Release (`3..0`).
* **`$D40E` (54286) - `FREQ_LO_3` (W):** Voice 3 frequency low byte.
* **`$D40F` (54287) - `FREQ_HI_3` (W):** Voice 3 frequency high byte.
* **`$D410` (54288) - `PW_LO_3` (W):** Voice 3 pulse width low byte.
* **`$D411` (54289) - `PW_HI_3` (W):** Voice 3 pulse width high nibble (`PW11..PW8`).
* **`$D412` (54290) - `CR_3` (W):** Voice 3 control register (`NOISE | PULSE | SAW | TRI | TEST | RING | SYNC | GATE`).
* **`$D413` (54291) - `AD_3` (W):** Voice 3 Attack (`7..4`) / Decay (`3..0`).
* **`$D414` (54292) - `SR_3` (W):** Voice 3 Sustain (`7..4`) / Release (`3..0`).
* **`$D415` (54293) - `FC_LO` (W):** Filter cutoff frequency low 3 bits (`FC2..FC0` in bits `2..0`; bits `7..3` unused).
* **`$D416` (54294) - `FC_HI` (W):** Filter cutoff frequency high 8 bits (`FC10..FC3`).
* **`$D417` (54295) - `RES_FILT` (W):** Filter resonance (`RES3..RES0` in bits `7..4`) and filter routing (`FILTEX | FILT3 | FILT2 | FILT1` in bits `3..0`).
* **`$D418` (54296) - `MODE_VOL` (W):** Voice 3 disconnect & filter mode (`3OFF | HP | BP | LP` in bits `7..4`) and Master Volume (`VOL3..VOL0` in bits `3..0`).
* **`$D419` (54297) - `POT_X` (R):** Potentiometer X value (read-only).
* **`$D41A` (54298) - `POT_Y` (R):** Potentiometer Y value (read-only).
* **`$D41B` (54299) - `OSC3` (R):** Oscillator 3 upper 8-bit waveform/noise output (read-only).
* **`$D41C` (54300) - `ENV3` (R):** Envelope Generator 3 8-bit output level (read-only).

## Register Grouping

* **Voice 1 Registers:** `$D400` – `$D406` (modulated by Voice 3 for Sync/RingMod)
* **Voice 2 Registers:** `$D407` – `$D40D` (modulated by Voice 1 for Sync/RingMod)
* **Voice 3 Registers:** `$D40E` – `$D414` (modulated by Voice 2 for Sync/RingMod)
* **Filter & Volume Registers:** `$D415` – `$D418`
* **Read-Only Registers:** `$D419` – `$D41C`
* **Unmapped Addresses (`$D41D` – `$D41F`):** Return the decaying internal SID data bus latch on read.
