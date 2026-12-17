<div align="center">

<img src="resources/icon-512.png" alt="Dosuma logo" width="128" />

# Dosuma

<strong>Discover, preview, download, and auto-import beatmaps for <em>osu! stable</em> and <em>osu! lazer</em>.</strong>

  <p>
    <a href="https://github.com/YoruAkio/Dosuma/releases/latest">
      <img src="https://img.shields.io/github/v/release/YoruAkio/Dosuma?color=3b82f6&logo=github&label=Release" alt="Latest Release" />
    </a>
    <a href="https://github.com/YoruAkio/Dosuma/actions/workflows/release.yml">
      <img src="https://github.com/YoruAkio/Dosuma/actions/workflows/release.yml/badge.svg" alt="Release CI" />
    </a>
    <a href="https://github.com/YoruAkio/Dosuma/blob/main/LICENSE">
      <img src="https://img.shields.io/github/license/YoruAkio/Dosuma?color=10b981" alt="License" />
    </a>
  </p>

  <p>
    <a href="#installation">Installation</a> •
    <a href="#key-features">Key Features</a> •
    <a href="#screenshots">Screenshots</a> •
    <a href="#development">Development</a> •
    <a href="#acknowledgments--credits">Credits</a>
  </p>

</div>

---

## Screenshots

<table>
  <tr>
    <td align="center"><strong>Discover</strong></td>
    <td align="center"><strong>Downloads</strong></td>
  </tr>
  <tr>
    <td><img src="assets/discover.jpg" alt="Dosuma Discover page" width="100%" /></td>
    <td><img src="assets/downloads.jpg" alt="Dosuma Downloads page" width="100%" /></td>
  </tr>
  <tr>
    <td align="center"><strong>Settings (General)</strong></td>
    <td align="center"><strong>Settings (osu! Clients &amp; Protocol)</strong></td>
  </tr>
  <tr>
    <td><img src="assets/settings-general.png" alt="Dosuma Settings General tab" width="100%" /></td>
    <td><img src="assets/settings-osu.png" alt="Dosuma Settings osu! Clients &amp; Protocol tab" width="100%" /></td>
  </tr>
  <tr>
    <td align="center"><strong>Settings (Appearance, dark)</strong></td>
    <td align="center"><strong>Settings (Appearance, light)</strong></td>
  </tr>
  <tr>
    <td><img src="assets/settings-appearance-dark.png" alt="Dosuma Settings Appearance dark theme" width="100%" /></td>
    <td><img src="assets/settings-appearance-light.png" alt="Dosuma Settings Appearance light theme" width="100%" /></td>
  </tr>
</table>

---

## Installation

### Linux

```bash
curl -fsSL https://github.com/YoruAkio/Dosuma/releases/latest/download/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://github.com/YoruAkio/Dosuma/releases/latest/download/install.ps1 | iex
```

### macOS

Download the `.dmg` manually from the [latest release](https://github.com/YoruAkio/Dosuma/releases/latest) and drag **Dosuma** into your Applications folder.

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
  - Automatic failover cascade across **osu.direct**, **Nerinyan**, **Sayobot**, **BeatConnect**, and **Mino/Catboy**.
- **Granular Beatmap Discovery & Audio Preview**:
  - Filter by Game Mode (Standard, Taiko, Catch, Mania), Status (Ranked, Loved, Qualified, All), Star Rating (0–10★+), BPM, Length, and map stats (AR, CS, OD, HP).
  - In-app 128kbps audio preview streaming before downloading.
  - **Video Toggle**: Choose between full `.osz` or "Mini / No Video" to save bandwidth and disk space.
- **Pure Go Core**:
  - Backend compiles with `CGO_ENABLED=0`, eliminating C toolchain requirements and ensuring minimal memory usage (< 60MB RAM).

---

## Development

Built with [MyGo](https://github.com/egoist/mygo) native UI (`ui` and `style` packages), pure Go (`CGO_ENABLED=0`). No Bun, Node, or web runtime is required.

### Requirements

- [Go](https://go.dev) 1.27.3+
- MyGo CLI is pinned as a Go tool in `go.mod` (`go tool mygo`)

### Getting Started

```bash
# sync Go modules
go mod tidy

# run the desktop app in development
go tool mygo dev

# vet native UI constraints
go tool mygo vet .

# run tests without cgo
CGO_ENABLED=0 go test ./...

# race tests (the race detector needs cgo)
CGO_ENABLED=1 go test -race ./...

# build production installers
go tool mygo build
```

### Layout

- `main.go` / `mygo.json`: app lifecycle, single-instance lock, deep-link routing, updates, and native configuration.
- `internal/app/`: native UI shell, themes, icons, discovery, downloads, settings, and audio preview.
- `internal/api/`: beatmap mirror search, filtering, and metadata.
- `internal/downloader/`: persistent concurrent queue, mirror failover, durable archive validation, and `Range` resume.
- `internal/osu/`: client detection, `.osz` import, and `osu://` URI parsing.
- `internal/settings/`: persisted JSON preferences.
- `internal/paths/`: cross-platform app data directories.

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
