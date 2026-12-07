import { useEffect, useMemo, useState, useCallback, type CSSProperties } from "react";
import { AnimatePresence, MotionConfig, motion } from "motion/react";
import { currentWindow, isMyGo, runtime } from "mygo-runtime";
import {
  APP_VERSION,
  AppHeader,
  DEFAULT_ZOOM,
  DiscoveryPage,
  DownloadsPage,
  MAX_ZOOM,
  MIN_ZOOM,
  NAV,
  RAIL_OPEN_WIDTH,
  RAIL_WIDTH,
  RailIcons,
  RailLogo,
  SettingsPage,
  SettingsRailNav,
  Toaster,
  fade,
  fontFamily,
  pageFade,
  rail,
  railLabel,
  resolveTheme,
  toast,
  type Appearance,
  type BeatmapsetItem,
  type DownloadItemView,
  type SettingsTab,
  type ThemeId,
} from "@mygo/ui";
import {
  useAudioPreview,
  useBeatmapDiscovery,
  useDownloads,
  useOsuClients,
  useProtocol,
  useSettings,
} from "./store";
import { BeatmapService, ProtocolService, UpdateService, events } from "./mygo";

const APP_NAME = "Dosuma";
const SETTINGS_PAGE_INDEX = NAV.findIndex((item) => item.id === "settings");
const EMPTY_DOWNLOADING_IDS = new Set<number>();

export default function App() {
  const { settings, fonts, update, reset } = useSettings();
  const desktop = isMyGo();

  const [page, setPage] = useState(0);
  const [settingsTab, setSettingsTab] = useState<SettingsTab>("general");
  const [isMaximized, setIsMaximized] = useState(false);

  const customTitleBar = useMemo(() => {
    if (!desktop) return false;
    try {
      const platform = runtime().platform;
      return platform === "win32" || platform === "darwin";
    } catch {
      return false;
    }
  }, [desktop]);

  useEffect(() => {
    if (!customTitleBar) return;
    const syncMaximized = () => {
      void currentWindow
        .isMaximized()
        .then(setIsMaximized)
        .catch(() => {});
    };
    syncMaximized();
    window.addEventListener("resize", syncMaximized);
    return () => window.removeEventListener("resize", syncMaximized);
  }, [customTitleBar]);

  const { clients, refresh: refreshClients } = useOsuClients();
  const {
    registered: protocolRegistered,
    isDefault: protocolIsDefault,
    toggle: toggleProtocol,
    openDefaultApps,
  } = useProtocol();
  const {
    beatmaps,
    loading: searchLoading,
    loadingMore,
    hasMore,
    filter,
    updateFilter,
    search,
    loadMore,
  } = useBeatmapDiscovery(settings.defaultNoVideo);

  const { downloads, startDownload, cancelDownload, clearCompleted, importDownloadedMap } =
    useDownloads();

  const { playingSetId, togglePlay } = useAudioPreview();

  const downloadingIdsKey = useMemo(
    () =>
      downloads
        .filter((d) => d.status === "downloading" || d.status === "pending")
        .map((d) => d.setId)
        .sort((a, b) => a - b)
        .join(","),
    [downloads],
  );

  const downloadingSetIds = useMemo(() => {
    if (!downloadingIdsKey) return EMPTY_DOWNLOADING_IDS;
    return new Set(downloadingIdsKey.split(",").map(Number));
  }, [downloadingIdsKey]);

  const theme = resolveTheme(
    settings.appearance === "dark" ? settings.darkTheme : settings.lightTheme,
    settings.appearance,
  );
  const isRailOpen = page === SETTINGS_PAGE_INDEX;
  const activeNav = NAV[page] ?? NAV[0];

  // Intercept incoming osu:// protocol links
  useEffect(() => {
    if (!desktop) return;

    const handleDeepLink = async (uri: string) => {
      if (!uri) return;
      toast.info(`Opening deep link: ${uri}`);
      try {
        const parsed = await ProtocolService.parseURI(uri);
        let targetSetId = parsed.id;
        if (parsed.kind === "b") {
          toast.info(`Resolving difficulty ${parsed.id}...`);
          try {
            targetSetId = await BeatmapService.resolveBeatmap(parsed.id);
          } catch (e) {
            console.warn("Could not resolve difficulty to set ID:", e);
          }
        }

        let setItem: BeatmapsetItem;
        try {
          setItem = await BeatmapService.getBeatmapset(targetSetId);
        } catch {
          setItem = {
            id: targetSetId,
            title: `Beatmapset #${targetSetId}`,
            artist: "osu! Beatmap",
            creator: "osu!",
            status: "ranked",
            bpm: 180,
            coverUrl: `https://assets.ppy.sh/beatmaps/${targetSetId}/covers/list.jpg`,
            previewUrl: `https://b.ppy.sh/preview/${targetSetId}.mp3`,
            hasVideo: false,
            difficulties: [],
          };
        }

        await startDownload(setItem, settings.defaultNoVideo);
        toast.success(`Queued download for ${setItem.title}`);
        setPage(1);
      } catch (err: any) {
        toast.error(`Deep link failed: ${err?.message || err}`);
      }
    };

    // Check cold-start pending URI
    ProtocolService.consumePendingURI()
      .then(async (uri) => {
        if (uri) await handleDeepLink(uri);
      })
      .catch(() => {});

    const unlisten = events.protocolTriggered.on(async (uri) => {
      await handleDeepLink(uri);
    });
    return () => unlisten();
  }, [desktop, settings.defaultNoVideo, startDownload]);

  // keyboard shortcuts for ui scaling
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const modifier = e.metaKey || e.ctrlKey;
      if (!modifier) return;

      const isZoomIn =
        (e.shiftKey && (e.key === "+" || e.key === "=" || e.code === "Equal")) ||
        e.key === "+" ||
        e.code === "NumpadAdd";
      const isZoomOut =
        (e.shiftKey && (e.key === "_" || e.key === "-" || e.code === "Minus")) ||
        e.key === "-" ||
        e.code === "NumpadSubtract";
      const isZoomReset = e.key === "0" || e.code === "Numpad0";

      if (isZoomIn) {
        e.preventDefault();
        update({ zoom: Math.min(MAX_ZOOM, settings.zoom + 5) });
      } else if (isZoomOut) {
        e.preventDefault();
        update({ zoom: Math.max(MIN_ZOOM, settings.zoom - 5) });
      } else if (isZoomReset) {
        e.preventDefault();
        update({ zoom: DEFAULT_ZOOM });
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [settings.zoom, update]);

  // apply ui scale to root element
  useEffect(() => {
    document.documentElement.style.zoom = `${settings.zoom}%`;
  }, [settings.zoom]);

  // sync active theme tokens to documentElement so tailwind utilities and portals match
  useEffect(() => {
    const root = document.documentElement;
    root.dataset.appearance = settings.appearance;
    root.classList.toggle("dark", settings.appearance === "dark");

    for (const [key, value] of Object.entries(theme)) {
      const kebab = key.replace(/([A-Z])/g, "-$1").toLowerCase();
      root.style.setProperty(`--${kebab}`, value);
      root.style.setProperty(`--color-${kebab}`, value);
    }
  }, [theme, settings.appearance]);

  const themeVars = useMemo(
    () =>
      Object.fromEntries(
        Object.entries(theme).flatMap(([key, value]) => {
          const kebab = key.replace(/([A-Z])/g, "-$1").toLowerCase();
          return [
            [`--${kebab}`, value],
            [`--color-${kebab}`, value],
          ];
        }),
      ),
    [theme],
  );

  const handleDownload = useCallback(
    async (set: BeatmapsetItem, noVideo: boolean) => {
      try {
        await startDownload(set, noVideo);
        toast.success(`Queued ${set.title}`);
      } catch (err: any) {
        toast.error(`Download failed: ${err?.message || err}`);
      }
    },
    [startDownload],
  );

  const handleDirectURI = useCallback(
    async (raw: string) => {
      try {
        const parsed = await ProtocolService.parseURI(raw);
        if (parsed.kind === "s") {
          toast.info(`Fetching beatmapset ${parsed.id}...`);
          const set = await BeatmapService.getBeatmapset(parsed.id);
          await startDownload(set, settings.defaultNoVideo);
          toast.success(`Queued ${set.title}`);
          setPage(1); // navigate to Downloads
        } else if (parsed.kind === "b") {
          toast.info(`Resolving difficulty ${parsed.id} to parent set...`);
          const parentSetId = await BeatmapService.resolveBeatmap(parsed.id);
          const set = await BeatmapService.getBeatmapset(parentSetId);
          await startDownload(set, settings.defaultNoVideo);
          toast.success(`Queued ${set.title}`);
          setPage(1);
        }
      } catch (err: any) {
        toast.error(`Could not parse link or ID: ${err?.message || err}`);
      }
    },
    [settings.defaultNoVideo, startDownload],
  );

  const handleImport = useCallback(
    async (setId: number) => {
      try {
        const ok = await importDownloadedMap(setId);
        if (ok) {
          toast.success("Beatmap successfully imported into osu!");
        } else {
          toast.error("Import failed. Make sure osu! is installed or configured.");
        }
      } catch (err: any) {
        toast.error(`Import failed: ${err?.message || err}`);
      }
    },
    [importDownloadedMap],
  );

  const handleRetry = useCallback(
    async (item: DownloadItemView) => {
      try {
        await startDownload(
          {
            id: item.setId,
            title: item.title,
            artist: item.artist,
            creator: item.creator,
            coverUrl: item.coverUrl,
            hasVideo: !item.noVideo,
            bpm: 0,
            previewUrl: "",
            status: "",
            difficulties: [],
          },
          item.noVideo,
        );
        toast.info(`Retrying download for ${item.title}`);
      } catch (err: any) {
        toast.error(`Retry error: ${err?.message || err}`);
      }
    },
    [startDownload],
  );

  const handleToggleProtocol = useCallback(
    async (enable: boolean) => {
      try {
        await toggleProtocol(enable);
        update({ registerProtocol: enable });
        toast.success(
          enable
            ? "Registered Dosuma as an osu:// protocol handler"
            : "Unregistered Dosuma from osu:// protocol links",
        );
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err);
        toast.error(`Protocol update failed: ${msg}`);
      }
    },
    [toggleProtocol, update],
  );

  const handleOpenDefaultApps = useCallback(() => {
    void openDefaultApps().catch((err: unknown) => {
      const msg = err instanceof Error ? err.message : String(err);
      toast.error(`Could not open Default Apps: ${msg}`);
    });
  }, [openDefaultApps]);

  const handleTestOAuth = useCallback(async (clientId: string, clientSecret: string) => {
    return BeatmapService.testOsuOAuth(clientId, clientSecret);
  }, []);

  const handleCheckForUpdates = useCallback(() => {
    if (!desktop) {
      toast.info("Update checks are only available in the desktop app.");
      return;
    }
    void UpdateService.checkForUpdates().catch((err: unknown) => {
      const msg = err instanceof Error ? err.message : String(err);
      toast.error(`Update check failed: ${msg}`);
    });
  }, [desktop]);

  const handleMinimizeWindow = useCallback(() => {
    if (!customTitleBar) return;
    void currentWindow.minimize().catch(() => {});
  }, [customTitleBar]);

  const handleToggleMaximizeWindow = useCallback(() => {
    if (!customTitleBar) return;
    void currentWindow
      .toggleMaximize()
      .then(() => currentWindow.isMaximized())
      .then(setIsMaximized)
      .catch(() => {});
  }, [customTitleBar]);

  const handleCloseWindow = useCallback(() => {
    if (!customTitleBar) return;
    void currentWindow.close().catch(() => {});
  }, [customTitleBar]);

  return (
    <MotionConfig reducedMotion="user">
      <div
        className="relative flex h-full overflow-hidden select-none"
        style={
          {
            ...themeVars,
            fontFamily: fontFamily(settings.font),
            color: theme.foreground,
            background: theme.background,
          } as CSSProperties
        }
      >
        <motion.nav
          className="relative z-30 shrink-0 flex flex-col items-center gap-2 px-2.5 pt-3.5 pb-3"
          animate={{ width: isRailOpen ? RAIL_OPEN_WIDTH : RAIL_WIDTH }}
          transition={rail}
          style={{ background: theme.sidebar }}
        >
          <div
            className="flex items-center gap-3 w-full h-[30px] pl-[10px]"
            style={customTitleBar ? ({ "--app-region": "drag" } as CSSProperties) : undefined}
          >
            <RailLogo src="/icon.png" alt={APP_NAME} theme={theme} />
            <AnimatePresence>
              {isRailOpen && (
                <motion.div
                  key="wordmark"
                  className="inline-flex items-baseline gap-1.5 whitespace-nowrap"
                  initial={{ opacity: 0, x: -6 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: -6 }}
                  transition={railLabel}
                >
                  <span
                    className="text-[0.95rem] font-bold whitespace-nowrap"
                    style={{ color: theme.sidebarForeground }}
                  >
                    {APP_NAME}
                  </span>
                  <span
                    className="text-[0.72rem] font-normal opacity-80 whitespace-nowrap"
                    style={{ color: theme.mutedForeground }}
                  >
                    v{APP_VERSION}
                  </span>
                </motion.div>
              )}
            </AnimatePresence>
          </div>

          <AnimatePresence mode="wait" initial={false}>
            {isRailOpen ? (
              <motion.div
                key="settings-rail"
                {...pageFade}
                transition={fade}
                className="flex flex-1 flex-col w-full min-h-0"
              >
                <SettingsRailNav
                  activeTab={settingsTab}
                  onSelectTab={setSettingsTab}
                  theme={theme}
                  onBack={() => setPage(0)}
                />
              </motion.div>
            ) : (
              <motion.div
                key="icons"
                {...pageFade}
                transition={fade}
                className="flex flex-1 flex-col w-full min-h-0"
              >
                <RailIcons selected={page} onSelect={setPage} theme={theme} />
              </motion.div>
            )}
          </AnimatePresence>
        </motion.nav>

        <div
          className="flex-1 min-w-0 h-full flex flex-col overflow-hidden"
          style={{ background: theme.sidebar }}
        >
          <AppHeader
            title={activeNav?.label ?? APP_NAME}
            theme={theme}
            appearance={settings.appearance}
            onToggleTheme={() =>
              update({ appearance: settings.appearance === "dark" ? "light" : "dark" })
            }
            customTitleBar={customTitleBar}
            isMaximized={isMaximized}
            onMinimize={handleMinimizeWindow}
            onToggleMaximize={handleToggleMaximizeWindow}
            onClose={handleCloseWindow}
          />

          <div
            className="flex-1 min-w-0 min-h-0 h-full relative rounded-tl-[14px] overflow-hidden"
            style={{ background: theme.background }}
          >
            <AnimatePresence mode="wait" initial={false}>
              <motion.main
                key={activeNav?.id ?? "discover"}
                {...pageFade}
                animate={{ opacity: 1 }}
                exit={pageFade.exit}
                transition={fade}
                className="flex-1 min-w-0 min-h-0 h-full overflow-y-auto select-text"
              >
                {page === SETTINGS_PAGE_INDEX ? (
                  <SettingsPage
                    appName={APP_NAME}
                    activeTab={settingsTab}
                    settings={settings}
                    fonts={fonts}
                    theme={theme}
                    clients={clients}
                    protocolRegistered={protocolRegistered}
                    protocolIsDefault={protocolIsDefault}
                    onFont={(font) => update({ font })}
                    onZoom={(zoom) => update({ zoom })}
                    onAppearance={(appearance: Appearance) => update({ appearance })}
                    onLightTheme={(lightTheme: ThemeId) => update({ lightTheme })}
                    onDarkTheme={(darkTheme: ThemeId) => update({ darkTheme })}
                    onReset={() => {
                      reset();
                      toast.success("Preferences reset to defaults");
                    }}
                    onUpdateSettings={(patch) => update(patch)}
                    onToggleProtocol={handleToggleProtocol}
                    onOpenDefaultApps={handleOpenDefaultApps}
                    onTestOAuth={handleTestOAuth}
                    onRefreshClients={refreshClients}
                    onCheckForUpdates={handleCheckForUpdates}
                  />
                ) : activeNav?.id === "downloads" ? (
                  <DownloadsPage
                    theme={theme}
                    downloads={downloads}
                    onCancel={cancelDownload}
                    onRetry={handleRetry}
                    onImport={handleImport}
                    onClearCompleted={clearCompleted}
                  />
                ) : (
                  <DiscoveryPage
                    theme={theme}
                    beatmaps={beatmaps}
                    loading={searchLoading}
                    loadingMore={loadingMore}
                    hasMore={hasMore}
                    filter={filter}
                    onFilterChange={updateFilter}
                    onSearch={search}
                    onLoadMore={loadMore}
                    onDownload={handleDownload}
                    onDirectURI={handleDirectURI}
                    playingSetId={playingSetId}
                    onTogglePlay={togglePlay}
                    downloadingSetIds={downloadingSetIds}
                  />
                )}
              </motion.main>
            </AnimatePresence>
          </div>
        </div>

        <Toaster
          position="bottom-right"
          theme={settings.appearance}
          toastOptions={{
            style: {
              background: theme.card,
              color: theme.foreground,
              border: `1px solid ${theme.border}`,
            },
          }}
        />
      </div>
    </MotionConfig>
  );
}
