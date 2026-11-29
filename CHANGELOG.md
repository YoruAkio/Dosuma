# Changelog

All notable changes to Dosuma will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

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
