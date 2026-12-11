<div align="center">

<img src="assets/icons/nekoparse-brand-512.png" alt="NekoParse" width="180" height="180" />

# NekoParse

**Offline, high-speed WhatsApp chat archive viewer for Desktop and Android.**  
Turn raw exported `.zip` archives and `.txt` + media folders back into a fast, searchable, native chat experience.

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![CI](https://github.com/mkkurisu/Project_WP26EXPORTER/actions/workflows/ci.yml/badge.svg)](https://github.com/mkkurisu/Project_WP26EXPORTER/actions/workflows/ci.yml)
[![Build](https://github.com/mkkurisu/Project_WP26EXPORTER/actions/workflows/build.yml/badge.svg)](https://github.com/mkkurisu/Project_WP26EXPORTER/actions/workflows/build.yml)
![Go](https://img.shields.io/badge/Core-Go%20%2B%20SQLite%20FTS5-00ADD8?logo=go&logoColor=white)
![Platforms](https://img.shields.io/badge/Platforms-Windows%20%7C%20Linux%20%7C%20Android-222222)

</div>

---

## Why NekoParse?

WhatsApp lets you export chats as `.zip` archives, yet leaves you with a flat `.txt` file next to thousands of unorganized images, `.opus` voice notes, `.mp4` videos, and animated `.webp` stickers—with no way to import them back.

**NekoParse** parses those exports locally into an indexed SQLite FTS5 database and reconstructs the conversation with inline media, smooth seeking, instant search, and zero cloud dependency.

## Key Features

- **Built for Massive Chats:** Streaming parser + batched SQLite FTS5 bulk importer handles hundreds of thousands of messages in seconds, with configurable chunk pagination (`50`–`500` messages) and zero-copy folder linking on PC.
- **Full Inline Media Playback:** View photos, GIFs, static & animated `.webp` stickers, `.mp4` videos, `.opus` voice notes (`1x` / `1.5x` / `2x` speed + seek bar), and documents right where they were sent via an HTTP Range-capable local media server.
- **Smart Navigation & Tools:**
  - **"Who am I?"** participant selector to align your own messages to the right.
  - **FTS5 Full-Text Search** with pagination and center-aligned jump to context.
  - **Date Jump** calendar, **Starred Messages**, **Jump to Top / Bottom**, and automatic **Last-Read Position** resume.
  - **Categorized Media Gallery** (Photos, Videos, Audio, GIFs, Stickers, Documents) + zoomable fullscreen **Lightbox**.
- **Real-World Export Fidelity:** Handles Android & iOS multi-locale date formats (TR / EN / DE, 12h & 24h), invisible Unicode markers (`\u200E`/`\u200F`/`\uFEFF`), multiline blank-line bodies, edited tags, deleted notices, and view-once media placeholders.
- **Refined Themes & Low-End Mode:** Built-in **Liquid Glass**, **AMOLED Black**, **Obsidian Dark**, **WhatsApp Classic Dark**, and **Clean Light** themes, custom accent color picker, and a **Low-End Performance Mode** that disables heavy blur/animations.
- **Multilingual UI:** Turkish (`tr`), English (`en`), and German (`de`).
- **Private & FOSS:** Works completely offline—no telemetry, no analytics, no proprietary SDKs, and no remote CDNs. Designed for GitHub Releases, F-Droid, and IzzyOnDroid.

## Architecture

NekoParse uses a clean monorepo built around a shared Go core:

| Module | Stack | Role | Status |
|---|---|---|---|
| `core/` | Go + pure-Go SQLite (`FTS5`) | Streaming parser, fast bulk importer, queries, HTTP Range media handler, `gomobile` bridge | Ready |
| `desktop/` | Wails v2 (Go) + React + TypeScript | Windows (`.exe` / NSIS) & Linux (`.deb`, `.AppImage`, `.tar.gz`, binary) desktop app | Ready |
| `android/` | Kotlin + Jetpack Compose + `gomobile` + Media3 + Coil | Native Android app (`io.github.mkkurisu.nekoparse`) | Planned (Next Phase) |

## Building from Source

### Prerequisites
- **Go** `1.22+`
- **Node.js** `20+` & **pnpm**
- **Wails CLI v2:** `go install [github.com/wailsapp/wails/v2/cmd/wails@latest](https://github.com/wailsapp/wails/v2/cmd/wails@latest)`
- **Linux only:** `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`, `pkg-config`

### Run Core Tests
```bash
cd core
go vet ./...
go test ./...
```

### Build Desktop App
```bash
cd desktop
# Windows
wails build -clean
# Linux
wails build -tags webkit2_41 -clean
```

Prebuilt installers and packages are generated automatically via [GitHub Actions](https://github.com/mkkurisu/Project_WP26EXPORTER/actions/workflows/build.yml) and published on the [Releases](https://github.com/mkkurisu/Project_WP26EXPORTER/releases) page.

## Privacy

All parsing, indexing, and media playback happen strictly on your device:
- Desktop stores its index under your local user config directory (`NekoParse/`).
- No chat contents, filenames, or usage data ever leave your machine.

## License

Licensed under the [GNU General Public License v3.0 or later](LICENSE) (`GPL-3.0-or-later`).
