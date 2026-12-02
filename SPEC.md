# Bitmon Protocol Specification (v1)

The **Bitmon Protocol** is an open specification for representing autonomous, portable virtual creatures in a compact **64-byte** binary structure.

Any device, programming language (Go, C, C++, Python, Rust, Kotlin, JavaScript, etc.), or physical transport medium (RFID/NFC tag, USB flash drive, local file, RAM, QR Code, or wireless transmission) capable of storing or transmitting 64 bytes can create, read, and update a Bitmon.

---

## 1. Binary Memory Layout (64 Bytes)

All multibyte integers use **Big-Endian (Network Byte Order)**.

| Offset (Hex) | Offset (Dec) | Size | Type | Field | Description |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `0x00..0x01` | 0..1 | 2 bytes | `char[2]` | **Magic Bytes** | Must always be `0x42, 0x4D` (ASCII `"BM"` for Bitmon). |
| `0x02` | 2 | 1 byte | `uint8` | **Protocol Version** | Protocol version. Currently `0x01`. |
| `0x03` | 3 | 1 byte | `uint8` | **Species ID** | Base species identifier (`0..255`). |
| `0x04..0x13` | 4..19 | 16 bytes | `char[16]` | **Name** | Bitmon name in UTF-8/ASCII (right-padded with null bytes `0x00`). |
| `0x14..0x17` | 20..23 | 4 bytes | `uint32` | **Experience (XP)** | Total accumulated experience points. |
| `0x18` | 24 | 1 byte | `uint8` | **Level** | Current Bitmon level (`1..100`). |
| `0x19` | 25 | 1 byte | `uint8` | **Hunger** | Hunger level (`0` = full, `100` = starving). |
| `0x1A` | 26 | 1 byte | `uint8` | **Energy** | Energy level (`0` = exhausted, `100` = fully rested). |
| `0x1B` | 27 | 1 byte | `uint8` | **Happiness** | Happiness level (`0` = depressed, `100` = ecstatic). |
| `0x1C` | 28 | 1 byte | `uint8` | **Health Status** | Vital state: `0`=Normal, `1`=Sleeping, `2`=Sick, `3`=In Transit. |
| `0x1D` | 29 | 1 byte | `uint8` | **Branch ID** | Genealogical mitosis branch ID (`0`=Alpha Trunk, `1..255`=Branches). |
| `0x1E..0x21` | 30..33 | 4 bytes | `uint32` | **Generation** | Monotonic counter of care actions and transfers performed. |
| `0x22..0x29` | 34..41 | 8 bytes | `uint64` | **Birth Timestamp** | Unix Epoch (in seconds) when the Bitmon was born. |
| `0x2A..0x31` | 42..49 | 8 bytes | `uint64` | **Last Care Timestamp** | Unix Epoch (in seconds) of the last interaction. |
| `0x32..0x3B` | 50..59 | 10 bytes | `bytes[10]` | **Genesis Hash (DNA)** | 10-byte immutable entropy hash generated at birth for universal identity. |
| `0x3C..0x3F` | 60..63 | 4 bytes | `uint32` | **CRC32 Checksum** | IEEE 802.3 CRC32 checksum computed over the first 60 bytes (`0x00..0x3B`). |

**Exact Total Size:** **64 bytes (512 bits)**.

---

## 2. Integrity Validation (CRC32)

1. To verify packet integrity, compute **CRC32 (IEEE 802.3)** over bytes `0x00` through `0x3B` (the first 60 bytes).
2. The computed checksum must strictly equal the `uint32` stored in bytes `0x3C..0x3F`.
3. If the CRC32 does not match, the file, network packet, or RFID tag read MUST be rejected as corrupted.

---

## 3. Temporal Decay (Real-Time Simulation)

A Bitmon reacts to the passage of real-world time:

$$\Delta t = \text{CurrentTimestamp} - \text{LastCareTimestamp}$$

- For every **1 hour** of elapsed real time:
  - **Hunger** increases by `+5` (capped at `100`).
  - **Energy** decreases by `-3` (while awake).
  - If **Hunger** remains $> 80$ for more than 12 hours, vital state transitions to `HealthStatus = 2` (Sick).

---

## 4. Mitosis Philosophy (Duplication & Branching)

If a system loads two Bitmons sharing the same `Genesis Hash` and `Birth Timestamp`:
- Both descend from the same primordial creature.
- If their histories have diverged (e.g., different `Last Care Timestamp` or `Generation` counters), one node SHOULD assign a new `Branch ID` (e.g., incrementing `Branch ID`), formalizing **Mitosis** so both lineages can coexist and evolve independently without data corruption.
