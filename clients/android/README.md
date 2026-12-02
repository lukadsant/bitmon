# Bitmon Android Client & LAN P2P Carrier

Native Android client for the **Bitmon Protocol** (open 64-byte binary creature specification).

Unlike mobile web browsers (Safari, Chrome) where W3C security sandboxes block raw UDP sockets and broadcast transmissions, this native client has direct access to `DatagramSocket` and `WifiManager.MulticastLock`, enabling decentralized peer-to-peer (P2P) local network discovery and transfers without relying on external internet or central cloud servers.

---

## ✨ Features

- **Bitmon Camp (Home):** Woodland clearing where your active Bitmon roams around a campfire with live mood bubbles and HUD status alerts.
- **Spotlight Care & Real-Time Decay:** Dedicated interaction screen with Feed, Play, and Rest hero actions, live Tamagotchi-style stat decay, scheduled care notifications, and a home screen widget.
- **Species Collection Grid:** 3-column catalog displaying discovered species, elemental badges, levels, and active party filters.
- **Toggleable Visual Asset Packs:** Switch themes on the fly from the top HUD or Profile settings:
  - 🎨 **Modern HD Color** (vibrant pixel-art sprites & scenery)
  - 🕹️ **Retro Pixel Art B&W** (classic 1-bit Game Boy / 1996 V-Pet LCD style)
  - 👾 **Classic Emoji** (lightweight system emoji mode)
- **P2P LAN Discovery, Direct IP, QR Code & Cloud Relay:** Move Bitmons seamlessly between your PC and phone over LAN, offline QR/Base64 payloads, or 6-digit Cloud Relay codes.

---

## 📡 How P2P LAN Discovery Works

```mermaid
sequenceDiagram
    autonumber
    participant App as 📱 Android Client (Wi-Fi)
    participant LAN as 🌐 Local Network (UDP 9999)
    participant PC as 💻 PC / Host (Ethernet)

    Note over PC: bitmon portal draco.bitmon
    App->>LAN: UDP Broadcast/Multicast: {"type":"DISCOVER"}
    LAN->>PC: Deliver datagram
    PC-->>App: UDP Reply: {"type":"ANNOUNCE","node_id":"PC-Host","http_port":8081,"bitmons":["Draco"]}
    Note over App: Shows PC and Draco on LAN Radar
    App->>PC: GET http://192.168.1.3:8081/api/raw
    PC-->>App: 64 raw binary bytes
    Note over App: Validates IEEE 802.3 CRC32 & loads Draco offline
    Note over App: User feeds & plays offline (+XP)
    App->>PC: POST http://192.168.1.3:8081/api/raw (updated 64 bytes)
    PC-->>App: 200 OK (Creature synced back to PC)
```

1. **Broadcast & Multicast Discovery (UDP 9999):** Sends a JSON datagram `{"type":"DISCOVER"}` over LAN broadcast (`255.255.255.255:9999`) and multicast (`239.255.42.99:9999` / `ff02::4299`).
2. **Auto-Announcement:** Any host running `./bitmon portal <file>` responds with its node ID, HTTP port, and resident creatures.
3. **Direct Lookup ("Where is my Bitmon?"):** Sends `{"type":"WHO_HAS","target":"Draco"}` so the holding node replies with `{"type":"FOUND", ...}`.
4. **Lossless P2P Transfer:** Downloads the exact 64 bytes via `/api/raw`, validates the IEEE 802.3 CRC32 checksum, and runs offline care locally.
5. **One-Tap Return to PC:** Pushes the updated 64 bytes back to the PC `.bitmon` file.

---

## 📁 Project Structure

```text
clients/android/
├── build.gradle.kts              # Root Gradle configuration
├── settings.gradle.kts           # :core and :app modules
├── gradle.properties
├── core/                         # Pure Kotlin module (64-byte codec, decay simulation, UDP parser)
│   ├── src/main/kotlin/org/bitmon/core/
│   │   ├── BitmonModel.kt        # Bitmon data model & real-time stat simulation
│   │   ├── BitmonBinary.kt       # 64-byte Big-Endian pack/unpack + IEEE 802.3 CRC32
│   │   ├── BitmonStorage.kt      # Persistence & mitosis helpers
│   │   └── DiscoveryParser.kt    # UDP LAN discovery JSON parser
│   └── src/test/kotlin/          # JUnit automated unit tests
└── app/                          # Android Application module
    ├── src/main/AndroidManifest.xml
    ├── src/main/java/org/bitmon/
    │   ├── MainActivity.kt       # Camp, Collection, Care Spotlight, Themes & Trade UI
    │   ├── network/
    │   │   ├── LanDiscoveryManager.kt # UDP DatagramSocket + MulticastLock
    │   │   └── BitmonClient.kt        # HTTP REST client for P2P & Cloud Relay sync
    │   ├── notifications/        # Real-time care reminders & boot receiver
    │   └── widget/               # Native Android home screen widget
    └── src/main/res/             # Layouts, drawables, pixel-art sprites & themes
```

---

## 🚀 Building & Installing the APK

### 1. Build via CLI (No Android Studio Required)
Ensure the Android SDK is installed (configured via `ANDROID_HOME` or `local.properties`), then run:
```bash
cd clients/android
gradle test assembleDebug
# Or using the Gradle wrapper if installed: ./gradlew test assembleDebug
```
The compiled APK is generated at:
`clients/android/app/build/outputs/apk/debug/app-debug.apk`

### 2. Install on Your Phone
- **Via USB (`adb`):**
  ```bash
  adb install -r clients/android/app/build/outputs/apk/debug/app-debug.apk
  ```
- **Via Bitmon Web Portal:** Run `./bitmon portal draco.bitmon`, scan the terminal QR Code on your phone, and tap **"Download Native Android App (.apk)"** (optionally set `BITMON_APK_PATH` to point directly to your APK).

### 3. Open in Android Studio (Optional)
1. Open **Android Studio**.
2. Choose **Open** and select the `clients/android/` directory.
3. Connect an Android device with USB Debugging enabled (or launch an emulator).
4. Click **Run 'app'** (`Shift + F10`).
