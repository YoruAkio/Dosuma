# Dosuma (Download Osu Map)

**Dosuma (Download Osu Map)** is a modern, lightweight, cross-platform desktop application designed to discover, preview, download, and auto-import beatmaps for **osu! stable** and **osu! lazer**.

Built with [MyGo](https://github.com/egoist/mygo), pure Go (`CGO_ENABLED=0`), React 19, and Tailwind CSS v4.

---

## Key Features

- **Cross-Platform Client Auto-Detection**:
  - **Windows**: Detects osu! stable (`%LOCALAPPDATA%\osu!`, registry `HKCU\Software\Classes\osu!`, `osu!.<user>.cfg` custom song paths) and osu! lazer (`%APPDATA%\osu`, `%LOCALAPPDATA%\osulazer`).
  - **Linux**: Detects osu! lazer (Flatpak `sh.ppy.osulazer`, native/AppImage `~/.local/share/osu`), plus Wine/Proton osu! stable installations.
  - **macOS**: Detects osu! lazer (`/Applications/osu!.app`, `~/Library/Application Support/osu/`).
- **`osu://` Protocol & Deep Linking**:
  - Handles `osu://s/<id>`, `osu://b/<id>`, and `osu://dl/<id>` protocol links directly from web browsers or community platforms.
  - Intercepts URIs and triggers instant background downloads with automated game import.
- **High-Speed Mirror Cascade (Zero Auth Required)**:
  - Downloads `.osz` archives without requiring an osu!supporter tag or session cookies.
  - Automatic failover cascade across **Nerinyan**, **Sayobot**, **Mino/Catboy**, and **BeatConnect**.
- **Optional osu! API v2 OAuth (Client ID & Secret)**:
  - Configure your own osu! OAuth2 credentials in Settings to sync user favorites, view play history, and access authoritative metadata.
- **Granular Beatmap Discovery & Audio Preview**:
  - Filter by Game Mode (Standard, Taiko, Catch, Mania), Status (Ranked, Loved, Qualified, All), Star Rating (0–10★+), BPM, Length, and map stats (AR, CS, OD, HP).
  - In-app 128kbps audio preview streaming before downloading.
  - **Video Toggle**: Choose between full `.osz` or "Mini / No Video" to save bandwidth and disk space.
- **Pure Go Core**:
  - Backend compiles with `CGO_ENABLED=0`, eliminating C toolchain requirements and ensuring minimal memory usage (< 60MB RAM).

---

## Documentation

Full architectural specifications, research notes, and engineering tasks can be found in the [`docs/`](file:///home/akio/code/tools/Dosuma/docs) directory:

- [docs/PRD.md](file:///home/akio/code/tools/Dosuma/docs/PRD.md) — Product Requirements Document (features, use cases, client matrix).
- [docs/ARCHITECTURE.md](file:///home/akio/code/tools/Dosuma/docs/ARCHITECTURE.md) — High-level architecture, Go services, IPC bridge, and data flows.
- [docs/RESEARCH.md](file:///home/akio/code/tools/Dosuma/docs/RESEARCH.md) — Deep-dive research on client paths, registry keys, realm storage, mirror APIs, and protocol handlers.
- [docs/TASKS.md](file:///home/akio/code/tools/Dosuma/docs/TASKS.md) — Implementation roadmap, epics, and acceptance criteria.

---

## Layout

```text
.
├── main.go                  # app setup, service bindings, window creation
├── glib_linux.go            # sets glib prgname on linux for webkitgtk storage
├── mygo.config.ts           # mygo cli config (devUrl, dist, bindings path)
├── docs/                    # PRD, ARCHITECTURE, RESEARCH, and TASKS documentation
├── internal/
│   ├── api/                 # bound go services and typed go-to-frontend events
│   ├── osu/                 # cross-platform osu! client detection, import, & protocol
│   ├── downloader/          # download manager, mirror cascade, and archive validator
│   ├── paths/               # cross-platform app data directory helpers
│   ├── settings/            # json settings load/save with sanitization
│   ├── system/              # os, arch, go version, and total ram info
│   └── fonts/               # host font discovery with static fallback
├── apps/
│   └── client/              # @dosuma/client (react 19, vite 8, store hooks, app shell)
├── packages/
│   └── ui/                  # @dosuma/ui (components, palettes, motion presets, tailwind tokens)
└── scripts/
    └── bump-version.ts      # keeps manifests, config, APP_VERSION, and changelog in sync
```

---

## Requirements

- [Bun](https://bun.sh) 1.2+
- [Go](https://go.dev) 1.27+
- WebKitGTK 2.16+ (Linux only)

---

## Getting Started

1. **Install dependencies and sync Go modules**:

   ```bash
   bun install
   go mod tidy
   ```

2. **Run full desktop app with hot reload**:

   ```bash
   bun run dev
   ```

3. **Or run Vite web frontend only (mock IPC fallback on `http://localhost:5173`)**:

   ```bash
   bun run dev:web
   ```

4. **Regenerate TypeScript bindings after modifying Go services**:
   ```bash
   bun run generate
   ```

---

## Checks, Tests, and Builds

```bash
# format code with oxfmt
bun run format

# lint with oxlint and typecheck all workspaces
bun run check

# build frontend bundle into apps/client/dist
bun run build:web

# build production desktop binary
bun run build

# run go tests without cgo
CGO_ENABLED=0 go test ./...
```

---

## Acknowledgments & Credits

Dosuma draws architectural inspiration, mirror integration methods, and format research from several remarkable open-source projects and community services:

- **[ppy/osu](https://github.com/ppy/osu)**: The official rhythm game client and codebase (osu! and osu! lazer). We reference lazer's single-instance IPC, protocol routing, and file import pipeline.
- **[DevilLord41/Osu-Beatmap-Downloader](https://github.com/DevilLord41/Osu-Beatmap-Downloader)**: Fast native desktop beatmap downloader demonstrating direct client mirror patterns.
- **[nzbasic/batch-beatmap-downloader](https://github.com/nzbasic/batch-beatmap-downloader)**: Pioneering batch downloader that established standards for metric-based beatmap filtering (BPM, stars, drain time).
- **[oHaruki/beatmap-downloader](https://github.com/oHaruki/beatmap-downloader)**: Key reference for resilient multi-mirror fallback cascades across Nerinyan and Catboy.
- **[uwuclxdy/osu-collect](https://github.com/uwuclxdy/osu-collect)**: Exemplary Go-based concurrent beatmap downloading and mirror failover mechanics.
- **[Nerinyan](https://nerinyan.moe/)**: Community beatmap search and CDN download mirror API.
- **[Sayobot](https://api.sayobot.cn/)**: Long-standing high-speed CDN beatmap mirror offering full and mini downloads.
- **[Catboy / Mino](https://catboy.best/)**: High-performance osu! v2 API-compatible public mirror.
- **[BeatConnect](https://beatconnect.io/)**: Community beatmap repository and download service.
- **[MyGo](https://github.com/egoist/mygo)**: Pure Go desktop application framework.
