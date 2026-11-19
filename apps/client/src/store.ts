import { useCallback, useEffect, useRef, useState } from "react";
import { isMyGo } from "mygo-runtime";
import {
  DEFAULT_FONT,
  DEFAULT_SETTINGS,
  MAX_FONT_SIZE,
  MAX_ZOOM,
  MIN_FONT_SIZE,
  MIN_ZOOM,
  THEME_IDS,
  type FontChoice,
  type Settings,
  type SystemSummary,
  type BeatmapsetItem,
  type DiscoveryFilter,
  type DownloadItemView,
  type DetectedClientView,
} from "@mygo/ui";
import {
  AppService,
  SettingsService,
  SystemService,
  OsuDetectorService,
  BeatmapService,
  DownloadService,
  ProtocolService,
  events,
} from "./mygo";

const STORAGE_KEY = "dosuma.settings";
const APPEARANCES = ["dark", "light"] as const;

function sanitizeSettings(loaded: Partial<Settings>): Settings {
  const appearance =
    APPEARANCES.find((opt) => opt === loaded.appearance) ?? DEFAULT_SETTINGS.appearance;
  const lightTheme =
    THEME_IDS.find((id) => id === loaded.lightTheme) ?? DEFAULT_SETTINGS.lightTheme;
  const darkTheme = THEME_IDS.find((id) => id === loaded.darkTheme) ?? DEFAULT_SETTINGS.darkTheme;

  return {
    appearance,
    lightTheme,
    darkTheme,
    font: loaded.font?.trim() ? loaded.font : DEFAULT_FONT,
    fontSize: Math.min(
      MAX_FONT_SIZE,
      Math.max(MIN_FONT_SIZE, Math.round(Number(loaded.fontSize) || DEFAULT_SETTINGS.fontSize)),
    ),
    zoom: Math.min(
      MAX_ZOOM,
      Math.max(MIN_ZOOM, Math.round(Number(loaded.zoom) || DEFAULT_SETTINGS.zoom)),
    ),
    activeClientId: loaded.activeClientId || DEFAULT_SETTINGS.activeClientId,
    customSongsPath: loaded.customSongsPath || DEFAULT_SETTINGS.customSongsPath,
    autoImport:
      loaded.autoImport !== undefined ? Boolean(loaded.autoImport) : DEFAULT_SETTINGS.autoImport,
    defaultNoVideo:
      loaded.defaultNoVideo !== undefined
        ? Boolean(loaded.defaultNoVideo)
        : DEFAULT_SETTINGS.defaultNoVideo,
    registerProtocol:
      loaded.registerProtocol !== undefined
        ? Boolean(loaded.registerProtocol)
        : DEFAULT_SETTINGS.registerProtocol,
    osuClientId: loaded.osuClientId || DEFAULT_SETTINGS.osuClientId,
    osuClientSecret: loaded.osuClientSecret || DEFAULT_SETTINGS.osuClientSecret,
    maxConcurrentDownloads: Math.min(
      5,
      Math.max(
        1,
        Math.round(
          Number(loaded.maxConcurrentDownloads) || DEFAULT_SETTINGS.maxConcurrentDownloads,
        ),
      ),
    ),
  };
}

function readBrowserSettings(): Settings {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return DEFAULT_SETTINGS;
    return sanitizeSettings(JSON.parse(raw) as Partial<Settings>);
  } catch {
    return DEFAULT_SETTINGS;
  }
}

export function useSettings() {
  const desktop = isMyGo();
  const [settings, setSettings] = useState<Settings>(() =>
    desktop ? DEFAULT_SETTINGS : readBrowserSettings(),
  );
  const [fonts, setFonts] = useState<FontChoice[]>([DEFAULT_FONT]);

  useEffect(() => {
    if (!desktop) return;

    let cancelled = false;
    SettingsService.loadSettings()
      .then((loaded) => {
        if (!cancelled) {
          setSettings(sanitizeSettings(loaded as Partial<Settings>));
        }
      })
      .catch(() => {});

    SystemService.listFonts()
      .then((list) => {
        if (!cancelled && list.length > 0) {
          setFonts(list);
        }
      })
      .catch(() => {});

    return () => {
      cancelled = true;
    };
  }, [desktop]);

  const update = useCallback(
    (patch: Partial<Settings>) => {
      setSettings((prev) => {
        const next = sanitizeSettings({ ...prev, ...patch });
        if (desktop) {
          void SettingsService.saveSettings(next).catch(() => {});
        } else {
          try {
            localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
          } catch {
            // ignore storage errors
          }
        }
        return next;
      });
    },
    [desktop],
  );

  const reset = useCallback(() => {
    update(DEFAULT_SETTINGS);
  }, [update]);

  return { settings, fonts, update, reset };
}

export function useAppRuntime() {
  const desktop = isMyGo();
  const [systemInfo, setSystemInfo] = useState<SystemSummary | null>(null);
  const [dataDir, setDataDir] = useState("");
  const [clockText, setClockText] = useState("");

  useEffect(() => {
    if (!desktop) {
      const updateLocalClock = () => setClockText(new Date().toLocaleTimeString());
      updateLocalClock();
      const id = window.setInterval(updateLocalClock, 1000);
      return () => window.clearInterval(id);
    }

    let cancelled = false;
    SystemService.getInfo()
      .then((info) => {
        if (!cancelled) setSystemInfo(info);
      })
      .catch(() => {});

    AppService.getDataDir()
      .then((dir) => {
        if (!cancelled) setDataDir(dir);
      })
      .catch(() => {});

    const unlisten = events.tick.on((isoTime) => {
      setClockText(new Date(isoTime).toLocaleTimeString());
    });

    return () => {
      cancelled = true;
      unlisten();
    };
  }, [desktop]);

  const greet = useCallback(
    async (name: string): Promise<string> => {
      if (!desktop) {
        const target = name.trim() || "stranger";
        return `Hello, ${target}! (Web preview fallback)`;
      }
      return AppService.greet(name);
    },
    [desktop],
  );

  return { desktop, systemInfo, dataDir, clockText, greet };
}

const MOCK_CLIENTS: DetectedClientView[] = [
  {
    id: "mock-lazer",
    name: "osu! (lazer Web Preview)",
    type: "lazer",
    os: "linux",
    executable: "/usr/bin/osu-lazer",
    songsPath: "",
    dataPath: "~/.local/share/osu",
    isRunning: true,
  },
];

// Client detector hook
export function useOsuClients() {
  const desktop = isMyGo();
  const [clients, setClients] = useState<DetectedClientView[]>(() => (desktop ? [] : MOCK_CLIENTS));
  const [loading, setLoading] = useState(false);

  const refresh = useCallback(() => {
    if (!desktop) {
      setClients(MOCK_CLIENTS);
      return;
    }

    setLoading(true);
    OsuDetectorService.scanClients()
      .then((list) => setClients(list))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [desktop]);

  useEffect(() => {
    if (!desktop) return;
    let cancelled = false;

    OsuDetectorService.scanClients()
      .then((list) => {
        if (!cancelled) setClients(list);
      })
      .catch(() => {});

    return () => {
      cancelled = true;
    };
  }, [desktop]);

  return { clients, loading, refresh };
}

// Protocol hook
export function useProtocol() {
  const desktop = isMyGo();
  const [registered, setRegistered] = useState(false);

  useEffect(() => {
    if (!desktop) return;
    ProtocolService.isRegistered()
      .then((res) => setRegistered(res))
      .catch(() => {});
  }, [desktop]);

  const toggle = useCallback(
    async (enable: boolean) => {
      if (!desktop) {
        setRegistered(enable);
        return;
      }
      await ProtocolService.setRegistered(enable);
      setRegistered(enable);
    },
    [desktop],
  );

  return { registered, toggle };
}

// Beatmap search hook
export function useBeatmapDiscovery(defaultNoVideo = false) {
  const desktop = isMyGo();
  const [beatmaps, setBeatmaps] = useState<BeatmapsetItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [filter, setFilter] = useState<DiscoveryFilter>({
    query: "",
    mode: -1,
    status: "ranked",
    minStars: 0,
    maxStars: 0,
    minBpm: 0,
    maxBpm: 0,
    noVideo: defaultNoVideo,
  });

  const search = useCallback(async () => {
    setLoading(true);
    try {
      if (desktop) {
        const res = await BeatmapService.search({
          query: filter.query,
          mode: filter.mode,
          status: filter.status,
          minStars: filter.minStars,
          maxStars: filter.maxStars,
          minBpm: filter.minBpm,
          maxBpm: filter.maxBpm,
          page: 1,
        });
        setBeatmaps(res.beatmaps || []);
      } else {
        const params = new URLSearchParams();
        if (filter.query) params.set("q", filter.query);
        if (filter.mode >= 0) params.set("m", String(filter.mode));
        if (filter.status && filter.status !== "all") params.set("s", filter.status);

        const res = await fetch(`https://catboy.best/api/v2/search?${params.toString()}`, {
          headers: { "User-Agent": "Dosuma/0.1.0" },
        });
        if (res.ok) {
          const raw = await res.json();
          const items: BeatmapsetItem[] = raw.map((r: any) => ({
            id: r.id,
            title: r.title,
            artist: r.artist,
            creator: r.creator,
            status: r.status,
            bpm: r.bpm || (r.beatmaps?.[0]?.bpm ?? 0),
            coverUrl: `https://assets.ppy.sh/beatmaps/${r.id}/covers/card.jpg`,
            previewUrl: `https://b.ppy.sh/preview/${r.id}.mp3`,
            hasVideo: Boolean(r.video),
            favourites: r.favourites ?? r.favourite_count ?? 0,
            playCount: r.playCount ?? r.play_count ?? 0,
            date: r.date ?? "",
            difficulties: (r.beatmaps || []).map((b: any) => ({
              id: b.id,
              version: b.version,
              starRating: b.difficulty_rating,
              mode: b.mode_int,
              bpm: b.bpm,
              cs: b.cs,
              ar: b.ar,
              od: b.accuracy,
              hp: b.drain,
              length: b.total_length,
            })),
          }));
          setBeatmaps(items);
        }
      }
    } catch {
      // ignore
    } finally {
      setLoading(false);
    }
  }, [desktop, filter]);

  const updateFilter = useCallback((patch: Partial<DiscoveryFilter>) => {
    setFilter((prev) => ({ ...prev, ...patch }));
  }, []);

  useEffect(() => {
    let cancelled = false;

    const timer = setTimeout(async () => {
      try {
        setLoading(true);
        if (desktop) {
          const res = await BeatmapService.search({
            query: filter.query,
            mode: filter.mode,
            status: filter.status,
            minStars: filter.minStars,
            maxStars: filter.maxStars,
            minBpm: filter.minBpm,
            maxBpm: filter.maxBpm,
            page: 1,
          });
          if (!cancelled) setBeatmaps(res.beatmaps || []);
        } else {
          const params = new URLSearchParams();
          if (filter.query) params.set("q", filter.query);
          if (filter.mode >= 0) params.set("m", String(filter.mode));
          if (filter.status && filter.status !== "all") params.set("s", filter.status);

          const res = await fetch(`https://catboy.best/api/v2/search?${params.toString()}`, {
            headers: { "User-Agent": "Dosuma/0.1.0" },
          });
          if (res.ok && !cancelled) {
            const raw = await res.json();
            const items: BeatmapsetItem[] = raw.map((r: any) => ({
              id: r.id,
              title: r.title,
              artist: r.artist,
              creator: r.creator,
              status: r.status,
              bpm: r.bpm || (r.beatmaps?.[0]?.bpm ?? 0),
              coverUrl: `https://assets.ppy.sh/beatmaps/${r.id}/covers/card.jpg`,
              previewUrl: `https://b.ppy.sh/preview/${r.id}.mp3`,
              hasVideo: Boolean(r.video),
              favourites: r.favourites ?? r.favourite_count ?? 0,
              playCount: r.playCount ?? r.play_count ?? 0,
              date: r.date ?? "",
              difficulties: (r.beatmaps || []).map((b: any) => ({
                id: b.id,
                version: b.version,
                starRating: b.difficulty_rating,
                mode: b.mode_int,
                bpm: b.bpm,
                cs: b.cs,
                ar: b.ar,
                od: b.accuracy,
                hp: b.drain,
                length: b.total_length,
              })),
            }));
            setBeatmaps(items);
          }
        }
      } catch {
        // ignore
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }, 250);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [desktop, filter]);

  return {
    beatmaps,
    loading,
    filter,
    updateFilter,
    search,
  };
}

// Download manager hook
export function useDownloads() {
  const desktop = isMyGo();
  const [downloads, setDownloads] = useState<DownloadItemView[]>([]);

  useEffect(() => {
    if (!desktop) return;

    DownloadService.listDownloads()
      .then((list) => setDownloads(list as DownloadItemView[]))
      .catch(() => {});

    const unlistenProg = events.downloadProgress.on((item) => {
      setDownloads((prev) => {
        const idx = prev.findIndex((d) => d.setId === item.setId);
        if (idx >= 0) {
          const next = [...prev];
          next[idx] = item as DownloadItemView;
          return next;
        }
        return [item as DownloadItemView, ...prev];
      });
    });

    const unlistenComp = events.downloadCompleted.on((item) => {
      setDownloads((prev) => {
        const idx = prev.findIndex((d) => d.setId === item.setId);
        if (idx >= 0) {
          const next = [...prev];
          next[idx] = item as DownloadItemView;
          return next;
        }
        return [item as DownloadItemView, ...prev];
      });
    });

    return () => {
      unlistenProg();
      unlistenComp();
    };
  }, [desktop]);

  const startDownload = useCallback(
    async (set: BeatmapsetItem, noVideo: boolean) => {
      if (!desktop) {
        const mockItem: DownloadItemView = {
          setId: set.id,
          title: set.title,
          artist: set.artist,
          creator: set.creator,
          coverUrl: set.coverUrl,
          noVideo,
          status: "downloading",
          progress: 15,
          bytesRead: 4500000,
          totalBytes: 30000000,
          speedBytes: 3500000,
          createdAt: Date.now(),
        };
        setDownloads((prev) => [mockItem, ...prev]);
        return;
      }

      await DownloadService.startDownload(
        set.id,
        set.title,
        set.artist,
        set.creator,
        set.coverUrl,
        noVideo,
      );
    },
    [desktop],
  );

  const cancelDownload = useCallback(
    async (setId: number) => {
      if (!desktop) {
        setDownloads((prev) => prev.filter((d) => d.setId !== setId));
        return;
      }
      await DownloadService.cancelDownload(setId);
    },
    [desktop],
  );

  const clearCompleted = useCallback(async () => {
    if (!desktop) {
      setDownloads((prev) => prev.filter((d) => d.status !== "completed"));
      return;
    }
    await DownloadService.clearCompleted();
    setDownloads((prev) => prev.filter((d) => d.status !== "completed"));
  }, [desktop]);

  const importDownloadedMap = useCallback(
    async (setId: number): Promise<boolean> => {
      if (!desktop) return true;
      return DownloadService.importDownloadedMap(setId);
    },
    [desktop],
  );

  return {
    downloads,
    startDownload,
    cancelDownload,
    clearCompleted,
    importDownloadedMap,
  };
}

// Audio preview hook
export function useAudioPreview() {
  const [playingSetId, setPlayingSetId] = useState<number | null>(null);
  const audioRef = useRef<HTMLAudioElement | null>(null);

  const stop = useCallback(() => {
    if (audioRef.current) {
      audioRef.current.pause();
      audioRef.current.src = "";
      audioRef.current = null;
    }
    setPlayingSetId(null);
  }, []);

  const togglePlay = useCallback(
    (set: BeatmapsetItem) => {
      if (playingSetId === set.id) {
        stop();
        return;
      }

      stop();
      const audio = new Audio(set.previewUrl);
      audio.volume = 0.5;
      audio.addEventListener("ended", () => setPlayingSetId(null), { once: true });
      audio.addEventListener("error", () => setPlayingSetId(null), { once: true });

      audio
        .play()
        .then(() => {
          audioRef.current = audio;
          setPlayingSetId(set.id);
        })
        .catch(() => {
          setPlayingSetId(null);
        });
    },
    [playingSetId, stop],
  );

  useEffect(() => {
    return () => stop();
  }, [stop]);

  return { playingSetId, togglePlay, stop };
}
