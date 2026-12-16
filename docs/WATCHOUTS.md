# Watch-outs

Known issues and rough edges found during the 2026-12-16 project review of v0.4.0.
This is a working list for later fixes, not a release blocker list. Go tests, lint,
typecheck, and the web build all passed at the time of writing.

Priority is relative: **medium** means user-visible behavior or maintenance cost,
**low** means cleanup or documentation.

| #   | Item                                               | Priority |
| --- | -------------------------------------------------- | -------- |
| 1   | Max concurrency setting only applies after restart | medium   |
| 2   | `noVideo` ignored by two download mirrors          | medium   |
| 3   | Search totals and `hasMore` are approximate        | medium   |
| 4   | Documentation drift (`docs/`, README anchor)       | low      |
| 5   | Starter-template leftovers still running           | low      |
| 6   | Search logic duplicated in the frontend            | medium   |
| 7   | Download manager is memory-only                    | medium   |
| 8   | Oversized UI files                                 | low      |
| 9   | Stale local build artifacts                        | low      |

## 1. Max concurrency setting only applies after restart

**Where:** `internal/api/services.go:29-35`, `packages/ui/src/components/SettingsPage.tsx`

`InitServices` builds the download manager once from the settings loaded at launch.
`SettingsService.SaveSettings` only writes the JSON; nothing rebuilds the manager or
its semaphore. Changing "Max Concurrent Downloads" in the UI takes effect on the next
launch, which the settings copy does not say.

**Fix direction:** either recreate the manager on save, or add a dynamic
`SetMaxConcurrent` that swaps the semaphore and drains in-flight slots safely.

## 2. `noVideo` ignored by two download mirrors

**Where:** `internal/downloader/mirrors.go:17-22`, `internal/downloader/mirrors.go:41-46`

The osu.direct and BeatConnect URL builders ignore the `noVideo` argument and return
the same URL either way. The cascade starts with osu.direct, so selecting "No Video"
can still download a set that includes the video.

**Fix direction:** verify whether each endpoint supports a no-video parameter and pass
it; otherwise skip or demote those mirrors when `noVideo` is set.

## 3. Search totals and `hasMore` are approximate

**Where:** `internal/api/beatmaps.go:617-619`, `internal/api/beatmaps.go:670-672`,
`apps/client/src/store.ts:561`

`Total` is the number of sets left after client-side filtering, not the mirror total.
`HasMore` is computed from the raw page length before filtering, so aggressive filters
can yield short or empty pages while `hasMore` is still true. Infinite scroll can stop
early or stall on blank pages.

**Fix direction:** return the mirror's real total when available, and derive `hasMore`
from the unfiltered page size while letting the UI continue paging. Prefer mirror-side
filtering where supported.

## 4. Documentation drift (`docs/`, README anchor)

**Where:** `AGENTS.md:52`, `README.md:22`

`AGENTS.md` references `docs/PRD.md`, `ARCHITECTURE.md`, `RESEARCH.md`, and `TASKS.md`;
none existed before this file. The README table of contents links to `#documentation`,
but there is no "Documentation" section.

**Fix direction:** write those docs or drop the references, and add a `docs/README.md`
index now that the folder exists.

## 5. Starter-template leftovers still running

**Where:** `main.go:90-98`, `internal/api/services.go:59-66`,
`apps/client/src/store.ts:145`, `packages/ui/src/index.ts:11-12`

`main.go` emits a `Tick` event every second forever, and the only consumer
(`useAppRuntime`) is never mounted. `HomePage`, `ComponentsPage`, and `AppService.Greet`
are exported but unused by the app shell.

**Fix direction:** remove the ticker, event, unused pages, and `Greet`, or keep one
example behind a dev-only flag.

## 6. Search logic duplicated in the frontend

**Where:** `apps/client/src/store.ts:308-387`, `apps/client/src/store.ts:528-566`

The browser dev path (`dev:web`) reimplements Catboy mapping, filtering, sorting, and
caching in TypeScript, parallel to the Go implementation. The two can drift in behavior
without any test catching it.

**Fix direction:** share fixture-based tests for both paths, or point `dev:web` at a
small local Go proxy. At minimum, document the known differences.

## 7. Download manager is memory-only

**Where:** `internal/downloader/manager.go:31-53`, `internal/downloader/manager.go:108-135`

The queue and cancel handles live only in memory, so restarts lose progress and there is
no resume. Cancel funcs are retained until `ClearCompleted`. The HTTP client uses a
single 5-minute total timeout, which can abort large video sets on slow connections.

**Fix direction:** persist queue metadata, delete cancel funcs when a worker finishes,
use an idle/read timeout instead of a total timeout, and support `Range` resume.

## 8. Oversized UI files

**Where:** `packages/ui/src/components/DiscoveryPage.tsx` (1,516 lines),
`apps/client/src/store.ts` (862 lines)

Discovery mixes filter state, cards, previews, and infinite scroll in one component.
The store holds all app hooks and the mock search path. Both are hard to review and test.

**Fix direction:** split the filter panel, card list, and scroll logic into separate
components/hooks. Move app-specific pages out of `packages/ui` if they stay app-only.

## 9. Stale local build artifacts

**Where:** `build/linux-amd64/` (0.3.0 packages) while `package.json` is 0.4.0

The folder is gitignored, so this does not affect the repo, but local testing and manual
installs can pick up old artifacts.

**Fix direction:** rerun `bun run build` before testing installers; no source change
needed.
