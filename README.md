# oledcontrol

A pure-Go, zero-CGO desktop GUI built with [GoGPU](https://github.com/gogpu/gogpu) and [gogpu/ui](https://github.com/gogpu/ui) for changing HDMI input settings on **LG OLED webOS TVs (C2 / webOS 22+)**.

## Features

- **Windows 11 Fluent UI Layout** — left navigation rail (view mode switcher, HDMI 1–4 inputs, tools & data), crisp top command bar, Settings-style header, and classic bottom status bar; follows Windows 10/11 Light/Dark theme and system accent color via `gogpu/ui/theme/fluent`, zero CGO.
- **Profile Wizard (Default Simplified Flow)** — a 3-step wizard to simplify setup:
  1. **Picture Modes** — pick the SDR, HDR10, and Dolby Vision picture modes to apply settings to (with quick `Select All`, `SDR Only`, `HDR & DV`, and `Clear` buttons).
  2. **Advanced Settings** — configure Brightness, Color & White Balance, Clarity & TruMotion, and Aspect Ratio & AI Picture on a single scrollable page (editable offline and in Read-Only mode).
  3. **Save & Export JSON** — review a live summary, name the profile, export it as a JSON profile (including `name` and `target_modes`), save it as a Quick Preset, or apply it directly to your TV.
- **Simple Mode with JSON Presets** — switch between **Wizard**, **Simple**, and **Advanced** mode from the sidebar. Simple Mode displays one-click preset cards loaded from `config.json` and any `*.json` files placed in the `presets/` folder next to your config (`~/.config/oledcontrol/presets` on Linux, `%AppData%\oledcontrol\presets` on Windows). Supports single-preset objects, JSON arrays, and `{"presets": [...]}` bundles, plus native Import / Export Preset JSON dialogs.
- **Export TV Debug / Diagnostics Logs (JSON)** — exports runtime info, TV system/software metadata (`system/getSystemInfo`, `getCurrentSWInformation`), foreground app, full read-only settings probe (including firmware-disallowed `error -1000` keys), endpoint errors, and bounded redacted SSAP/Luna protocol logs (pairing `client-key` values are automatically redacted).
- **Read-Only Settings Probe** — safely probes all HDMI 1–4, Picture, Aspect Ratio, and AI Picture settings as read-only by default (gracefully skipping firmware-disallowed `error -1000` keys). Uncheck **Read-Only** in the command bar to unlock editing.
- **Import / Export JSON Profiles** — save and restore all HDMI 1–4 input settings (labels, icons, signal/gaming toggles) and Picture Mode advanced options via native Windows/OS file dialogs. In Read-Only mode, Import previews settings in the UI without writing to the TV; uncheck Read-Only to apply on import.
- **Import / Export Picture Settings JSON** — export and import all picture settings (Picture Mode, Brightness, Color, Clarity & TruMotion, Aspect Ratio, and AI Picture) and their values to/from a standalone JSON file via **Export Picture JSON** / **Import Picture JSON** in the Picture Mode card and the Clarity & AI tab (also accepts full profile JSON files).
- **HDMI Input → Settings Layout** — select an HDMI port from the left sidebar (showing each input's TV label and active status) to view and edit its settings on the right.
- **Auto-Detect LG TV on Network** — discovers LG webOS TVs on the LAN via SSDP (`Detect` button, and automatically on first launch when no IP is saved).
- **LG webOS C2 SSAP Client** — connects over `wss://<tv-ip>:3001` (with automatic `ws://<tv-ip>:3000` fallback) and saves your pairing `client-key` to your user config directory.
- **HDMI Input Switching** — select HDMI 1–4 and switch active TV input.
- **Input Icon & Label (PC Mode)** — change any HDMI port's icon (`pc`, `gameconsole`, `HDMI_1`–`HDMI_4`, `settopbox`, `bluray`, `hometheater`, `streamingbox`, etc.) and custom label to enable 4:4:4 chroma & low-latency PC Mode.
- **Per-HDMI Signal & Gaming Settings**:
  - **HDMI Deep Color (4K / HDR)** (`uhdDeepColorHDMI{1..4}`)
  - **HDMI PC Mode** (`hdmiPcMode_hdmi{1..4}`)
  - **Game Optimizer** (`gameMode_hdmi{1..4}`)
  - **Instant Game Response (VRR / G-Sync / ALLM)** (`gameOptimizationHDMI{1..4}`)
  - **AMD FreeSync Premium** (`freesyncOLEDHDMI{1..4}`)
- **One-Click PC Monitor Preset** — configures the selected HDMI port with the `PC` icon/label, HDMI Deep Color, HDMI PC Mode, Game Optimizer, and Instant Game Response.
- **Picture Mode & All Advanced Picture Options** (organized in dedicated tabs):
  - **Picture Mode**: SDR, HDR10, and Dolby Vision modes (Game Optimizer, Filmmaker Mode, Cinema, Cinema Home, ISF Expert Bright/Dark, Standard, Vivid, Eco, Sports).
  - **Brightness**: OLED Pixel Brightness (`0–100`), Adjust Contrast (`0–100`), Screen Brightness / Black Level (`0–100`), Auto Dynamic Contrast, HDR Dynamic Tone Mapping (`Off` / `On` / `HGiG`), Peak Brightness, Gamma (`1.9` / `2.2` / `2.4` / `BT.1886`), Video Range / HDMI Black Level, Motion Eye Care, Energy Saving.
  - **Color**: Color Depth (`0–100`), Tint (`-50..+50`), Color Gamut, Dynamic Color / Color Upgrade, Color Temperature (`-50..+50`), White Balance Preset (`Cool` / `Medium` / `Warm 1–3`), Reduce Blue Light (Eye Comfort Mode).
  - **Clarity & AI**: Adjust Sharpness (`0–50`), Super Resolution, Noise Reduction, MPEG Noise Reduction, Smooth Gradation, Cinema Screen (Real Cinema), TruMotion Mode + De-Judder (`0–10`) + De-Blur (`0–10`), OLED Motion Pro (BFI), Dolby Vision Precision Detail, Aspect Ratio, Just Scan, AI Picture Pro, AI Brightness, AI Genre Selection.
- **Automatic Luna Alert Fallback** — if newer webOS firmware rejects direct `ssap://` writes with `401 insufficient permissions`, `oledcontrol` automatically falls back to the internal `luna://` alert bridge.

## Requirements

- **Go 1.27+** (required by `github.com/gogpu/ui v0.1.57`)
- An LG OLED webOS TV (e.g., LG OLED C2) on the same LAN with **LG Connect Apps** enabled (`Settings → General → Devices → External Devices → LG Connect Apps` or `Network → LG Connect Apps`).

## Build & Run

```bash
go mod tidy
go run ./cmd/oledcontrol
```

Or build a standalone binary:

```bash
go build -o oledcontrol ./cmd/oledcontrol
./oledcontrol
```

### Build for Windows

Because `gogpu/ui` is pure Go with zero CGO, no C compiler or MinGW is required.

**On Windows (PowerShell / CMD):**

```powershell
go mod tidy
go build -ldflags="-H windowsgui" -o oledcontrol.exe ./cmd/oledcontrol
.\oledcontrol.exe
```

(`-H windowsgui` hides the background console window when launching the GUI. Omit it if you want to see console logs.)

**Cross-compile for Windows from Linux / macOS:**

```bash
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui" -o oledcontrol.exe ./cmd/oledcontrol
```

## First-Time Pairing

1. Enter your LG OLED C2's local IP address (e.g. `192.168.1.50`) and click **Connect**.
2. Accept the pairing prompt shown on your TV screen using the remote.
3. The pairing `client-key` is saved automatically in your user config directory (`~/.config/oledcontrol/config.json` on Linux, `%AppData%\oledcontrol\config.json` on Windows), so subsequent launches reconnect without prompting.

## Tests

```bash
go test -v -race ./internal/config/... ./internal/webos/...
```

## References

- [LG webOS TV Developer API References](https://webostv.developer.lge.com/develop/references)