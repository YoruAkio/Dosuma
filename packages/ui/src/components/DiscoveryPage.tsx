import {
  useState,
  useRef,
  useEffect,
  useMemo,
  memo,
  useCallback,
  type SyntheticEvent,
} from "react";
import { Icon } from "./Icon";
import { Button } from "./ui/button";
import { Dropdown } from "./Dropdown";
import { Separator } from "./ui/separator";
import { SwitchIndicator } from "./ui/switch";
import { ScrubbableNumberInput } from "./ScrubbableNumberInput";
import { OsuModeIcon } from "./OsuModeIcon";
import type { Theme } from "../theme";

const FALLBACK_COVER =
  "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='150' height='150' fill='%23222'></svg>";

function handleCoverError(e: SyntheticEvent<HTMLImageElement>) {
  const img = e.currentTarget;
  if (!img.dataset.triedCard && img.src.endsWith("/list.jpg")) {
    img.dataset.triedCard = "1";
    img.src = img.src.replace("/list.jpg", "/card.jpg");
    return;
  }
  if (!img.dataset.fallback) {
    img.dataset.fallback = "1";
    img.src = FALLBACK_COVER;
  }
}

export interface BeatmapDifficultyItem {
  id: number;
  version: string;
  starRating: number;
  mode: number;
  bpm: number;
  cs: number;
  ar: number;
  od: number;
  hp: number;
  length: number;
}

export interface BeatmapsetItem {
  id: number;
  title: string;
  artist: string;
  creator: string;
  status: string;
  bpm: number;
  coverUrl: string;
  previewUrl: string;
  hasVideo: boolean;
  favourites?: number;
  playCount?: number;
  date?: string;
  difficulties: BeatmapDifficultyItem[];
}

export interface DiscoveryFilter {
  query: string;
  mode: number; // -1 = all, 0 = osu, 1 = taiko, 2 = catch, 3 = mania
  status: string; // all, leaderboard, ranked, qualified, loved, pending, wip, graveyard
  sort: string;
  genre: number; // 0 = Any, 1..14
  language: number; // 0 = Any, 1..14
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
  noVideo: boolean;
}

const MODE_BUTTONS = [
  { label: "Any", value: -1 },
  { label: "osu!", value: 0 },
  { label: "osu!taiko", value: 1 },
  { label: "osu!catch", value: 2 },
  { label: "osu!mania", value: 3 },
] as const;

const STATUS_BUTTONS = [
  { label: "Any", value: "all" },
  { label: "Has Leaderboard", value: "leaderboard" },
  { label: "Ranked", value: "ranked" },
  { label: "Qualified", value: "qualified" },
  { label: "Loved", value: "loved" },
  { label: "Pending", value: "pending" },
  { label: "WIP", value: "wip" },
  { label: "Graveyard", value: "graveyard" },
] as const;

const GENRE_OPTIONS = [
  { label: "Any", value: 0 },
  { label: "Unspecified", value: 1 },
  { label: "Video Game", value: 2 },
  { label: "Anime", value: 3 },
  { label: "Rock", value: 4 },
  { label: "Pop", value: 5 },
  { label: "Other", value: 6 },
  { label: "Novelty", value: 7 },
  { label: "Hip Hop", value: 9 },
  { label: "Electronic", value: 10 },
  { label: "Metal", value: 11 },
  { label: "Classical", value: 12 },
  { label: "Folk", value: 13 },
  { label: "Jazz", value: 14 },
] as const;

const LANGUAGE_OPTIONS = [
  { label: "Any", value: 0 },
  { label: "English", value: 2 },
  { label: "Chinese", value: 4 },
  { label: "French", value: 7 },
  { label: "German", value: 8 },
  { label: "Italian", value: 11 },
  { label: "Japanese", value: 3 },
  { label: "Korean", value: 6 },
  { label: "Spanish", value: 10 },
  { label: "Swedish", value: 9 },
  { label: "Russian", value: 12 },
  { label: "Polish", value: 13 },
  { label: "Instrumental", value: 5 },
  { label: "Unspecified", value: 1 },
  { label: "Other", value: 14 },
] as const;

const SORT_OPTIONS = [
  "default",
  "ranked_date:desc",
  "favourite_count:desc",
  "play_count:desc",
  "last_updated:desc",
  "submitted_date:desc",
  "beatmaps.difficulty_rating:desc",
  "beatmaps.difficulty_rating:asc",
  "bpm:desc",
  "bpm:asc",
  "title:asc",
  "artist:asc",
] as const;

const SORT_LABELS: Record<string, string> = {
  default: "Default",
  "ranked_date:desc": "Ranked Date",
  "favourite_count:desc": "Most Favourited",
  "play_count:desc": "Most Played",
  "last_updated:desc": "Recently Updated",
  "submitted_date:desc": "Newest Submitted",
  "beatmaps.difficulty_rating:desc": "Difficulty (High → Low)",
  "beatmaps.difficulty_rating:asc": "Difficulty (Low → High)",
  "bpm:desc": "BPM (High → Low)",
  "bpm:asc": "BPM (Low → High)",
  "title:asc": "Title (A → Z)",
  "artist:asc": "Artist (A → Z)",
};

const ADVANCED_FILTER_RESET: Partial<DiscoveryFilter> = {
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
};

function countActiveAdvancedFilters(filter: DiscoveryFilter): number {
  let count = 0;
  if (filter.sort && filter.sort !== "default") count++;
  if (filter.genre > 0) count++;
  if (filter.language > 0) count++;
  if (filter.explicit === "hide") count++;
  if (filter.hasVideo) count++;
  if (filter.hasStoryboard) count++;
  if (filter.spotlight) count++;
  if (filter.featuredOnly) count++;
  if (filter.minStars > 0 || filter.maxStars > 0) count++;
  if (filter.minBpm > 0 || filter.maxBpm > 0) count++;
  if (filter.minAr > 0 || filter.maxAr > 0) count++;
  if (filter.minCs > 0 || filter.maxCs > 0) count++;
  if (filter.minOd > 0 || filter.maxOd > 0) count++;
  if (filter.minHp > 0 || filter.maxHp > 0) count++;
  if (filter.minLength > 0 || filter.maxLength > 0) count++;
  return count;
}

function FilterChip({
  label,
  active,
  theme,
  onClick,
}: {
  label: string;
  active: boolean;
  theme: Theme;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors cursor-pointer"
      style={{
        background: active ? theme.primary : theme.secondary,
        color: active ? theme.primaryForeground : theme.mutedForeground,
      }}
    >
      {label}
    </button>
  );
}

interface VirtualRowRange {
  rowIndex: number;
  startIdx: number;
  endIdx: number;
  top: number;
}

function useVirtualGrid<T extends { id: number }>({
  items,
  containerRef,
  rowHeight = 128,
  overscan = 2,
  onNearEnd,
}: {
  items: T[];
  containerRef: React.RefObject<HTMLDivElement | null>;
  rowHeight?: number;
  overscan?: number;
  onNearEnd?: () => void;
}) {
  const [columns, setColumns] = useState(2);
  const [rowRange, setRowRange] = useState<[number, number]>([0, 10]);

  const itemsLengthRef = useRef(items.length);
  const prevItemsRef = useRef(items);
  const onNearEndRef = useRef(onNearEnd);
  useEffect(() => {
    onNearEndRef.current = onNearEnd;
  }, [onNearEnd]);

  const stateRef = useRef({
    columns: 2,
    containerHeight: 800,
    totalRows: 0,
    rowRange: [0, 10] as [number, number],
  });

  const checkNearEnd = useCallback((el: HTMLDivElement) => {
    if (!onNearEndRef.current) return;
    const distanceToBottom = el.scrollHeight - (el.scrollTop + el.clientHeight);
    if (distanceToBottom <= 400) {
      onNearEndRef.current();
    }
  }, []);

  // Responsive columns and container dimensions via ResizeObserver (independent of items length)
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const updateDimensions = () => {
      const width = el.clientWidth;
      const height = el.clientHeight || 800;
      stateRef.current.containerHeight = height;

      let cols = 2;
      if (width >= 1400) cols = 3;
      else if (width >= 680) cols = 2;
      else cols = 1;

      if (cols !== stateRef.current.columns) {
        stateRef.current.columns = cols;
        setColumns(cols);
      }

      const totalR = Math.ceil(itemsLengthRef.current / cols);
      stateRef.current.totalRows = totalR;
      const sTop = el.scrollTop;
      const start = Math.max(0, Math.floor(sTop / rowHeight) - overscan);
      const end = Math.min(totalR, Math.ceil((sTop + height) / rowHeight) + overscan);
      const curr = stateRef.current.rowRange;
      if (start !== curr[0] || end !== curr[1]) {
        stateRef.current.rowRange = [start, end];
        setRowRange([start, end]);
      }
    };

    updateDimensions();

    let resizeRafId: number | null = null;
    const ro = new ResizeObserver(() => {
      if (resizeRafId !== null) return;
      resizeRafId = requestAnimationFrame(() => {
        resizeRafId = null;
        updateDimensions();
      });
    });
    ro.observe(el);

    return () => {
      ro.disconnect();
      if (resizeRafId !== null) cancelAnimationFrame(resizeRafId);
    };
  }, [containerRef, rowHeight, overscan]);

  // High-performance scroll listener: only updates React state when row range changes
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    let rafId: number | null = null;
    const handleScroll = () => {
      if (rafId !== null) return;
      rafId = requestAnimationFrame(() => {
        rafId = null;
        const sTop = el.scrollTop;
        const {
          containerHeight: height,
          totalRows: totalR,
          rowRange: currentRange,
        } = stateRef.current;
        const start = Math.max(0, Math.floor(sTop / rowHeight) - overscan);
        const end = Math.min(totalR, Math.ceil((sTop + height) / rowHeight) + overscan);

        if (start !== currentRange[0] || end !== currentRange[1]) {
          stateRef.current.rowRange = [start, end];
          setRowRange([start, end]);
        }
        checkNearEnd(el);
      });
    };

    el.addEventListener("scroll", handleScroll, { passive: true });
    return () => {
      el.removeEventListener("scroll", handleScroll);
      if (rafId !== null) cancelAnimationFrame(rafId);
    };
  }, [containerRef, rowHeight, overscan, checkNearEnd]);

  // Resync row range and reset scroll offset only when results are replaced (preserve on append)
  useEffect(() => {
    itemsLengthRef.current = items.length;
    const el = containerRef.current;
    const prev = prevItemsRef.current;
    if (prev !== items) {
      const isAppend =
        prev.length > 0 && items.length >= prev.length && items[0]?.id === prev[0]?.id;
      prevItemsRef.current = items;
      if (!isAppend && el && el.scrollTop !== 0) {
        el.scrollTop = 0;
      }
    }

    const sTop = el ? el.scrollTop : 0;
    const height = stateRef.current.containerHeight;
    const cols = stateRef.current.columns;
    const totalR = Math.ceil(items.length / cols);
    stateRef.current.totalRows = totalR;

    const start = Math.max(0, Math.floor(sTop / rowHeight) - overscan);
    const end = Math.min(totalR, Math.ceil((sTop + height) / rowHeight) + overscan);
    const curr = stateRef.current.rowRange;
    if (start !== curr[0] || end !== curr[1]) {
      stateRef.current.rowRange = [start, end];
      setRowRange([start, end]);
    }

    if (el && items.length > 0) {
      const id = requestAnimationFrame(() => checkNearEnd(el));
      return () => cancelAnimationFrame(id);
    }
  }, [items, rowHeight, overscan, containerRef, checkNearEnd]);

  const totalRows = Math.ceil(items.length / columns);
  const totalHeight = totalRows * rowHeight;

  const [startRow, endRow] = rowRange;
  const visibleRows = useMemo(() => {
    const rows: VirtualRowRange[] = [];
    for (let r = startRow; r < endRow; r++) {
      const startIdx = r * columns;
      const endIdx = Math.min(items.length, startIdx + columns);
      if (startIdx < endIdx) {
        rows.push({
          rowIndex: r,
          startIdx,
          endIdx,
          top: r * rowHeight,
        });
      }
    }
    return rows;
  }, [items.length, startRow, endRow, columns, rowHeight]);

  return {
    columns,
    totalHeight,
    visibleRows,
  };
}

export function DiscoveryPage({
  theme,
  beatmaps,
  loading,
  loadingMore = false,
  hasMore = false,
  filter,
  onFilterChange,
  onSearch,
  onLoadMore,
  onDownload,
  playingSetId,
  onTogglePlay,
  downloadingSetIds,
}: {
  theme: Theme;
  beatmaps: BeatmapsetItem[];
  loading: boolean;
  loadingMore?: boolean;
  hasMore?: boolean;
  filter: DiscoveryFilter;
  onFilterChange: (patch: Partial<DiscoveryFilter>, immediate?: boolean) => void;
  onSearch: () => void;
  onLoadMore?: () => void;
  onDownload: (set: BeatmapsetItem, noVideo: boolean) => void;
  onDirectURI?: (uri: string) => void;
  playingSetId: number | null;
  onTogglePlay: (set: BeatmapsetItem) => void;
  downloadingSetIds: Set<number>;
}) {
  const [showAdvanced, setShowAdvanced] = useState(false);

  // Local persistent favorites list
  const [favoriteIds, setFavoriteIds] = useState<Set<number>>(() => {
    try {
      const stored = localStorage.getItem("dosuma.favorites");
      return stored ? new Set(JSON.parse(stored)) : new Set();
    } catch {
      return new Set();
    }
  });

  const toggleFavorite = useCallback((id: number) => {
    setFavoriteIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      try {
        localStorage.setItem("dosuma.favorites", JSON.stringify(Array.from(next)));
      } catch {
        // ignore
      }
      return next;
    });
  }, []);

  const activeFilterCount = countActiveAdvancedFilters(filter);

  return (
    <div className="flex flex-col h-full overflow-hidden p-6 gap-4">
      {/* Search Header Bar */}
      <div className="flex flex-col gap-3 shrink-0">
        <div className="flex items-center gap-3">
          <div className="relative flex-1">
            <span className="absolute left-3.5 top-1/2 -translate-y-1/2 opacity-50">
              <Icon name="search" size={18} color={theme.mutedForeground} />
            </span>
            <input
              type="text"
              placeholder="Search beatmap title, artist, mapper, or tags..."
              value={filter.query}
              onChange={(e) => onFilterChange({ query: e.target.value })}
              onKeyDown={(e) => e.key === "Enter" && onSearch()}
              className="w-full h-11 pl-10 pr-4 rounded-xl text-sm outline-none transition-shadow placeholder:opacity-50 focus:ring-2 focus:ring-primary/40"
              style={{
                background: theme.card,
                color: theme.foreground,
              }}
            />
          </div>

          <Button
            onClick={onSearch}
            disabled={loading}
            className="h-11 px-5 rounded-xl font-medium shrink-0"
            style={{
              background: theme.primary,
              color: theme.primaryForeground,
            }}
          >
            {loading ? "Searching..." : "Search"}
          </Button>

          <Button
            type="button"
            variant="secondary"
            onClick={() => setShowAdvanced((v) => !v)}
            className="h-11 px-4 rounded-xl shrink-0 flex items-center gap-2 transition-colors shadow-none"
            style={{
              background: showAdvanced ? theme.accent : theme.secondary,
              color: showAdvanced ? theme.accentForeground : theme.foreground,
            }}
          >
            <Icon name="filter" size={16} />
            <span>Filters</span>
            {activeFilterCount > 0 && (
              <span
                className="px-1.5 py-0.5 rounded-full text-[10px] font-bold leading-none"
                style={{
                  background: theme.primary,
                  color: theme.primaryForeground,
                }}
              >
                {activeFilterCount}
              </span>
            )}
          </Button>
        </div>

        {/* Mode, Categories & No Video Bar */}
        <div className="flex flex-wrap items-center justify-between gap-2.5 pt-0.5">
          {/* Mode */}
          <div className="flex flex-wrap items-center gap-1.5">
            {MODE_BUTTONS.map((btn) => (
              <button
                key={btn.value}
                type="button"
                onClick={() => onFilterChange({ mode: btn.value }, true)}
                className="px-3 py-1.5 rounded-xl text-xs font-medium transition-colors cursor-pointer"
                style={{
                  background: filter.mode === btn.value ? theme.primary : theme.secondary,
                  color:
                    filter.mode === btn.value ? theme.primaryForeground : theme.mutedForeground,
                }}
              >
                {btn.label}
              </button>
            ))}
          </div>

          {/* Categories & No Video Toggle */}
          <div className="flex flex-wrap items-center gap-2">
            <div className="flex flex-wrap items-center gap-1">
              {STATUS_BUTTONS.map((btn) => (
                <button
                  key={btn.value}
                  type="button"
                  onClick={() => onFilterChange({ status: btn.value }, true)}
                  className="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors cursor-pointer"
                  style={{
                    background: filter.status === btn.value ? theme.secondary : "transparent",
                    color: filter.status === btn.value ? theme.foreground : theme.mutedForeground,
                  }}
                >
                  {btn.label}
                </button>
              ))}
            </div>

            <Separator orientation="vertical" className="h-4 mx-1" />

            <button
              type="button"
              role="switch"
              aria-checked={filter.noVideo}
              aria-label="No Video"
              onClick={() => onFilterChange({ noVideo: !filter.noVideo })}
              title={
                filter.noVideo
                  ? "No Video is On: downloads omit background video"
                  : "No Video is Off: downloads include background video"
              }
              className="flex items-center gap-2 px-3 py-1.5 rounded-xl text-xs font-medium transition-colors cursor-pointer select-none"
              style={{
                background: theme.secondary,
                color: filter.noVideo ? theme.foreground : theme.mutedForeground,
              }}
            >
              <Icon name={filter.noVideo ? "videoOff" : "video"} size={14} />
              <span>No Video</span>
              <SwitchIndicator checked={filter.noVideo} size="sm" showStateText />
            </button>
          </div>
        </div>
      </div>

      <Separator />

      {/* Expanded osu!-style Filters (no box, no button/card outlines, matching separator lines) */}
      {showAdvanced && (
        <>
          <AdvancedFiltersPanel
            filter={filter}
            activeFilterCount={activeFilterCount}
            theme={theme}
            onFilterChange={onFilterChange}
          />
          <Separator />
        </>
      )}

      {/* Memoized Virtualized Grid isolated from search-input keystrokes */}
      <BeatmapGrid
        beatmaps={beatmaps}
        loading={loading}
        loadingMore={loadingMore}
        hasMore={hasMore}
        theme={theme}
        playingSetId={playingSetId}
        downloadingSetIds={downloadingSetIds}
        favoriteIds={favoriteIds}
        noVideo={filter.noVideo}
        onLoadMore={onLoadMore}
        onTogglePlay={onTogglePlay}
        onToggleFavorite={toggleFavorite}
        onDownload={onDownload}
      />
    </div>
  );
}

const AdvancedFiltersPanel = memo(function AdvancedFiltersPanel({
  filter,
  activeFilterCount,
  theme,
  onFilterChange,
}: {
  filter: DiscoveryFilter;
  activeFilterCount: number;
  theme: Theme;
  onFilterChange: (patch: Partial<DiscoveryFilter>, immediate?: boolean) => void;
}) {
  return (
    <div
      className="shrink-0 flex flex-col gap-3"
      style={{ animation: "dosumaDrawerIn 0.12s ease-out forwards" }}
    >
      {/* Sort & Reset Row (kept outside overflow-y-auto so Dropdown never clips) */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <span className="text-xs font-medium" style={{ color: theme.mutedForeground }}>
            Sort By
          </span>
          <Dropdown
            className="w-[210px] shadow-none"
            value={filter.sort || "default"}
            options={SORT_OPTIONS}
            render={(opt) => SORT_LABELS[opt] ?? "Default"}
            onChange={(sort) => onFilterChange({ sort }, true)}
            theme={theme}
          />
        </div>

        {activeFilterCount > 0 && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => onFilterChange(ADVANCED_FILTER_RESET, true)}
            className="h-8 px-2.5 text-xs flex items-center gap-1.5"
          >
            <Icon name="reset" size={13} />
            <span>Clear Filters</span>
          </Button>
        )}
      </div>

      <Separator />

      {/* Scrollable Filter Rows & Stat Ranges */}
      <div className="flex flex-col gap-3 max-h-[34vh] overflow-y-auto pr-1">
        {/* Explicit Content */}
        <div className="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-3">
          <span
            className="w-28 shrink-0 text-xs font-medium"
            style={{ color: theme.mutedForeground }}
          >
            Explicit Content
          </span>
          <div className="flex flex-wrap items-center gap-1.5">
            <FilterChip
              label="Hide"
              active={filter.explicit === "hide"}
              theme={theme}
              onClick={() => onFilterChange({ explicit: "hide" }, true)}
            />
            <FilterChip
              label="Show"
              active={filter.explicit === "show"}
              theme={theme}
              onClick={() => onFilterChange({ explicit: "show" }, true)}
            />
          </div>
        </div>

        {/* Genre */}
        <div className="flex flex-col sm:flex-row sm:items-start gap-1.5 sm:gap-3">
          <span
            className="w-28 shrink-0 text-xs font-medium sm:pt-1"
            style={{ color: theme.mutedForeground }}
          >
            Genre
          </span>
          <div className="flex flex-wrap items-center gap-1.5">
            {GENRE_OPTIONS.map((opt) => (
              <FilterChip
                key={opt.value}
                label={opt.label}
                active={filter.genre === opt.value}
                theme={theme}
                onClick={() => onFilterChange({ genre: opt.value }, true)}
              />
            ))}
          </div>
        </div>

        {/* Language */}
        <div className="flex flex-col sm:flex-row sm:items-start gap-1.5 sm:gap-3">
          <span
            className="w-28 shrink-0 text-xs font-medium sm:pt-1"
            style={{ color: theme.mutedForeground }}
          >
            Language
          </span>
          <div className="flex flex-wrap items-center gap-1.5">
            {LANGUAGE_OPTIONS.map((opt) => (
              <FilterChip
                key={opt.value}
                label={opt.label}
                active={filter.language === opt.value}
                theme={theme}
                onClick={() => onFilterChange({ language: opt.value }, true)}
              />
            ))}
          </div>
        </div>

        {/* Extra */}
        <div className="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-3">
          <span
            className="w-28 shrink-0 text-xs font-medium"
            style={{ color: theme.mutedForeground }}
          >
            Extra
          </span>
          <div className="flex flex-wrap items-center gap-1.5">
            <FilterChip
              label="Has Video"
              active={filter.hasVideo}
              theme={theme}
              onClick={() => onFilterChange({ hasVideo: !filter.hasVideo }, true)}
            />
            <FilterChip
              label="Has Storyboard"
              active={filter.hasStoryboard}
              theme={theme}
              onClick={() => onFilterChange({ hasStoryboard: !filter.hasStoryboard }, true)}
            />
            <FilterChip
              label="Spotlight"
              active={filter.spotlight}
              theme={theme}
              onClick={() => onFilterChange({ spotlight: !filter.spotlight }, true)}
            />
            <FilterChip
              label="Featured Artist"
              active={filter.featuredOnly}
              theme={theme}
              onClick={() => onFilterChange({ featuredOnly: !filter.featuredOnly }, true)}
            />
          </div>
        </div>

        <Separator />

        {/* Beatmap Difficulty & Stat Ranges */}
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-2.5">
          <ScrubbableNumberInput
            label="Min Stars (★)"
            value={filter.minStars}
            placeholder="0.0"
            min={0}
            max={15}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ minStars: val })}
          />
          <ScrubbableNumberInput
            label="Max Stars (★)"
            value={filter.maxStars}
            placeholder="15.0"
            min={0}
            max={15}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ maxStars: val })}
          />
          <ScrubbableNumberInput
            label="Min BPM"
            value={filter.minBpm}
            placeholder="0"
            min={0}
            max={500}
            step={10}
            precision={0}
            theme={theme}
            onChange={(val) => onFilterChange({ minBpm: val })}
          />
          <ScrubbableNumberInput
            label="Max BPM"
            value={filter.maxBpm}
            placeholder="500"
            min={0}
            max={500}
            step={10}
            precision={0}
            theme={theme}
            onChange={(val) => onFilterChange({ maxBpm: val })}
          />
          <ScrubbableNumberInput
            label="Min AR"
            value={filter.minAr}
            placeholder="0.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ minAr: val })}
          />
          <ScrubbableNumberInput
            label="Max AR"
            value={filter.maxAr}
            placeholder="10.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ maxAr: val })}
          />
          <ScrubbableNumberInput
            label="Min CS"
            value={filter.minCs}
            placeholder="0.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ minCs: val })}
          />
          <ScrubbableNumberInput
            label="Max CS"
            value={filter.maxCs}
            placeholder="10.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ maxCs: val })}
          />
          <ScrubbableNumberInput
            label="Min OD"
            value={filter.minOd}
            placeholder="0.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ minOd: val })}
          />
          <ScrubbableNumberInput
            label="Max OD"
            value={filter.maxOd}
            placeholder="10.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ maxOd: val })}
          />
          <ScrubbableNumberInput
            label="Min HP"
            value={filter.minHp}
            placeholder="0.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ minHp: val })}
          />
          <ScrubbableNumberInput
            label="Max HP"
            value={filter.maxHp}
            placeholder="10.0"
            min={0}
            max={10}
            step={0.5}
            precision={1}
            theme={theme}
            onChange={(val) => onFilterChange({ maxHp: val })}
          />
          <ScrubbableNumberInput
            label="Min Len (s)"
            value={filter.minLength}
            placeholder="0"
            min={0}
            max={3600}
            step={15}
            precision={0}
            theme={theme}
            onChange={(val) => onFilterChange({ minLength: val })}
          />
          <ScrubbableNumberInput
            label="Max Len (s)"
            value={filter.maxLength}
            placeholder="3600"
            min={0}
            max={3600}
            step={15}
            precision={0}
            theme={theme}
            onChange={(val) => onFilterChange({ maxLength: val })}
          />
        </div>
      </div>
    </div>
  );
});

const BeatmapGrid = memo(function BeatmapGrid({
  beatmaps,
  loading,
  loadingMore,
  hasMore,
  theme,
  playingSetId,
  downloadingSetIds,
  favoriteIds,
  noVideo,
  onLoadMore,
  onTogglePlay,
  onToggleFavorite,
  onDownload,
}: {
  beatmaps: BeatmapsetItem[];
  loading: boolean;
  loadingMore: boolean;
  hasMore: boolean;
  theme: Theme;
  playingSetId: number | null;
  downloadingSetIds: Set<number>;
  favoriteIds: Set<number>;
  noVideo: boolean;
  onLoadMore?: () => void;
  onTogglePlay: (set: BeatmapsetItem) => void;
  onToggleFavorite: (id: number) => void;
  onDownload: (set: BeatmapsetItem, noVideo: boolean) => void;
}) {
  const scrollContainerRef = useRef<HTMLDivElement | null>(null);
  const [openDiffsSetId, setOpenDiffsSetId] = useState<number | null>(null);

  const resolvedOpenDiffsSetId = useMemo(
    () =>
      openDiffsSetId !== null && beatmaps.some((b) => b.id === openDiffsSetId)
        ? openDiffsSetId
        : null,
    [openDiffsSetId, beatmaps],
  );

  const handleOpenDiffs = useCallback((id: number) => {
    setOpenDiffsSetId(id);
  }, []);

  const handleCloseDiffs = useCallback((id: number) => {
    setOpenDiffsSetId((curr) => (curr === id ? null : curr));
  }, []);

  const handleNearEnd = useCallback(() => {
    if (hasMore && !loading && !loadingMore) {
      onLoadMore?.();
    }
  }, [hasMore, loading, loadingMore, onLoadMore]);

  const { columns, totalHeight, visibleRows } = useVirtualGrid({
    items: beatmaps,
    containerRef: scrollContainerRef,
    rowHeight: 128,
    overscan: 2,
    onNearEnd: handleNearEnd,
  });

  return (
    <div ref={scrollContainerRef} className="flex-1 min-h-0 overflow-y-auto pr-1">
      {loading && beatmaps.length === 0 ? (
        <div className="flex flex-col items-center justify-center h-64 gap-3 opacity-60">
          <Icon name="refresh" size={28} className="animate-spin" />
          <p className="text-sm font-medium">Fetching beatmaps from mirror...</p>
        </div>
      ) : beatmaps.length === 0 ? (
        <div className="flex flex-col items-center justify-center h-64 gap-2 opacity-50">
          <Icon name="music" size={36} />
          <p className="text-sm">No beatmaps found. Try another search or filter.</p>
        </div>
      ) : (
        <>
          <div
            className={`relative w-full transition-opacity duration-150 ${
              loading ? "opacity-65" : "opacity-100"
            }`}
            style={{ height: totalHeight }}
          >
            {visibleRows.map((row) => {
              let activeDiffSetId: number | null = null;
              let activePlayingSetId: number | null = null;
              let dlMask = 0;
              let favMask = 0;
              for (let i = 0; i < row.endIdx - row.startIdx; i++) {
                const id = beatmaps[row.startIdx + i].id;
                if (id === resolvedOpenDiffsSetId) activeDiffSetId = id;
                if (id === playingSetId) activePlayingSetId = id;
                if (downloadingSetIds.has(id)) dlMask |= 1 << i;
                if (favoriteIds.has(id)) favMask |= 1 << i;
              }

              return (
                <BeatmapRow
                  key={row.rowIndex}
                  items={beatmaps}
                  startIdx={row.startIdx}
                  endIdx={row.endIdx}
                  top={row.top}
                  columns={columns}
                  theme={theme}
                  noVideo={noVideo}
                  activeDiffSetId={activeDiffSetId}
                  activePlayingSetId={activePlayingSetId}
                  dlMask={dlMask}
                  favMask={favMask}
                  onOpenDiffs={handleOpenDiffs}
                  onCloseDiffs={handleCloseDiffs}
                  onTogglePlay={onTogglePlay}
                  onToggleFavorite={onToggleFavorite}
                  onDownload={onDownload}
                />
              );
            })}
          </div>
          <div
            className="flex items-center justify-center py-6 text-xs"
            style={{ color: theme.mutedForeground }}
          >
            {loadingMore ? (
              <span className="inline-flex items-center gap-2 opacity-80">
                <Icon name="refresh" size={14} className="animate-spin" />
                <span>Loading more beatmaps...</span>
              </span>
            ) : !hasMore ? (
              <span className="opacity-50">End of results</span>
            ) : null}
          </div>
        </>
      )}
    </div>
  );
});

const BeatmapRow = memo(function BeatmapRow({
  items,
  startIdx,
  endIdx,
  top,
  columns,
  theme,
  noVideo,
  activeDiffSetId,
  activePlayingSetId,
  dlMask,
  favMask,
  onOpenDiffs,
  onCloseDiffs,
  onTogglePlay,
  onToggleFavorite,
  onDownload,
}: {
  items: BeatmapsetItem[];
  startIdx: number;
  endIdx: number;
  top: number;
  columns: number;
  theme: Theme;
  noVideo: boolean;
  activeDiffSetId: number | null;
  activePlayingSetId: number | null;
  dlMask: number;
  favMask: number;
  onOpenDiffs: (id: number) => void;
  onCloseDiffs: (id: number) => void;
  onTogglePlay: (set: BeatmapsetItem) => void;
  onToggleFavorite: (id: number) => void;
  onDownload: (set: BeatmapsetItem, noVideo: boolean) => void;
}) {
  const isRowActive = activeDiffSetId !== null;
  const rowCards = [];
  for (let i = startIdx; i < endIdx; i++) {
    const bit = 1 << (i - startIdx);
    const set = items[i];
    rowCards.push(
      <BeatmapCard
        key={set.id}
        set={set}
        theme={theme}
        showDiffs={activeDiffSetId === set.id}
        onOpenDiffs={onOpenDiffs}
        onCloseDiffs={onCloseDiffs}
        isPlaying={activePlayingSetId === set.id}
        isDownloading={(dlMask & bit) !== 0}
        isFav={(favMask & bit) !== 0}
        noVideo={noVideo}
        onTogglePlay={onTogglePlay}
        onToggleFavorite={onToggleFavorite}
        onDownload={onDownload}
      />,
    );
  }

  return (
    <div
      className={`absolute top-0 left-0 right-0 grid gap-3.5 ${
        columns === 3 ? "grid-cols-3" : columns === 2 ? "grid-cols-2" : "grid-cols-1"
      }`}
      style={{
        transform: `translate3d(0, ${top}px, 0)`,
        height: 114,
        contain: isRowActive ? "layout style" : "layout style paint",
        zIndex: isRowActive ? 50 : undefined,
      }}
    >
      {rowCards}
    </div>
  );
});

// Pure CSS hover card (zero React state on hover, zero backdrop-blur, zero shadow/width reflow)
const BeatmapCard = memo(
  function BeatmapCard({
    set,
    theme,
    showDiffs,
    onOpenDiffs,
    onCloseDiffs,
    isPlaying,
    isDownloading,
    isFav,
    noVideo,
    onTogglePlay,
    onToggleFavorite,
    onDownload,
  }: {
    set: BeatmapsetItem;
    theme: Theme;
    showDiffs: boolean;
    onOpenDiffs: (id: number) => void;
    onCloseDiffs: (id: number) => void;
    isPlaying: boolean;
    isDownloading: boolean;
    isFav: boolean;
    noVideo: boolean;
    onTogglePlay: (set: BeatmapsetItem) => void;
    onToggleFavorite: (id: number) => void;
    onDownload: (set: BeatmapsetItem, noVideo: boolean) => void;
  }) {
    const diffs = set.difficulties || [];
    const statusStyle = getStatusStyle(set.status);
    const primaryMode = diffs.length > 0 ? diffs[0].mode : 0;

    const bottomBg = theme.card;
    const topBg = theme.secondary;
    const drawerBg = theme.card;
    const textTitle = theme.foreground;
    const textSub = theme.mutedForeground;
    const textMuted = theme.mutedForeground;

    return (
      <div
        onMouseLeave={showDiffs ? () => onCloseDiffs(set.id) : undefined}
        className={`group/card relative select-none ${showDiffs ? "z-50" : ""}`}
      >
        {/* Outer Container (forms the right dock lip via bottomBg, no borders/outlines) */}
        <div
          className={`relative flex items-stretch h-[114px] overflow-hidden ${
            showDiffs ? "rounded-t-2xl rounded-b-none" : "rounded-2xl"
          }`}
          style={{
            background: bottomBg,
          }}
        >
          {/* Front Card Body */}
          <div
            className={`flex-1 min-w-0 flex items-stretch overflow-hidden ${
              showDiffs ? "rounded-tl-2xl rounded-tr-xl" : "rounded-l-2xl rounded-r-xl"
            }`}
            style={{ background: topBg }}
          >
            {/* Left: Thumbnail Cover Image */}
            <div
              className="relative w-28 sm:w-32 shrink-0 overflow-hidden"
              style={{ background: theme.muted }}
            >
              <img
                src={set.coverUrl}
                alt={set.title}
                width={128}
                height={114}
                decoding="async"
                draggable={false}
                className="w-full h-full object-cover"
                onError={handleCoverError}
              />

              {/* Video Filmstrip Badge */}
              {set.hasVideo && (
                <div
                  className="absolute top-2 left-2 size-5 rounded-md flex items-center justify-center"
                  style={{
                    background: theme.background,
                    color: theme.foreground,
                    opacity: 0.9,
                  }}
                  title="Beatmap contains background video"
                >
                  <Icon name="film" size={11} />
                </div>
              )}

              {/* Audio Preview Play Button Overlay: pure CSS hover reveal (no backdrop-blur) */}
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  onTogglePlay(set);
                }}
                title={isPlaying ? "Pause Audio Preview" : "Play Audio Preview"}
                className={`absolute inset-0 flex items-center justify-center transition-opacity duration-150 cursor-pointer ${
                  isPlaying
                    ? "opacity-100 pointer-events-auto"
                    : "opacity-0 pointer-events-none group-hover/card:opacity-100 group-hover/card:pointer-events-auto group-focus-within/card:opacity-100 group-focus-within/card:pointer-events-auto"
                }`}
                style={{
                  background: isPlaying ? "transparent" : "rgba(0, 0, 0, 0.35)",
                }}
              >
                <div
                  className="size-9 rounded-full flex items-center justify-center"
                  style={{
                    background: isPlaying ? theme.primary : theme.background,
                    color: isPlaying ? theme.primaryForeground : theme.foreground,
                  }}
                >
                  <Icon name={isPlaying ? "pause" : "play"} size={16} />
                </div>
              </button>
            </div>

            {/* Middle Info Column */}
            <div className="flex-1 py-3 px-3.5 flex flex-col justify-between min-w-0 pr-2">
              <div className="flex flex-col gap-0.5">
                <h3
                  className="font-bold text-sm sm:text-[15px] leading-tight truncate"
                  style={{ color: textTitle }}
                  title={set.title}
                >
                  {set.title}
                </h3>

                <p
                  className="text-xs truncate leading-tight"
                  style={{ color: textSub }}
                  title={`by ${set.artist} • mapped by ${set.creator}`}
                >
                  <span className="font-medium">by {set.artist}</span>{" "}
                  <span className="opacity-40">•</span>{" "}
                  <span className="opacity-75">mapped by</span>{" "}
                  <span className="font-medium opacity-95">{set.creator}</span>
                </p>

                <div
                  className="flex items-center gap-2.5 text-[11px] leading-tight pt-0.5"
                  style={{ color: textMuted }}
                >
                  <span className="flex items-center gap-1" title="Total plays">
                    <Icon name="play" size={11} className="opacity-70" />
                    <span>{formatNumber(set.playCount)}</span>
                  </span>
                  <span className="flex items-center gap-1" title="Favourites">
                    <Icon name="heart" size={11} className="opacity-70" />
                    <span>{formatNumber(set.favourites)}</span>
                  </span>
                  {set.date && (
                    <span className="flex items-center gap-1" title="Approved / Updated date">
                      <Icon name="check" size={11} className="opacity-70" />
                      <span>{set.date}</span>
                    </span>
                  )}
                  <span className="opacity-30">•</span>
                  <span className="opacity-80">{Math.round(set.bpm)} BPM</span>
                </div>
              </div>

              {/* Bottom: Status Badge + Official osu! Mode Icon + Difficulty Pills */}
              <div className="flex items-center gap-2">
                <span
                  className="w-[78px] h-5 rounded-full text-[10px] font-black tracking-wider uppercase shrink-0 flex items-center justify-center text-center"
                  style={{
                    background: statusStyle.bg,
                    color: statusStyle.text,
                  }}
                >
                  {set.status}
                </span>

                <div
                  onMouseEnter={() => onOpenDiffs(set.id)}
                  onClick={() => (showDiffs ? onCloseDiffs(set.id) : onOpenDiffs(set.id))}
                  className="flex items-center gap-1.5 py-0.5 px-1.5 rounded-lg hover:bg-accent/40 transition-colors cursor-pointer"
                  title="Hover to view difficulties"
                >
                  <span style={{ color: textMuted }}>
                    <OsuModeIcon mode={primaryMode} size={16} />
                  </span>

                  <div className="flex items-center gap-1">
                    {diffs.slice(0, 10).map((d) => (
                      <span
                        key={d.id}
                        className="w-1.5 sm:w-2 h-3.5 rounded-full"
                        style={{ background: getStarColor(d.starRating) }}
                        title={`${d.version} (${d.starRating.toFixed(2)}★)`}
                      />
                    ))}
                    {diffs.length > 10 && (
                      <span
                        className="text-[10px] font-semibold pl-0.5"
                        style={{ color: textMuted }}
                      >
                        +{diffs.length - 10}
                      </span>
                    )}
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Static 14px right lip spacer (zero width reflow on hover) */}
          <div className="w-3.5 shrink-0" aria-hidden="true" />

          {/* Compositor-only sliding right action dock (translateX + opacity) */}
          <div
            className={`absolute inset-y-0 right-0 z-20 w-8 py-3 px-1 flex flex-col items-center justify-between transition-[transform,opacity] duration-150 ease-out ${
              showDiffs
                ? "translate-x-0 opacity-100 pointer-events-auto"
                : "translate-x-4 opacity-0 pointer-events-none group-hover/card:translate-x-0 group-hover/card:opacity-100 group-hover/card:pointer-events-auto group-focus-within/card:translate-x-0 group-focus-within/card:opacity-100 group-focus-within/card:pointer-events-auto"
            }`}
            style={{ background: bottomBg }}
          >
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                onToggleFavorite(set.id);
              }}
              className={`size-6 rounded-md flex items-center justify-center transition-colors duration-150 cursor-pointer ${
                isFav ? "text-pink-500 bg-pink-500/15" : "hover:text-pink-400 hover:bg-accent"
              }`}
              style={!isFav ? { color: textMuted } : undefined}
              title={isFav ? "Favorited" : "Add to favorites"}
            >
              <Icon name={isFav ? "heartFilled" : "heart"} size={14} />
            </button>

            <button
              type="button"
              disabled={isDownloading}
              onClick={(e) => {
                e.stopPropagation();
                onDownload(set, noVideo);
              }}
              className="size-6 rounded-md flex items-center justify-center transition-colors duration-150 cursor-pointer disabled:opacity-50 hover:bg-accent"
              style={{ color: textMuted }}
              title={
                isDownloading
                  ? "Downloading..."
                  : noVideo
                    ? "Download (No Video)"
                    : "Download Beatmap"
              }
            >
              <Icon
                name={isDownloading ? "refresh" : "download"}
                size={14}
                className={isDownloading ? "animate-spin" : ""}
              />
            </button>
          </div>
        </div>

        {/* Floating Difficulty Drawer (no border/outline, matches top separator line inside) */}
        {showDiffs && (
          <div
            className="absolute top-full left-0 right-0 z-50 rounded-b-2xl px-4 py-3 shadow-lg"
            style={{
              background: drawerBg,
              animation: "dosumaDrawerIn 0.12s ease-out forwards",
            }}
          >
            <div
              className="flex items-center justify-between pb-2 text-[11px]"
              style={{ color: textMuted }}
            >
              <span className="font-semibold" style={{ color: theme.foreground }}>
                Difficulties ({diffs.length})
              </span>
              {set.date && (
                <span
                  className="text-[10px] px-2 py-0.5 rounded"
                  style={{
                    background: theme.muted,
                    color: textMuted,
                  }}
                >
                  {set.date}
                </span>
              )}
            </div>
            <Separator className="mb-2" />

            <div className="flex flex-col gap-1.5 max-h-56 overflow-y-auto pr-1">
              {diffs.map((d) => (
                <div
                  key={d.id}
                  className="flex items-center gap-2.5 py-1 px-2 rounded-lg hover:bg-accent transition-colors text-xs"
                >
                  <span style={{ color: textMuted }}>
                    <OsuModeIcon mode={d.mode} size={15} />
                  </span>

                  <span
                    className="px-2 py-0.5 rounded-full font-bold text-[11px] text-black shrink-0 min-w-[52px] text-center"
                    style={{ background: getStarColor(d.starRating) }}
                  >
                    ★ {d.starRating.toFixed(2)}
                  </span>

                  <span
                    className="font-medium truncate flex-1"
                    style={{ color: theme.foreground }}
                    title={d.version}
                  >
                    {d.version}
                  </span>

                  <div
                    className="flex items-center gap-2 text-[10px] shrink-0"
                    style={{ color: textMuted }}
                  >
                    <span>CS {d.cs.toFixed(1)}</span>
                    <span>AR {d.ar.toFixed(1)}</span>
                    <span>OD {d.od.toFixed(1)}</span>
                    <span>HP {d.hp.toFixed(1)}</span>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    );
  },
  (prev, next) => {
    return (
      prev.set === next.set &&
      prev.showDiffs === next.showDiffs &&
      prev.isPlaying === next.isPlaying &&
      prev.isDownloading === next.isDownloading &&
      prev.isFav === next.isFav &&
      prev.noVideo === next.noVideo &&
      prev.theme === next.theme &&
      prev.onTogglePlay === next.onTogglePlay &&
      prev.onToggleFavorite === next.onToggleFavorite &&
      prev.onDownload === next.onDownload &&
      prev.onOpenDiffs === next.onOpenDiffs &&
      prev.onCloseDiffs === next.onCloseDiffs
    );
  },
);

function getStarColor(stars: number): string {
  if (stars < 2.0) return "#4fc0ff"; // Easy
  if (stars < 2.7) return "#4ff2a7"; // Normal
  if (stars < 4.0) return "#f6f05c"; // Hard
  if (stars < 5.3) return "#ff8543"; // Insane
  if (stars < 6.5) return "#ff4e69"; // Expert
  if (stars < 8.0) return "#a652ff"; // Master
  return "#1f1f1f"; // Ultra
}

function getStatusStyle(status: string): { bg: string; text: string } {
  const s = status.toLowerCase();
  switch (s) {
    case "ranked":
    case "approved":
      return { bg: "#85e838", text: "#0d2600" };
    case "loved":
      return { bg: "#ff66ab", text: "#2b0014" };
    case "qualified":
      return { bg: "#4fc0ff", text: "#001e33" };
    case "pending":
    case "wip":
      return { bg: "#ffd042", text: "#2e2000" };
    case "graveyard":
    default:
      return { bg: "#4a4e5a", text: "#ffffff" };
  }
}

function formatNumber(n: number | undefined): string {
  if (!n) return "0";
  if (n >= 1_000_000) return (n / 1_000_000).toFixed(1) + "M";
  if (n >= 1_000) return (n / 1_000).toFixed(1) + "k";
  return String(n);
}
