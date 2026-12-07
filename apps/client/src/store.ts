import { useCallback, useEffect, useMemo, useRef, useState } from "react";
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
  const [isDefault, setIsDefault] = useState(false);

  const refresh = useCallback(async () => {
    if (!desktop) return;
    try {
      const [reg, def] = await Promise.all([
        ProtocolService.isRegistered(),
        ProtocolService.isDefaultHandler(),
      ]);
      setRegistered(reg);
      setIsDefault(def);
    } catch {
      // ignore
    }
  }, [desktop]);

  useEffect(() => {
    if (!desktop) return;
    let cancelled = false;
    const sync = () => {
      void Promise.all([ProtocolService.isRegistered(), ProtocolService.isDefaultHandler()])
        .then(([reg, def]) => {
          if (!cancelled) {
            setRegistered(reg);
            setIsDefault(def);
          }
        })
        .catch(() => {});
    };
    sync();
    window.addEventListener("focus", sync);
    return () => {
      cancelled = true;
      window.removeEventListener("focus", sync);
    };
  }, [desktop]);

  const toggle = useCallback(
    async (enable: boolean) => {
      if (!desktop) {
        setRegistered(enable);
        setIsDefault(enable);
        return;
      }
      await ProtocolService.setRegistered(enable);
      await refresh();
    },
    [desktop, refresh],
  );

  const openDefaultApps = useCallback(async () => {
    if (!desktop) return;
    await ProtocolService.openDefaultApps();
  }, [desktop]);

  return { registered, isDefault, toggle, openDefaultApps };
}

const MAX_SEARCH_CACHE_ENTRIES = 30;
const SEARCH_PAGE_SIZE = 50;

interface SearchCacheEntry {
  items: BeatmapsetItem[];
  page: number;
  hasMore: boolean;
}

const STATUS_TO_NUMERIC: Record<string, string> = {
  ranked: "1",
  approved: "2",
  qualified: "3",
  loved: "4",
  pending: "0",
  wip: "-1",
  graveyard: "-2",
};

function diffMatchesTarget(b: any, target: SearchParams): boolean {
  if (target.minStars > 0 && b.difficulty_rating < target.minStars) return false;
  if (target.maxStars > 0 && b.difficulty_rating > target.maxStars) return false;
  if (target.minAr > 0 && b.ar < target.minAr) return false;
  if (target.maxAr > 0 && b.ar > target.maxAr) return false;
  if (target.minCs > 0 && b.cs < target.minCs) return false;
  if (target.maxCs > 0 && b.cs > target.maxCs) return false;
  if (target.minOd > 0 && b.accuracy < target.minOd) return false;
  if (target.maxOd > 0 && b.accuracy > target.maxOd) return false;
  if (target.minHp > 0 && b.drain < target.minHp) return false;
  if (target.maxHp > 0 && b.drain > target.maxHp) return false;
  if (target.minLength > 0 && b.total_length < target.minLength) return false;
  if (target.maxLength > 0 && b.total_length > target.maxLength) return false;
  return true;
}

function mapCatboyItems(raw: any[], target: SearchParams): BeatmapsetItem[] {
  const result: BeatmapsetItem[] = [];
  for (const r of raw) {
    const status = String(r.status || "").toLowerCase();
    if (
      target.status === "leaderboard" &&
      status !== "ranked" &&
      status !== "approved" &&
      status !== "qualified" &&
      status !== "loved"
    ) {
      continue;
    }
    if (target.explicit === "hide" && Boolean(r.nsfw)) continue;
    const genreId = r.genre_id ?? r.genre?.id ?? 0;
    if (target.genre > 0 && genreId !== target.genre) continue;
    const langId = r.language_id ?? r.language?.id ?? 0;
    if (target.language > 0 && langId !== target.language) continue;
    if (target.hasVideo && !r.video) continue;
    if (target.hasStoryboard && !r.storyboard) continue;
    if (target.spotlight && !r.spotlight) continue;
    if (target.featuredOnly && r.track_id == null) continue;

    const rawDiffs = (Array.isArray(r.beatmaps) ? r.beatmaps : []).filter(
      (b: any) => target.mode < 0 || b.mode_int === target.mode,
    );
    if (rawDiffs.length === 0) continue;
    if (!rawDiffs.some((b: any) => diffMatchesTarget(b, target))) continue;

    const diffs = rawDiffs
      .map((b: any) => ({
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
      }))
      .sort((a: any, b: any) => a.starRating - b.starRating);

    const bpm = r.bpm || diffs[0].bpm || 0;
    if (target.minBpm > 0 && bpm < target.minBpm) continue;
    if (target.maxBpm > 0 && bpm > target.maxBpm) continue;

    result.push({
      id: r.id,
      title: r.title,
      artist: r.artist,
      creator: r.creator,
      status: r.status,
      bpm,
      coverUrl: `https://assets.ppy.sh/beatmaps/${r.id}/covers/list.jpg`,
      previewUrl: `https://b.ppy.sh/preview/${r.id}.mp3`,
      hasVideo: Boolean(r.video),
      favourites: r.favourites ?? r.favourite_count ?? 0,
      playCount: r.playCount ?? r.play_count ?? 0,
      date: r.date ?? "",
      difficulties: diffs,
    });
  }

  if (target.sort === "favourite_count:desc") {
    result.sort((a, b) => (b.favourites ?? 0) - (a.favourites ?? 0));
  } else if (target.sort === "play_count:desc") {
    result.sort((a, b) => (b.playCount ?? 0) - (a.playCount ?? 0));
  } else if (target.sort === "bpm:desc") {
    result.sort((a, b) => b.bpm - a.bpm);
  } else if (target.sort === "bpm:asc") {
    result.sort((a, b) => a.bpm - b.bpm);
  } else if (target.sort === "title:asc") {
    result.sort((a, b) => a.title.localeCompare(b.title));
  } else if (target.sort === "artist:asc") {
    result.sort((a, b) => a.artist.localeCompare(b.artist));
  }
  return result;
}

interface SearchParams {
  query: string;
  mode: number;
  status: string;
  sort: string;
  genre: number;
  language: number;
  explicit: "show" | "hide";
  hasVideo: boolean;
  hasStoryboard: boolean;
  spotlight: boolean;
  featuredOnly: boolean;
  minStars: number;
  maxStars: number;
  minBpm: number;
  maxBpm: number;
  minAr: number;
  maxAr: number;
  minCs: number;
  maxCs: number;
  minOd: number;
  maxOd: number;
  minHp: number;
  maxHp: number;
  minLength: number;
  maxLength: number;
}

function getSearchCacheKey(f: SearchParams): string {
  return JSON.stringify(f);
}

// Beatmap search hook
export function useBeatmapDiscovery(defaultNoVideo = false) {
  const desktop = isMyGo();
  const [beatmaps, setBeatmaps] = useState<BeatmapsetItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [hasMore, setHasMore] = useState(false);
  const [filter, setFilter] = useState<DiscoveryFilter>({
    query: "",
    mode: -1,
    status: "ranked",
    sort: "default",
    genre: 0,
    language: 0,
    explicit: "show",
    hasVideo: false,
    hasStoryboard: false,
    spotlight: false,
    featuredOnly: false,
    minStars: 0,
    maxStars: 0,
    minBpm: 0,
    maxBpm: 0,
    minAr: 0,
    maxAr: 0,
    minCs: 0,
    maxCs: 0,
    minOd: 0,
    maxOd: 0,
    minHp: 0,
    maxHp: 0,
    minLength: 0,
    maxLength: 0,
    noVideo: defaultNoVideo,
  });

  const searchParams = useMemo<SearchParams>(
    () => ({
      query: filter.query.trim(),
      mode: filter.mode,
      status: filter.status,
      sort: filter.sort,
      genre: filter.genre,
      language: filter.language,
      explicit: filter.explicit,
      hasVideo: filter.hasVideo,
      hasStoryboard: filter.hasStoryboard,
      spotlight: filter.spotlight,
      featuredOnly: filter.featuredOnly,
      minStars: filter.minStars,
      maxStars: filter.maxStars,
      minBpm: filter.minBpm,
      maxBpm: filter.maxBpm,
      minAr: filter.minAr,
      maxAr: filter.maxAr,
      minCs: filter.minCs,
      maxCs: filter.maxCs,
      minOd: filter.minOd,
      maxOd: filter.maxOd,
      minHp: filter.minHp,
      maxHp: filter.maxHp,
      minLength: filter.minLength,
      maxLength: filter.maxLength,
    }),
    [
      filter.query,
      filter.mode,
      filter.status,
      filter.sort,
      filter.genre,
      filter.language,
      filter.explicit,
      filter.hasVideo,
      filter.hasStoryboard,
      filter.spotlight,
      filter.featuredOnly,
      filter.minStars,
      filter.maxStars,
      filter.minBpm,
      filter.maxBpm,
      filter.minAr,
      filter.maxAr,
      filter.minCs,
      filter.maxCs,
      filter.minOd,
      filter.maxOd,
      filter.minHp,
      filter.maxHp,
      filter.minLength,
      filter.maxLength,
    ],
  );

  const latestSearchParamsRef = useRef<SearchParams>(searchParams);
  const immediateSearchRef = useRef(true);
  const debounceTimerRef = useRef<number | null>(null);
  const requestSeqRef = useRef(0);
  const pageRef = useRef(1);
  const hasMoreRef = useRef(false);
  const loadingRef = useRef(false);
  const loadingMoreRef = useRef(false);
  const searchCacheRef = useRef<Map<string, SearchCacheEntry>>(new Map());

  useEffect(() => {
    latestSearchParamsRef.current = searchParams;
  }, [searchParams]);

  const fetchSearchPage = useCallback(
    async (
      target: SearchParams,
      page: number,
    ): Promise<{ items: BeatmapsetItem[]; hasMore: boolean } | null> => {
      if (desktop) {
        const res = await BeatmapService.search({
          ...target,
          page,
        });
        return {
          items: res.beatmaps || [],
          hasMore: Boolean(res.hasMore),
        };
      }

      const params = new URLSearchParams();
      if (target.query) params.set("q", target.query);
      if (target.mode >= 0) params.set("mode", String(target.mode));
      if (target.status && target.status !== "all" && target.status !== "leaderboard") {
        const code = STATUS_TO_NUMERIC[target.status.toLowerCase()];
        if (code) params.set("status", code);
      }
      params.set("amount", String(SEARCH_PAGE_SIZE));
      params.set("offset", String((page - 1) * SEARCH_PAGE_SIZE));

      const res = await fetch(`https://catboy.best/api/v2/search?${params.toString()}`, {
        headers: { "User-Agent": "Dosuma/0.3.0" },
      });
      if (!res.ok) return null;
      const raw = await res.json();
      const rawLen = Array.isArray(raw) ? raw.length : 0;
      return {
        items: mapCatboyItems(raw, target),
        hasMore: rawLen >= SEARCH_PAGE_SIZE,
      };
    },
    [desktop],
  );

  const executeSearch = useCallback(
    async (target: SearchParams, bypassCache = false) => {
      const cacheKey = getSearchCacheKey(target);
      if (!bypassCache) {
        const cached = searchCacheRef.current.get(cacheKey);
        if (cached) {
          requestSeqRef.current += 1;
          pageRef.current = cached.page;
          hasMoreRef.current = cached.hasMore;
          loadingRef.current = false;
          loadingMoreRef.current = false;
          setBeatmaps(cached.items);
          setHasMore(cached.hasMore);
          setLoading(false);
          setLoadingMore(false);
          return;
        }
      }

      const reqId = ++requestSeqRef.current;
      loadingRef.current = true;
      loadingMoreRef.current = false;
      setLoading(true);
      setLoadingMore(false);
      try {
        const result = await fetchSearchPage(target, 1);
        if (reqId !== requestSeqRef.current || result === null) return;

        pageRef.current = 1;
        hasMoreRef.current = result.hasMore;
        const cache = searchCacheRef.current;
        if (cache.size >= MAX_SEARCH_CACHE_ENTRIES) {
          const oldestKey = cache.keys().next().value;
          if (oldestKey !== undefined) cache.delete(oldestKey);
        }
        cache.set(cacheKey, {
          items: result.items,
          page: 1,
          hasMore: result.hasMore,
        });
        setBeatmaps(result.items);
        setHasMore(result.hasMore);
      } catch {
        // ignore
      } finally {
        if (reqId === requestSeqRef.current) {
          loadingRef.current = false;
          setLoading(false);
        }
      }
    },
    [fetchSearchPage],
  );

  const loadMore = useCallback(async () => {
    if (loadingRef.current || loadingMoreRef.current || !hasMoreRef.current) return;

    const target = latestSearchParamsRef.current;
    const reqId = requestSeqRef.current;
    const nextPage = pageRef.current + 1;

    loadingMoreRef.current = true;
    setLoadingMore(true);
    try {
      const result = await fetchSearchPage(target, nextPage);
      if (reqId !== requestSeqRef.current || result === null) return;

      pageRef.current = nextPage;
      hasMoreRef.current = result.hasMore;
      setHasMore(result.hasMore);

      const cacheKey = getSearchCacheKey(target);
      setBeatmaps((prev) => {
        const seen = new Set(prev.map((item) => item.id));
        const appended = result.items.filter((item) => !seen.has(item.id));
        const merged = appended.length > 0 ? [...prev, ...appended] : prev;
        searchCacheRef.current.set(cacheKey, {
          items: merged,
          page: nextPage,
          hasMore: result.hasMore,
        });
        return merged;
      });
    } catch {
      // ignore
    } finally {
      if (reqId === requestSeqRef.current) {
        loadingMoreRef.current = false;
        setLoadingMore(false);
      }
    }
  }, [fetchSearchPage]);

  const search = useCallback(() => {
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
      debounceTimerRef.current = null;
    }
    void executeSearch(latestSearchParamsRef.current, true);
  }, [executeSearch]);

  const updateFilter = useCallback((patch: Partial<DiscoveryFilter>, immediate = false) => {
    if (immediate) {
      immediateSearchRef.current = true;
    }
    setFilter((prev) => ({ ...prev, ...patch }));
  }, []);

  useEffect(() => {
    const delay = immediateSearchRef.current ? 0 : 250;
    debounceTimerRef.current = window.setTimeout(() => {
      debounceTimerRef.current = null;
      immediateSearchRef.current = false;
      void executeSearch(searchParams);
    }, delay);

    return () => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
        debounceTimerRef.current = null;
      }
      requestSeqRef.current += 1;
    };
  }, [executeSearch, searchParams]);

  return {
    beatmaps,
    loading,
    loadingMore,
    hasMore,
    filter,
    updateFilter,
    search,
    loadMore,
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
