# Biological AI Architecture & Modular Portable Monster Protocol (Research)

Reference architecture document consolidating concepts on using distilled biological connectomes (such as FlyWire) in Monster Taming / Virtual Pet games, combined with an extensible TLV binary protocol for transporting creatures across heterogeneous open-source clients.

---

## 1. Foundations: The Fruit Fly Connectome (FlyWire)

**FlyWire** is a complete neural wiring map of the fruit fly (*Drosophila melanogaster*), comprising roughly 140,000 neurons and 50 million synapses.

- **Pre-wired Circuits vs. Recorded Memory:** A connectome does not store scripted animations or videos; it encodes reflex circuits and innate motor patterns (essentially biological firmware). Specific sensory inputs propagate signals that produce emergent behaviors (foraging, fleeing, grooming).
- **Internal States Without Consciousness:** Signals such as hunger, drive, and nociception (pain) act as functional variables shifting synaptic weights and action priorities — without requiring self-awareness or subjective consciousness.
- **Body Agnosticism (Embodiment):** Because the brain processes normalized numeric inputs (sensors) and emits numeric outputs (motor impulses), the same neural core can drive any virtual or robotic body (e.g., an electric monster in a game).
- **Bounded Plasticity:** Learning happens through simple associative conditioning (operant/classical reinforcement mediated by neuromodulators like dopamine and octopamine), allowing players to train stimulus-response habits without brittle tactical scripting.

---

## 2. Game Design Application (Monster Taming & Virtual Pets)

While tactical action games benefit from deterministic algorithms (Behavior Trees, GOAP), games centered on living companions (*Digimon World*, *Tamagotchi*, open-world monster taming) gain unique charm from the organic noise and emergence of a simulated connectome.

### Technical Trade-offs

| Dimension | Classical AI (FSM / Behavior Trees) | Simulated Connectome (Biological Neural Net) |
| :--- | :--- | :--- |
| **Behavior** | Predictable, tightly authored | Organic, emergent, natural hesitation & noise |
| **Compute Cost** | Minimal (microseconds on CPU) | High if full (140k neurons); lightweight when distilled |
| **Design Control** | Easy to tune via explicit parameters | Harder to debug; requires neuromodulator calibration |
| **Training / Memory** | Explicit counters (e.g., `affection = 10`) | Plastic synaptic weights shaped by lived experience |

### Mobile Viability (APK / CPU-Only, No GPU Required)

For a single companion monster on mobile hardware, no dedicated GPU is required:
1. **Connectome Distillation:** Strip insect-specific optical/wing motor lobes and retain only the decision-making core (*Mushroom Body* and *Central Complex*), shrinking the network to **~2,000–5,000 neurons**.
2. **Tick Decoupling:** Rendering runs at 60 FPS while the neural core ticks at **10–20 Hz** on a background thread.
3. **Sparse Spiking Computation:** Using **Spiking Neural Networks** (binary `0`/`1` spikes) in optimized Rust/C++/Kotlin, each tick completes in **< 0.5 ms** on a mobile CPU.

---

## 3. Modular Binary Protocol Architecture (TLV Extension)

To allow creatures to travel across diverse open-source clients (mobile, desktop, terminal, microcontrollers like ESP32) via QR Code, NFC, Bluetooth, or disk files, the architecture cleanly separates **immutable identity** from **optional cognitive extensions**.

### Layered Structure (TLV — Type-Length-Value)

```text
+-----------------------+-----------------------------------+-----------------------------------+
|   CORE BLOCK (Fixed)  |   EXTENSION 01: Neural Mind       |   EXTENSION 02: Custom Data       |
|   64 - 128 bytes      |   (Optional / Pluggable)          |   (Optional / Pluggable)          |
+-----------------------+-----------------------------------+-----------------------------------+
```

#### Layer 1: Base File (`monster.core` — 64 to 128 bytes)
Contains the immutable essence compact enough for constrained physical media (QR Codes / NTAG215):
- **Header:** Magic Bytes, protocol version, and CRC32 integrity checksum.
- **Identity:** Unique creature UUID / Genesis DNA and birth timestamp.
- **Base Genome:** Deterministic PRNG seed for appearance and core traits.
- **Capability Bitmask:** Flags indicating which extensions are linked or supported.

#### Layer 2: Pluggable Extensions (`monster.brain`, `monster.mem`, etc.)
Independent binary modules bound by creature identity (or concatenated in a TLV stream):
- **Binding Header:** Target creature ID + Extension Type ID (e.g., `EXT_FLY_BRAIN_V1`) + Length (bytes).
- **Temperament Genome (~16–64 bytes):** Baseline neuromodulator multipliers (curiosity, boldness, caution).
- **Homeostatic State (~8–16 bytes):** Current `uint8` levels for hunger, energy, stress, and health.
- **Associative Memory (~128–512 bytes):** Quantized `int8` vector storing plastic synaptic weights learned over the monster's lifetime.

### Architectural Benefits
- **Graceful Fallback:** Lightweight clients (without neural-net support or receiving only `.core`) skip unknown TLV blocks using the `Length` field and run a standard fallback AI. When the creature returns to a full client holding its `.brain` module, its learned habits resume seamlessly.
- **Mind Portability & Transplants:** Because cognition is decoupled from the body, a `.brain` file can theoretically be transferred onto another `monster.core`, letting a new body inherit the instincts and memories of another creature.

---

## 4. Abstract Interface Contract (Open-Source Clients)

To stay engine-, language-, and rendering-agnostic (2D, 3D, terminal, or embedded OLED), clients communicate with the neural core over a normalized bus (`0.0..1.0` or fixed-point `0..255`):

### Sensor Bus (`Inputs -> Brain`)
- `S_PROXIMITY_THREAT`: Nearby threat or unfamiliar entity.
- `S_FOOD_SIGNAL`: Detection of food or energy resource.
- `S_AFFINITY_TOUCH`: Positive reinforcement (petting, praise, reward).
- `S_PAIN_DAMAGE`: Physical harm, scolding, or hostile environment.
- `S_NOVELTY`: Unseen environmental stimulus triggering curiosity/exploration.

### Actuator Bus (`Brain -> Client`)
- `M_APPROACH` / `M_FLEE`: Curious approach or evasive retreat impulse.
- `M_CONSUME`: Eat food or absorb energy.
- `M_ATTACK_SPECIAL`: Trigger species-specific signature action.
- `M_REST` / `M_IDLE_GROOM`: Rest for homeostatic recovery or idle grooming animation.

### Cross-Platform Determinism
Synaptic weight updates in the specification SHOULD use **integer / fixed-point arithmetic** rather than floating point. This prevents subtle IEEE 754 rounding drift across architectures (`x86_64` PC, `ARM64` Android, `Xtensa` ESP32), ensuring identical stimulus histories yield identical brain state checksums everywhere.

---

## 5. Suggested Prototyping Roadmap

1. Keep the minimal **64-byte Core block** (`SPEC.md`) validated across multiple languages (Go, Kotlin, Rust, Python).
2. Implement a **TLV block parser** so clients safely ignore unknown extension types without failing.
3. Define the abstract sensor/actuator bus using fixed-point `uint8` values (`0..255`).
4. Prototype the distilled spiking neural core (2,000–5,000 sparse neurons) ticking at 10–20 Hz off the UI thread.
5. Surface minimal live behavioral feedback (curiosity, caution, hunger, affection) across desktop and mobile clients.
