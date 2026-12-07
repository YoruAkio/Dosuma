# Changelog

All notable changes to Dosuma will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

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
