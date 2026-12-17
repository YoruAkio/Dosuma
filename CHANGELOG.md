# Changelog

All notable changes to Dosuma will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.5.1] - 2026-12-17

### Added

- Added a **Clear Downloads Folder** action in General settings to delete `.osz` and inactive `.tmp` files from disk while preserving queue history and active transfers.

### Changed

- Redesigned Downloads into a responsive card grid with title-cased dot status badges and icon-only action buttons (Cancel, Import to osu!, Retry).
- Kept Discover mounted across tab switches and upgraded its search cache to an app-scoped 50-entry LRU cache with a 10-minute TTL.

### Fixed

- Added `b.ppy.sh/thumb/<id>l.jpg` cover fallback and deep-link fallback so URL downloads and legacy/graveyard beatmaps render thumbnails.
- Hardened download queue persistence across restarts with synced writes, `.tmp` fallback recovery, `Flush()` on close, and deterministic newest-first ordering.

## [0.5.0] - 2026-12-16

### Changed

- Migrated the entire desktop UI from the React/Vite/Tailwind web app to MyGo native UI (`ui`/`style`) in pure Go, removing Bun/Node and web build tooling.
- Replaced `mygo.config.ts` with native `mygo.json`; app lifecycle now uses MyGo single-instance locking, `osu` URL scheme registration, `OnOpenURL` deep links, native custom titlebars, and embedded icon resources.
- Ported all themes, icons, discovery/filter/search caching, hover difficulty preview, downloads management, settings tabs, font picker, and MP3 audio preview to native UI.
- Redesigned the native UI with a borderless look: flat cards and controls, hidden card interactions except the hover-revealed download button, and a cleaner settings layout.
- Updated release workflow to build native installers with `go tool mygo build`.
- Replaced the app icon with the new Dosuma logo and optimized PNG assets; centered the sidebar logo when the settings rail is collapsed.

### Fixed

- Kept the dedicated Windows `osu://` protocol registration and Default Apps shortcut in the native settings view.
- Audio previews now decode Ogg Vorbis streams, which osu! preview endpoints serve behind `.mp3` URLs.
- Max concurrent downloads setting now applies immediately during active downloads.
- No-video downloads skip mirrors that cannot honor the preference.
- Search totals/hasMore handling now reads mirror totals and continues paging through filtered-empty results.
- Download queue persists across restarts, resumes partial files with Range requests, cleans up cancel handles, and uses idle/per-phase timeouts.

## [0.4.1] - 2026-12-07

### Fixed

- Registered Dosuma properly as a Windows `osu://` protocol handler (`RegisteredApplications`, `Capabilities\URLAssociations`, dedicated `Dosuma.Uri.osu` ProgID, and `SHChangeNotify`) so it appears in Windows' app picker and Default Apps alongside `osu!` and `osu!(lazer)`.
- Fixed false-positive protocol registration detection on Windows when `osu!` or `osu!(lazer)` is installed, preserved shared `HKCU\Software\Classes\osu` keys on unregister, and prevented duplicate cold-start URI triggers.
- Persisted `registerProtocol` preferences on toggle and added a **Default Apps** shortcut in Settings when Windows `UserChoice` is assigned to another app.

## [0.4.0] - 2026-12-07

### Added

- Custom integrated titlebar with minimize, maximize/restore, and close controls on Windows and macOS (`TitleBarHidden` + `HideWindowButtons`).
- Infinite scroll auto-fetch in Discovery that loads the next page of beatmaps as you scroll down, with deduplication and preserved scroll position.

### Fixed

- Prevented flashing Windows Command Prompt windows during startup and client detection by hiding console windows on background `reg` and `tasklist` calls and skipping `fc-list` on Windows.

## [0.3.1] - 2026-11-29

### Changed

- Simplify settings update ui

## [0.3.0] - 2026-11-29

### Added

- Signed OTA update support powered by `mygo/plugins/updater` with `UpdateService` (`CheckForUpdates`, `AvailableVersion`, `AutomaticChecks`, `SetAutomaticChecks`) and generated TypeScript bindings.
- **Updates** card in General settings with a **Check for Updates** button.
- Ed25519 update configuration in `mygo.config.ts` and GitHub Actions release workflow (`.github/workflows/release.yml`) for macOS, Windows, and Linux artifacts.

## [0.2.0] - 2026-11-29

### Added

- Advanced beatmap discovery filters: sort, genre, language, explicit content, status, video, storyboard, spotlight, featured artists, and AR/CS/OD/HP/length ranges.
- Client-side Catboy mirror filtering, search result caching, and Go filter tests (`internal/api/beatmaps_test.go`).
- `Switch` UI component in `packages/ui`.

### Changed

- Switched beatmap covers to list images, stabilized downloading IDs and theme variables, and replaced `useAppRuntime` with `isMyGo` in `App.tsx`.

## [0.1.1] - 2026-11-19

### Changed

- Virtualized the Discovery beatmap grid (`useVirtualGrid`) with reduced overscan (2 rows).
- Refined beatmap card height, spacing, typography, and difficulty drawer placement below cards.
- Debounced discovery searches by 250ms, memoized download/URI/import/retry/OAuth callbacks, lifted difficulty drawer state to avoid sibling reflow, and added metadata fallbacks (`bpm`, `favourites`, `playCount`, `date`).

## [0.1.0] - 2026-11-18

### Added

- Initial monorepo template structure with Go backend (`internal/`), React client (`apps/client`), and shared UI library (`packages/ui`).
