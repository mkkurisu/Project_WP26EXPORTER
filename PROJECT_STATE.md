# NekoParse — Project State

## Overview
- **App:** `NekoParse` (`io.github.mkkurisu.nekoparse`)
- **License:** `GPL-3.0-or-later` (`LICENSE`)
- **Phase 1 Status:** Complete (clean-slate bootstrap, `core/` retargeting, dual-icon pipeline, Wails v2 desktop app, CI & multi-platform packaging workflows)

## Architecture
- `core/` (`github.com/mkkurisu/NekoParse/core`): Pure-Go SQLite (`modernc.org/sqlite`) + FTS5, streaming WhatsApp parser, batched bulk importer, paginated/search/gallery queries, HTTP Range media handler, and `gomobile` JSON bridge.
- `desktop/` (`github.com/mkkurisu/NekoParse/desktop`): Wails v2 backend (`1024x600`, `720x480` min) with ephemeral `127.0.0.1:0` tokenized Range media server and zero-copy folder linking (`copyMedia = false`).
- `desktop/frontend/`: React 19 + strict TypeScript + Vite (`pnpm`) offline UI with 5 themes, explicit-apply custom accent color, Low-End Performance Mode, `tr`/`en`/`de` i18n, configurable pagination (`50`–`500`), last-read resume, FTS5 search, date jump, starred messages, 6-tab media gallery (no `<video>` in grid), and zoomable Lightbox.
- `assets/icons/` & `fastlane/`: Production icons (`nekoparse-app-*`, `nekoparse-brand-*`, `icon.ico`) and F-Droid/Play Store metadata (`en-US`, `tr-TR`, `de-DE`).
- `.github/workflows/`: `ci.yml` (`go-core-test`, `frontend`, `go-desktop-test`) and `build.yml` (`build-linux`: raw binary, `.tar.gz`, `.deb`, `.AppImage`; `build-windows`: NSIS installer + portable `.exe`; `release` on `v*` tags).

## Local Verification (Phase 1)
- `core/`: `go vet ./...` & `go test ./...` — passing
- `desktop/frontend/`: `pnpm.cmd typecheck` & `pnpm.cmd build` — passing
- `desktop/`: `go vet ./...` & `go test ./...` — passing
- All source/test/style files `<= 250` LOC; `ref_app_icon.png` and `ref_app_icon2.png` untracked/ignored.

## Next Step (Phase 2)
- Build `android/` native Kotlin + Jetpack Compose + `gomobile` `.aar` + Media3 (ExoPlayer) + Coil (`io.github.mkkurisu.nekoparse`) without WebView.
