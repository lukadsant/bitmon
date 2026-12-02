# 🌉 Interoperability & Bidirectional Converters Guide

The **Bitmon Protocol** was designed to act as the **"Esperanto of Digital Creatures"** — an open, universal interchange format capable of carrying monsters across different game engines, consoles, and physical media.

This guide explains how developers can build **Bidirectional Converters (Bridges)** between Bitmon and other games (Pokémon, Digimon, Tamagotchi, Sonic Adventure Chao Garden, etc.) without losing game-specific data (*Lossless Roundtrip*), as well as the architectural distinction between local/offline games and central-server MMOs.

---

## 1. The Roundtrip Challenge

A `.bitmon` file is exactly **64 bytes**, holding a creature's universal biological core and vital stats.

Complex games, however, store title-specific metadata that does not belong in a universal 64-byte core:
- **Pokémon (Gen 3 `.pk3`):** 100 bytes (4 specific moves, Poké Ball type, Trainer ID, Secret ID, Contest Ribbons).
- **Digimon World (PS1):** Discipline gauges, accumulated fatigue, care mistakes.
- **Sonic Adventure (Chao `.vms`):** Alignment vectors for Hero/Dark Chao transformations.

Naively compressing 100–200 bytes down to 64 bytes and discarding the rest would make returning to the original game lossy.

To solve this cleanly, the Bitmon Protocol defines **two lossless data-preservation strategies**:

---

## 2. Two Lossless Roundtrip Strategies

```mermaid
flowchart TD
    subgraph OriginGame["Origin Game (e.g., Pokémon FireRed .sav)"]
        NativeSave["Full Native Save Data (100 bytes)<br/>Moves, Trainer ID, Poké Ball, Ribbons"]
    end

    subgraph Bridge["Bidirectional Converter"]
        Extractor["Extractor / Injector"]
    end

    subgraph PhysicalMedia["Physical Media (RFID Tag / USB Drive)"]
        Block0["Block 0 (Bytes 0..63):<br/>Universal Bitmon Core (64 bytes)"]
        Block1["Block 1 (Bytes 64..200):<br/>Preserved Native Payload"]
    end

    NativeSave -->|"1. Export to Tag"| Extractor
    Extractor --> Block0 & Block1

    Block0 -->|"2. Travels in the real world, trains, gains XP"| Block0

    Block0 & Block1 -->|"3. Import back"| Extractor
    Extractor -->|"Applies new Level/XP while preserving original moves"| NativeSave
```

### Strategy 1: Extended Payload on RFID/NFC Tags (100% Offline & Physical)
Most commercial RFID/NFC tags (such as **NTAG215** or **MIFARE Classic 1K**) provide **504 to 1024 bytes** of writable memory:
- **Block 0 (Bytes 0..63):** The official **64-byte Bitmon Core**. Any Bitmon-compatible device (CLI, ESP32 keychain, phone, desktop) reads these 64 bytes so you can feed, play, and train your creature anywhere.
- **Block 1 (Bytes 64+):** The origin game's **"Native Luggage"** (e.g., the untouched 100-byte `.pk3` struct).

**How the return trip works:**
1. Your monster travels on an NFC tag and levels up (e.g., Lv. 40 → Lv. 45).
2. When you tap the tag back on your PC:
   - The converter reads the preserved Native Luggage from Block 1.
   - Reads the updated Level and XP earned in Block 0.
   - Merges the new progress into the native struct and writes it back into the game save — **keeping 100% of moves, ribbons, Trainer IDs, and game-specific traits intact**.

---

### Strategy 2: Hash-Keyed Dimensional Vault (Vault Pattern)
When the physical medium is strictly capacity-constrained (e.g., a tiny 64-byte tag or a printed paper QR card):
1. On export, the converter stores the original native payload in a local vault directory:
   `vault/<GenesisDNA>.pk3`
2. The Bitmon's immutable 10-byte `GenesisDNA` acts as the **cryptographic lookup key**.
3. The creature travels the world carrying only its ultra-lightweight 64-byte Bitmon core.
4. Upon returning home, the converter retrieves the original native file by `GenesisDNA`, merges gained XP/levels, and restores the creature into the native save.

---

## 3. Central-Server MMOs vs. Local Games

A common architectural question is:
> *"If my pet lives in an MMO (World of Warcraft, Final Fantasy XIV, PokeMMO, Tibia), can I move it into a Bitmon and send it back later?"*

### The Reality of Closed Servers
- **Offline / Local Games (GBA, PS1, Emulators, V-Pets):** The player is the **sovereign owner of the save file** (`.sav`) with full read/write access. True atomic "Move" (cut & paste) is completely possible.
- **Central-Server MMOs:** Creature records live inside the publisher's cloud database. Players do not have direct write access to lock or remove server-side pets.

### How Bitmon Bridges Work with MMOs
Unless an MMO offers an official custody/escrow API, **exporting from an MMO acts as a Holographic Projection (Digital Twin) rather than an atomic move**:

1. **Snapshot Read:** A bridge reads your MMO pet's attributes (via public inspection API, combat logs, or game addon) and mints a 64-byte Bitmon carrying its matching name and stats.
2. **Parallel Life (Mitosis):**
   - The original pet **remains active on the MMO server**.
   - The Bitmon becomes its **physical-world avatar** traveling on your NFC keychain or living in your local farm (`bitmon farm`).
3. **Future Modded / Community Servers (Escrow API):**
   - Community-run servers or indie MMOs can implement native custody locks: exporting to a Bitmon sets the server pet to *"Resting in Stable (Locked)"* until the signed 64-byte packet returns with updated XP.

---

## 4. Attribute Mapping Reference (Bitmon $\leftrightarrow$ Other Games)

| Bitmon Field | Pokémon (Gen 3) Mapping | Digimon World Mapping |
| :--- | :--- | :--- |
| **`Name`** (16 bytes) | Pokémon Nickname (GBA charset encoded) | Partner Digimon Name |
| **`Level`** (`1..100`) | Exact Creature Level | Maturity Level / Stage |
| **`XP`** (`uint32`) | Experience points along species growth curve | Battle experience |
| **`Happiness`** (`0..100`) | Friendship (`0..255` scaled) | Partner Happiness |
| **`Hunger`** (`0..100`) | N/A (Pokémon) | Hunger gauge & weight |
| **`GenesisDNA[0]`** | **PID & Shiny Flag** | Color palette & mutation seed |
| **`GenesisDNA[2..7]`** | **IVs (`0..31`)** for HP, Atk, Def, Spe, SpA, SpD | Genetic stat bonuses |

---

## 5. Summary

Bitmon does not try to replace native game formats — it serves as the **universal physical transport bridge**.

Building a converter for your favorite game only requires implementing two functions:
1. `ExportToBitmon(nativeSave) -> (*Bitmon, nativePayload)`
2. `ImportFromBitmon(*Bitmon, nativePayload) -> updatedNativeSave`

Any developer is welcome to build bridges connecting Bitmon to any gaming universe!
