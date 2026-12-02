# 🐲 Bitmon Protocol (v1)

```text
  ____  _ _
 | __ )(_) |_ _ __ ___   ___  _ __
 |  _ \| | __| '_ ` _ \ / _ \| '_ \
 | |_) | | |_| | | | | | (_) | | | |
 |____/|_|\__|_| |_| |_|\___/|_| |_|
   -- Portable 64-byte Bit Creatures Protocol --
```

> *"Creatures that are pure data and can live anywhere."*

The **Bitmon Protocol** is an open specification for representing autonomous, sovereign, and portable virtual creatures in an ultra-compact **64-byte (512-bit)** binary structure.

Bitmon does not depend on central servers, cloud accounts, or proprietary databases. It is designed to live in and travel freely across any physical medium capable of storing or transmitting 64 bytes: **RFID/NFC tags, USB flash drives, SD cards, microcontrollers (ESP32/Arduino), RAM, local files, wireless radio (Wi-Fi/Bluetooth), or even a sheet of paper with a printed QR Code**.

> 📚 **Documentation:** Full documentation site (Read the Docs) coming soon. In the meantime, check out [SPEC.md](SPEC.md) for the wire format, [docs/CONVERTERS.md](docs/CONVERTERS.md) for game bridges, and [docs/FLYMON_ARCHITECTURE.md](docs/FLYMON_ARCHITECTURE.md) for future neural-extension research.

---

## 🧬 1. Philosophy: Genotype vs. Phenotype

At the heart of the protocol is a strict separation between **data** and **visual representation**:

```text
 [ .bitmon FILE (64 bytes of Pure Data) ]  <--- GENOTYPE (The Soul)
                    │
                    ▼
          ┌──────────────────┐
          │    TRANSLATOR    │  <--- INTERPRETER / VIEW LAYER
          └─────────┬────────┘
                    │
   ┌────────────────┼─────────────────┬──────────────────┐
   ▼                ▼                 ▼                  ▼
[Retro Terminal] [OLED Screen]   [Human Lore]       [AI / 3D Engine]
16x16 Pixel Art  SSD1306 128x64  "A serpentine..."  "High-detail 3D..."
```

### Bitmon as a Biological "MIDI File"
A MIDI file does not store recorded audio; it stores pure symbolic instructions (*"play note C at beat X"*). Whatever synthesizer plays it decides whether it sounds like an 8-bit chiptune or a full symphonic orchestra.

Bitmon works the exact same way: **the 64 bytes store the creature's DNA and vital state**. Any device or client that opens it has total freedom to render it as retro 1-bit pixel art, a vibrant modern sprite, a 3D model, or literary lore.

### The Mitosis Rule (Embracing the Nature of Bits)
Instead of building DRM or anti-copying locks that fight how digital files naturally work:
- When a player copies a `.bitmon` file to another machine, the protocol treats duplication as **Biological Mitosis**.
- A new genealogical branch (`BranchID`) is born, allowing both creatures to diverge, evolve differently, and meet again as siblings sharing the same ancestral DNA.

### The Digital Pokéball (Atomic Transport)
When officially transferring a Bitmon to external physical media (such as a USB drive, NFC tag, or phone), the origin device marks its local file as **`IN TRANSIT 🚀`** (`HealthStatus = 3`), preserving the immersion that your companion physically left home with you.

### 🧭 The Ship of Theseus Paradox: Which Bitmon Is the Real One?
Over time, nearly every mutable byte in a Bitmon changes: it gains XP, levels up, gets hungry, recovers, and accumulates generations of care. If copied, one branch might grow into a battle-hardened veteran while the other lives a quiet farm life. **Which one is the real creature?**

The Bitmon Protocol's answer is: **Both are real.**
- **Matter Is Ephemeral:** What defines a living identity is not a specific slab of silicon or carbon, but the **continuity of memory, lineage, and DNA**.
- **No "Fake" Copies:** Whether a Bitmon resides on an NFC keychain, a Windows taskbar, an Android phone, or a printed QR card, each substrate hosts the real creature.
- **Lineage Siblings:** After mitosis, both creatures share the exact same primordial `GenesisDNA` while earning the right to write their own futures.

> *"The body may be plastic, silicon, radio waves, or paper. True existence is the journey of information that refuses to be forgotten."*

---

## 💾 2. 64-Byte Binary Specification (Wire Format)

All multibyte integers use **Big-Endian (Network Byte Order)**. See [SPEC.md](SPEC.md) for the complete specification.

| Offset | Size | Type | Field | Description |
| :--- | :--- | :--- | :--- | :--- |
| `0x00..0x01` | 2 bytes | `char[2]` | **Magic Bytes** | Must always be `0x42, 0x4D` (`"BM"`). |
| `0x02` | 1 byte | `uint8` | **Version** | Protocol version (currently `0x01`). |
| `0x03` | 1 byte | `uint8` | **Species ID** | Species identifier (`0..255`). |
| `0x04..0x13` | 16 bytes | `char[16]` | **Name** | UTF-8 creature name (null-padded). |
| `0x14..0x17` | 4 bytes | `uint32` | **Experience (XP)** | Total accumulated experience points. |
| `0x18` | 1 byte | `uint8` | **Level** | Current Bitmon level (`1..100`). |
| `0x19` | 1 byte | `uint8` | **Hunger** | Hunger level (`0` = full, `100` = starving). |
| `0x1A` | 1 byte | `uint8` | **Energy** | Energy level (`0` = exhausted, `100` = rested). |
| `0x1B` | 1 byte | `uint8` | **Happiness** | Happiness level (`0` = sad, `100` = ecstatic). |
| `0x1C` | 1 byte | `uint8` | **Health Status** | `0`=Normal, `1`=Sleeping, `2`=Sick, `3`=In Transit. |
| `0x1D` | 1 byte | `uint8` | **Branch ID** | Genealogical mitosis branch identifier. |
| `0x1E..0x21` | 4 bytes | `uint32` | **Generation** | Monotonic action & transfer counter. |
| `0x22..0x29` | 8 bytes | `uint64` | **Birth Timestamp** | Unix Epoch (seconds) of birth. |
| `0x2A..0x31` | 8 bytes | `uint64` | **Last Care** | Unix Epoch (seconds) of last interaction. |
| `0x32..0x3B` | 10 bytes | `bytes[10]` | **Genesis DNA** | 80 bits of immutable cryptographic entropy. |
| `0x3C..0x3F` | 4 bytes | `uint32` | **CRC32 Checksum** | IEEE 802.3 CRC32 over the first 60 bytes. |

**Exact Total Size:** **64 bytes (512 bits)**.

---

## 🦴 3. Taxonomy of 14 Body Shapes

Inspired by classic monster-taming anatomical taxonomies, the protocol classifies species into **14 body archetypes**, each with strict limb compatibility and locomotion physics:

1. **Head Only** (Floating with vertical $\pm 1$ px bobbing — e.g., *Gastly / Koffing*)
2. **Head and Legs** (Short bipedal steps — e.g., *Oddish / Torchic*)
3. **Aquatic with Fins** (Fluid fin undulation — e.g., *Magikarp / Goldeen*)
4. **Insectoid** (Segmented with multiple legs — e.g., *Caterpie / Spinarak*)
5. **Classic Quadruped** (Four-legged grounded stance — e.g., *Bulbasaur / Eevee*)
6. **Multiple Pairs of Wings** (Rapid wingbeats — e.g., *Butterfree / Scyther*)
7. **Multiple Bodies / Swarm** (Synchronized multi-core entities — e.g., *Dugtrio / Magneton*)
8. **Tentacles / Polymorphic** (Waving tentacles — e.g., *Tentacool / Octillery*)
9. **Head and Terrestrial Base** (Rooted/burrowed base — e.g., *Diglett / Weepinbell*)
10. **Biped with Tail** (Upright posture with balancing tail — e.g., *Charmander / Lucario*)
11. **Biped without Tail** (Compact humanoid silhouette — e.g., *Machop / Gardevoir*)
12. **Winged / Single Pair of Wings** (Broad-wing flight — e.g., *Pidgey / Zubat*)
13. **Sinusoidal Serpentine** (Lateral wave slithering — e.g., *Ekans / Dratini*)
14. **Floating Head and Arms** (Prominent floating limbs — e.g., *Geodude / Duskull*)

---

## 🐣 4. Lifecycle (Classic V-Pet Pixel Art Progression)

Inspired by the 1997 **Digimon Virtual Pets**, creatures grow across five distinct visual stages driven by `Level`:

- **Baby I / Fresh (Lv. 1–5):** Compact $8\times 8$ to $10\times 10$ primordial sphere with oversized expressive eyes and white highlight reflections.
- **Baby II / In-Training (Lv. 6–14):** $12\times 12$ form sprouting ears/horns, tiny feet, and a sharp grin.
- **Child / Rookie (Lv. 15–29):** 1:1 *Chibi* proportions unlocking the full anatomical **Shape**.
- **Champion / Adult (Lv. 30–50):** Full $16\times 16$ grid presence with claws and mature posture.
- **Mega / Cybernetic (Lv. 51–100):** Maximum complexity with armored plating and hyper-evolved wings/crests.

---

## 🚀 5. Reference Implementation (Go CLI) & Multi-Client Ecosystem

This repository includes the **official Go reference implementation** (with 24-bit TrueColor Unicode half-block `▀` terminal rendering and zero-dependency PNG export), a **native Android client (Kotlin)**, and a **native Windows Desktop Shimeji & Farm Hub (Rust)**.

### Build the Go CLI
```bash
go build -o bitmon cmd/bitmon/main.go
```

### Available CLI Commands

#### 🏡 Virtual Ranch (Digi-Farm)
Scans all `.bitmon` files in the current directory and launches an interactive side-by-side farm:
```bash
./bitmon farm
# Press [A] to feed all residents at once!
```

#### 🌿 Seed a Farm with All 14 Shapes
Automatically generates 14 authentic Bitmons covering the full anatomical taxonomy and lifecycle stages:
```bash
./bitmon seed-farm .
```

#### 🎮 Live Animated Virtual Pet Mode
Runs the real-time terminal pet simulator with breathing/sleep animations and keyboard controls:
```bash
./bitmon live draco.bitmon
# [A] Feed  |  [B] Play (+XP)  |  [S] Sleep  |  [Q] Quit
```

#### 📖 Semantic Translator (Lore & AI Art Prompts)
Translates the 64 bytes into biological lore and a ready-to-use prompt for 4K AI art or 3D generation:
```bash
./bitmon describe examples/samples/naja.bitmon
```

#### 🔍 Inspect Creature
Renders the TrueColor sprite alongside Hunger, Energy, Happiness, and metadata gauges:
```bash
./bitmon inspect draco.bitmon
```

#### 📱 Mobile ↔ PC Web Portal (PWA & QR Code)
Starts a local web portal and renders a QR Code directly in the terminal for smartphone pairing:
```bash
./bitmon portal draco.bitmon
```
- **Adaptive Port Selection:** Automatically falls back to the next free port (`8080`, `8081`, `8082`...) if a port is occupied.
- **Zero-Install Mobile Web App:** Scan the terminal QR Code from Safari or Chrome.
- **Atomic Boarding:** Tap `🚀 Board on Phone` — the PC copy locks into `In Transit` while the creature moves into browser `localStorage`.
- **100% Offline Care on the Go:** Feed, play, level up, and recalculate IEEE 802.3 CRC32 completely offline.
- **Wi-Fi Check-In:** Return home and sync all earned XP and levels back into the PC's `.bitmon` file.

#### 📡 100% Offline Transfer (No Router or Wi-Fi Required)
When you are outdoors or on an isolated network:
1. **PC → Phone:**
   ```bash
   ./bitmon beam draco.bitmon
   ```
   Displays a QR Code and Base64 payload in the terminal to scan or paste on mobile.
2. **Phone → PC:**
   Copy the offline payload from the mobile app and run:
   ```bash
   ./bitmon receive draco.bitmon <payload>
   ```
   The PC validates the CRC32 checksum, clears the transit lock, and saves the updated creature.

#### 📡 P2P LAN Discovery (UDP Port 9999 — Broadcast & Multicast)
Automatically discover Bitmon portals and locate creatures across Ethernet and Wi-Fi without manually typing IPs:
```bash
# Scan the local network for active Bitmon portals
./bitmon scan-lan

# Ask every node on the LAN: "Who has Draco?"
./bitmon locate Draco
```

#### ☁️ Bitmon Cloud Relay (Cross-Network & 4G/5G Transfers)
When two devices are **not on the same LAN** (e.g., home PC and a phone on 4G/5G, or friends in different cities), Bitmon supports a lightweight **Rendezvous Relay** using 6-digit codes with atomic one-time claim (preventing accidental duplication):

```bash
# 1. Start the relay server (locally or on a VPS on port 8082):
./bitmon relay 8082
# Or run the dedicated relay binary:
go run ./cmd/relay 8082

# 2. Sender (PC): Deposit a Bitmon and receive a 6-digit claim code
./bitmon cloud-drop draco.bitmon
# Example output:
#   CODE:      834-291
#   CancelKey: a9f8e2... (to reclaim before pickup)
#   TTL:       10 minutes

# 3. Receiver (Phone on 4G or another PC): Claim by code
./bitmon cloud-claim 834-291 draco.bitmon

# (Optional) Cancel deposit and reclaim before pickup:
./bitmon cloud-cancel 834-291 a9f8e2... draco.bitmon
```

#### 📱 Native Android Client (Zero Browser Sandbox)
Located in [`clients/android/`](clients/android/):
- **Native UDP Broadcast & Multicast:** Uses `DatagramSocket` and `WifiManager.MulticastLock` on UDP port `9999` for true LAN discovery without browser restrictions.
- **Pure Kotlin 64-Byte Codec:** Full Big-Endian pack/unpack and IEEE 802.3 CRC32 verification with JUnit tests.
- **Bitmon Camp, Collection & Offline Care:** Interactive woodland camp, 3-column species collection grid, spotlight care screen, real-time stat decay, care notifications, and a home screen widget.
- **Toggleable Visual Asset Packs:** Switch on the fly between **Modern HD Color**, **Retro 1-bit B&W Pixel Art** (classic Game Boy / 1996 V-Pet style), and **Classic Emoji**.

#### 💻 Native Windows Desktop Client (Rust Shimeji & Farm Hub)
Located in [`clients/desktop/`](clients/desktop/):
- **Ultra-Lightweight Desktop Shimeji:** Written in pure Rust using Win32 APIs (`windows-sys`, ~450 KB binary, ~2.5 MB RAM, 0% idle CPU, zero Electron/WebView overhead). Walks along the Windows taskbar without stealing window focus (`MA_NOACTIVATE`).
- **System Tray & Native Farm Hub:** Manage up to 6 local Bitmons, trigger mitosis, render native QR Codes, scan LAN peers over UDP, or trade via Cloud Relay.

#### 🖼️ High-Resolution PNG Exporter
Export crisp pixel-art PNGs at any integer scale (e.g., 16x → 256×256 px):
```bash
./bitmon render-png draco.bitmon draco.png 16
```

#### 🚀 Physical Media Travel & Return
Move a Bitmon onto a USB flash drive or NFC/RFID carrier while locking the home file in transit mode:
```bash
./bitmon travel draco.bitmon /media/usb/draco.bitmon   # Lock home file, activate on USB
./bitmon return draco.bitmon /media/usb/draco.bitmon   # Restore home file with gained XP
```

#### 🏛️ Shape Gallery, Evolution Demo & Hex Dump
```bash
./bitmon gallery                    # Visual showcase of all 14 body shapes
./bitmon evo-demo 10                # 4-stage evolutionary demo for species 10
./bitmon dump draco.bitmon          # 64-byte hex dump with offsets
./bitmon dump draco.bitmon --json   # JSON debug representation
```

---

## 🐍 6. Interoperability: Build Your Own Generator

Because Bitmon is an open binary specification, anyone can build compatible generators, parsers, or hardware carriers in any language.

Here is a complete, valid 64-byte Bitmon generator in **pure Python** with zero external dependencies ([examples/python/generator.py](examples/python/generator.py)):

```python
import struct, time, os, zlib

def create_bitmon(name: str, species_id: int = 5) -> bytes:
    name_bytes = name.encode("utf-8")[:16].ljust(16, b"\x00")
    birth_time = int(time.time())

    # 60-byte payload in Big-Endian ('>')
    payload = struct.pack(
        ">2sBB16sIBBBBBBIQQ10s",
        b"BM", 1, species_id, name_bytes,
        150, 2, 10, 95, 90, 0, 0, 1,
        birth_time, birth_time, os.urandom(10),
    )
    # IEEE 802.3 CRC32 checksum over the first 60 bytes
    crc = zlib.crc32(payload) & 0xFFFFFFFF
    return payload + struct.pack(">I", crc)

with open("my_creature.bitmon", "wb") as f:
    f.write(create_bitmon("Solaris", 5))
```

Any Bitmon created by this Python script opens with **100% compatibility** across the Go CLI, Web Portal, Android app, and Windows Rust Desktop client.

---

## 📚 Additional Documentation

- 👉 **[Bitmon Protocol Specification (v1)](SPEC.md)** — Normative 64-byte binary layout, CRC32, decay, and mitosis rules.
- 👉 **[Bidirectional Converters & Game Bridges](docs/CONVERTERS.md)** — Lossless roundtrip strategies for Pokémon, Digimon, Chao Garden, and MMOs.
- 👉 **[Biological AI & Modular TLV Architecture (Future Research)](docs/FLYMON_ARCHITECTURE.md)** — Exploring distilled biological connectomes (FlyWire) and optional `.brain` TLV extensions.
- 👉 **[Android Client Guide](clients/android/README.md)** — Architecture, LAN UDP discovery, and APK build instructions.
- 👉 **[Windows Desktop Shimeji Guide](clients/desktop/README.md)** — Win32 Rust architecture, Native Farm Hub, and cross-compilation.

---

## 📁 Repository Structure

```text
bitmon/
├── SPEC.md                     # Normative 64-byte binary protocol specification
├── cmd/                        # Go CLI entrypoints (bitmon CLI & cloud relay server)
├── pkg/                        # Go core packages (binary codec, farm, portal, LAN discovery, relay, render)
├── clients/
│   ├── android/                # Native Android client (Kotlin + Gradle)
│   └── desktop/                # Native Windows Shimeji & Farm Hub (Rust + Win32 API)
├── docs/                       # Interoperability bridges & future architecture research
├── examples/
│   ├── python/                 # Zero-dependency Python 64-byte generator
│   └── samples/                # Sample .bitmon files and rendered PNG sprites
└── draco.bitmon                # Ready-to-use sample creature for quick CLI testing
```

---

## 📄 License & Attributions

The Bitmon Protocol specification and reference codebase are open-source under the [MIT License](LICENSE). Any developer, maker, or artist is free to implement the Bitmon protocol in any hardware, software, or game.

Third-party asset attributions are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
