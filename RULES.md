# NekoParse — Project Rules & Agent Operating Manual

## 1. Identity & Monorepo Architecture
- **App Name:** `NekoParse`
- **App / Android Package ID:** `io.github.mkkurisu.nekoparse`
- **Repository:** `https://github.com/mkkurisu/NekoParse`
- **License:** `GPL-3.0-or-later` (strictly FOSS, F-Droid & IzzyOnDroid compliant).
- **Monorepo Layout:**
  - `core/` — Standalone Go module (`github.com/mkkurisu/NekoParse/core`). Pure-Go SQLite (`modernc.org/sqlite`) + FTS5, streaming WhatsApp parser, fast bulk importer, HTTP Range media handler, and `gomobile`-ready JSON facade (`core/mobilebridge`). **ZERO** Wails, desktop, or Android UI dependencies.
  - `desktop/` — Wails v2 Go backend (`github.com/mkkurisu/NekoParse/desktop`, replacing `core => ../core`) + strict TypeScript/React/Vite (`pnpm`) frontend in `desktop/frontend/`. Targets Windows & Linux.
  - `android/` — Native Kotlin + Jetpack Compose + `gomobile` `.aar` + Media3 (ExoPlayer) + Coil (animated WebP/GIF). Targets Android (`io.github.mkkurisu.nekoparse`). **NO** WebView UI.
  - `assets/` — Committed production icon/brand assets generated from locally ignored `ref_app_icon.png` (brand/README/splash/store) and `ref_app_icon2.png` (main app icon).
  - `fastlane/` — F-Droid & IzzyOnDroid metadata (`en-US`, `tr-TR`, `de-DE`).

## 2. Hard Engineering & Privacy Constraints
- **File Size Cap:** Every source and test file MUST stay `<= 250 LOC`. Split cleanly by single responsibility before approaching the cap.
- **Strict Offline & FOSS:** ZERO remote CDNs, ZERO Google Fonts, ZERO analytics/telemetry, ZERO proprietary SDKs (no GMS/Firebase/Crashlytics). The app must work 100% offline.
- **Strict i18n (`tr`, `en`, `de`):** ZERO hardcoded user-facing strings in UI components or screens. Every label, button, tooltip, error, and modal must come from localization files/resources.
- **Privacy & Git Hygiene:**
  - NEVER commit real WhatsApp chat exports, personal user names, real `.txt`/`.zip`/media samples, or raw reference files (`ref_app_icon.png`, `ref_app_icon2.png`). Always use synthetic, anonymized test fixtures.
  - Keep `.gitignore` covering `ref_app_icon.png`, `ref_app_icon2.png`, build outputs, local DBs, and OS/IDE noise.
- **Zero Cruft (YAGNI):** Delete temporary generator scripts, unused files, dead code, and obsolete hacks immediately before committing.

## 3. Platform-Specific Engineering Rules
- **Go Core (`core/`):**
  - Maintain `CGO_ENABLED=0` compatibility on Windows/Linux.
  - Preserve real-world WhatsApp parsing fidelity (1- & 2-digit dates, Android/iOS TR/EN/DE 12h/24h, `\u200e`/`\u200f`/`\ufeff` stripping, multiline blank lines, edited/deleted/view-once placeholders, attachment filename stripping keeping captions only, duplicate stickers).
  - Keep bulk import fast: in-memory participant/media maps, batched transactions, deferred secondary indexes and single-pass FTS5 population.
  - Never delete a user's external linked folder on `DeleteChat`—only delete directories inside app-managed `chats/`.
- **Desktop (`desktop/`):**
  - Desktop-first UX (`1024x600` default, `720x480` min). Do NOT add Android/WebView mobile hacks (`safe-area`, `popstate` back hacks).
  - Serve media via an ephemeral `127.0.0.1:0` loopback `net/http` server with a per-launch cryptographic random token wrapping `core/media.Handler` for native `206 Partial Content` seeking.
  - Default PC folder import to zero-copy linking (`copyMedia = false`).
  - Never render `<video>` tags inside Media Gallery grids (use lightweight video cards; mount `<video>` only in Lightbox and release on close/slide).
  - Support all 5 themes (`Liquid Glass`, `AMOLED Black`, `Obsidian Dark`, `WhatsApp Classic Dark`, `Clean Light`), explicit-apply custom accent color, Low-End Performance Mode, last-read position resume, and paginated search/gallery.
- **Android (`android/`):**
  - Native mobile navigation only (NO desktop sidebar): Chat List + Import home screen, separate Chat screen, native `BackHandler` stack (Modal/Lightbox -> Sheet -> Chat -> Chat List -> Exit Confirm Dialog).
  - Stream `content://` ZIP imports via `ContentResolver.openFileDescriptor` directly into `core` (avoid double disk copying).
  - Use Media3 (ExoPlayer) for video/audio (`.mp4`/`.opus`) and Coil for images/GIFs/animated `.webp` stickers; support pinch-to-zoom + horizontal swipe in fullscreen viewer.

## 4. Token Economy & Session Discipline
- **Start of Every Turn:** Read ONLY `RULES.md` and `PROJECT_STATE.md` (if present) before inspecting code.
- **State Tracking:** Maintain `PROJECT_STATE.md` in repo root (`<= 150` lines max) summarizing current architecture, completed phases, verified commands, and next steps. Update it before every push.
- **No Polling Loops:** NEVER burn turns polling slow package downloads (`go get`, `pnpm`, `gradle`) in repeated check/kill/retry loops. Run once with a clean timeout; if network/download stalls, stop and report concisely.
- **Minimal Diffs & Silent Tooling:** Avoid unnecessary rewrites, verbose logs, or commentary while coding.

## 5. Local Verification, Git & Handoff (Windows Host)
- **Host Environment:** Windows PowerShell with local `go`, `wails`, `pnpm.cmd`, `git`, and `gh.exe` available.
- **Mandatory Local Checks Before Push:**
  - `core/`: `go vet ./...` and `go test ./...`
  - `desktop/frontend/`: `pnpm.cmd typecheck` and `pnpm.cmd build`
  - `desktop/`: `go vet ./...` and `go test ./...`
  - `android/` (once created): Gradle lint/assemble check as specified by the phase.
- **Remote Push & CI Verification:**
  - Push to `https://github.com/mkkurisu/NekoParse` (`main`).
  - Watch `ci.yml` to green via `gh.exe run watch -R mkkurisu/NekoParse`.
  - When a prompt requests release/artifact verification, trigger `build.yml` via `gh.exe workflow run build.yml --repo mkkurisu/NekoParse --ref main` and watch all target jobs finish green. Fix any failures cleanly before reporting.
- **Final Output Language:** Always write the final turn summary to the user in **Turkish** (commit hash, CI/build URLs, verified results, and any caveats).