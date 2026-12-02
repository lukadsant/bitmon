# Bitmon Desktop Shimeji, Farm Hub & Transport Carrier 🐲💻

Native Windows desktop client for the Bitmon ecosystem, combining a **Desktop Shimeji** (a transparent floating virtual pet that walks across your taskbar), a **System Tray Carrier**, a **Native Farm Hub**, and a complete **Transport Center** (on-screen QR Code, UDP LAN discovery, and 6-digit Cloud Relay transfers without needing a web browser).

Built in **pure Rust** using direct Win32 API bindings (`windows-sys`) for an ultra-lightweight footprint:
- **Binary size:** ~450 KB (single standalone executable — no Electron, WebView, or heavy runtimes).
- **Memory footprint:** ~2.5 MB RAM.
- **CPU usage:** 0.0% when idle.
- **Non-intrusive focus:** Implements `WM_MOUSEACTIVATE -> MA_NOACTIVATE`, ensuring clicking or dragging your pet **never steals window focus** from your code editor, terminal, or game.

---

## 🎮 Features

### 1. Desktop Mascot (Shimeji)
- **Gravity & Taskbar Physics:** Walks dynamically along the Windows taskbar (detected via `SPI_GETWORKAREA`).
- **Drag & Drop:** Left-click and drag your Bitmon anywhere on screen; release to watch it fall smoothly back onto the taskbar with gravity acceleration.
- **Petting & Interaction:** Quick click triggers a happy heart bubble (`❤️`) and stat boost.
- **Context Speech Bubbles:** Displays visual cues for hunger (`🍖`), sleepiness (`💤`), play (`⭐`), and affection (`❤️`).
- **Autonomous AI:** Alternates between walking, looking around, resting, and sleeping.

### 2. System Tray Carrier
- **Persistent Tray Icon:** Registered via `Shell_NotifyIconW`.
- **Live Tooltip:** Hover over the tray icon to inspect name, level, satiety, and energy percentages.
- **Left-Click:** Toggles showing/hiding the desktop mascot.
- **Double-Click:** Opens the **Native Farm Hub** window directly.
- **Toast/Balloon Alerts:** Sends Windows notifications when your Bitmon gets hungry (< 20% satiety).

### 3. Native Farm Hub Window
Open from the context menu or by double-clicking the tray icon:
- **Bitmon Pasture (3×2 Grid):** Displays up to 6 local creatures (`*.bitmon`) with `[ + ]` empty slots.
- **Active Mascot Switching:** Select any creature in the pasture and set it as the active desktop Shimeji.
- **Inspector Panel:** Liquid stat bars for Satiety %, Energy %, Happiness %, Level, XP, Generation, and Hex Genesis DNA with instant feedback banners.
- **Native Care Actions:**
  - `[ 🍖 Feed ]`: Restores satiety, `+5` happiness, `+10` XP.
  - `[ ⭐ Play ]`: Uses `10` energy, `+15` happiness, `+25` XP (with automatic level-up).
  - `[ 🌙 Rest ]`: Restores energy to maximum.
  - `[ 🧬 Mitosis ]`: Clones the selected creature into a new genealogical branch (`branch_id + 1`) in an open pasture slot.
- **Transport, Network & Sharing Bar:**
  - `[ 📁 Import ]`: Native file picker (`GetOpenFileNameW`) with CRC32 integrity verification.
  - `[ 💾 Export ]`: Save your creature to any folder or USB drive (`GetSaveFileNameW`).
  - `[ 📷 QR Code ]`: Renders a crisp native high-res QR Code window to scan directly with the Android app.
  - `[ 📡 Scan LAN ]`: Triggers UDP LAN discovery (Port `9999` / Multicast `239.255.42.99`) to detect Bitmon nodes on your network.
  - `[ ☁️ Cloud Drop ]`: Uploads to a Cloud Relay and copies the 6-digit pickup code to your clipboard.
  - `[ ☁️ Cloud Claim ]`: Reads a 6-digit code and downloads the creature straight into your farm.

### 4. Right-Click Context Menu (Mascot or Tray)
- **Header:** `🐲 [Name] (Lv. [Level] | XP: [XP])`
- **Status Summary:** `🥩 Full: X% | ⚡ Energy: Y% | 💖 Happy: Z%`
- **Quick Actions:** Feed, Play, Sleep/Wake, Open Native Farm, Open Web Portal, Hide/Show Pet, and Save & Exit.

---

## 📦 64-Byte Binary Protocol

The desktop client natively reads and writes the standard 64-byte `.bitmon` format with IEEE 802.3 CRC32 verification:

```text
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|   'B'   |   'M'   |  Version (1)  |   SpeciesID   |  Name ... |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                           ... Name (16 bytes)                 |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                              XP                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|     Level     |    Hunger     |    Energy     |   Happiness   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|    Health     |   BranchID    |          Generation           |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                       Birth Timestamp                         |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                     Last Care Timestamp                       |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                     Genesis DNA (10 bytes)                    |
|                               +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                               |             CRC32             |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|            CRC32              |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

---

## 🚀 Running & Building

### Run on Windows
Double-click `bitmon-desktop.exe` or launch it from Command Prompt / PowerShell:

```cmd
:: Launch with the default creature (draco.bitmon)
bitmon-desktop.exe

:: Or pass a specific .bitmon file path
bitmon-desktop.exe "C:\path\to\my_creature.bitmon"
```

### Build from Source

#### Cross-Compile from Linux / WSL2 to Windows:
```bash
# 1. Install MinGW-w64 toolchain
sudo apt-get install -y gcc-mingw-w64

# 2. Add the Windows GNU target
rustup target add x86_64-pc-windows-gnu

# 3. Build in release mode
cd clients/desktop
cargo build --release --target x86_64-pc-windows-gnu

# Output binary: target/x86_64-pc-windows-gnu/release/bitmon-desktop.exe
```

#### Native Windows Build:
```cmd
cd clients/desktop
cargo build --release
```
