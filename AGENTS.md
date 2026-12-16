# AGENTS.md

Repository reference for **Dosuma (Download Osu Map)**, a cross-platform desktop beatmap downloader and manager built with MyGo native UI and pure Go (`CGO_ENABLED=0`).

## Stack

- Desktop framework: MyGo `v1.0.0-beta.13` native UI (`github.com/egoist/mygo/ui`, `style`, `audio`, `plugins/updater`)
- Backend: Go 1.27+ (`dosuma` module) under `main.go` and `internal/`
- Tooling: Go tool directive (`go tool mygo`); no Node, Bun, or web runtime
- UI state: MyGo retained/signal-driven views (`ui.Signal`, `ui.Memo`, `ui.Watch`, bindings)

## Commands

```bash
# sync go module dependencies
go mod tidy

# run desktop app in development
go tool mygo dev

# vet native UI constraints (untracked reads, static effects, etc.)
go tool mygo vet .

# run go unit tests without cgo
CGO_ENABLED=0 go test ./...

# run race tests (the race detector needs cgo)
CGO_ENABLED=1 go test -race ./...

# build production desktop binaries/installers
go tool mygo build
```

## Layout

- `main.go`: entry point, `//go:embed resources/icon.png`, single-instance lock, `OnOpenURL` deep links, updater plugin, window creation, and app wiring.
- `mygo.json`: native MyGo config (name, identifier, version, icon, `urlSchemes`, updater keys, `linux.webview: false`).
- `docs/`: project documentation (`README.md` index, `PRD.md`, `ARCHITECTURE.md`, `RESEARCH.md`, `TASKS.md`, `WATCHOUTS.md`).
- `internal/app/`: native UI package:
  - `app.go`: `App` model, signals, settings persistence, download actions, deep links, hooks.
  - `theme.go`: six light/dark palettes ported to `ui.Theme`.
  - `icons.go`: `ui.SVG` icon set (interface icons plus osu! mode icons).
  - `preview.go`: HTTP preview fetch + `audio.OpenStream` player.
  - `shell.go`: root layout, sidebar rail, custom titlebar/header, page switching.
  - `discover.go`: search/filter state, caching/debounce, beatmap grid, difficulty preview.
  - `downloads.go`: downloads tabs, progress rows, cancel/retry/import/clear.
  - `settings.go`: General, osu! Clients & Protocol, Appearance tabs.
- `internal/api/`: beatmap mirror search, filtering, metadata, and `ResolveBeatmapID`.
- `internal/downloader/`: persistent concurrent queue, slot management, mirror cascade, archive validation, `Range` resume.
- `internal/osu/`: client detection, `.osz` import, `osu://` URI parsing, and OS protocol registration.
- `internal/paths/`: cross-platform app data directory helpers (`AppDirName = "Dosuma"`).
- `internal/settings/`: JSON preferences load/save with clamping and safe defaults.
- `resources/icon.png`: canonical app icon (embedded at build time and used by MyGo packaging).
- `resources/icon-512.png`: optimized 512px logo for the README and other non-packaged uses.

## Conventions

- Keep Go code pure Go (`CGO_ENABLED=0`) so cross-platform builds stay simple and require no C toolchains.
- Views run once: capture state in signals/memos; write signals only in handlers and `Watch` apply, never in view bodies or `Effect`. Use bindings (`func() T`, signals, memos) instead of untracked reads or `Peek` in views.
- Prefer `ui.DynamicOn` keyed by nav/tab enums over broad `ui.Dynamic`; keep `Element.Hidden` for panels whose state should persist.
- Theme colors use `s.Palette` tokens resolved by `ui.Theme`; custom sidebar colors come from `app.palette()` through `s.Dynamic`.
- Maintain strict sanitization for external input (`osu://` URIs, downloaded filenames).
- Run `go tool mygo vet .`, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=1 go test -race ./...`, and `go tool mygo build` after changes.
