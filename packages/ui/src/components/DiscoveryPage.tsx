import { useState, useRef, useEffect, memo, useCallback } from "react";
import { AnimatePresence, motion } from "motion/react";
import { Icon } from "./Icon";
import { Button } from "./ui/button";
import { Separator } from "./ui/separator";
import { ScrubbableNumberInput } from "./ScrubbableNumberInput";
import { OsuModeIcon } from "./OsuModeIcon";
import { snappy } from "../motion";
import type { Theme } from "../theme";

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
  status: string; // all, ranked, loved, qualified, pending, graveyard
  minStars: number;
  maxStars: number;
  minBpm: number;
  maxBpm: number;
  noVideo: boolean;
}

// Lightweight, rock-solid virtual grid hook for silky smooth 60-120 FPS scrolling
function useVirtualGrid<T>({
  items,
  containerRef,
  rowHeight = 128,
  overscan = 2,
}: {
  items: T[];
  containerRef: React.RefObject<HTMLDivElement | null>;
  rowHeight?: number;
  overscan?: number;
}) {
  const [columns, setColumns] = useState(2);
  const [rowRange, setRowRange] = useState<[number, number]>([0, 10]);

  const stateRef = useRef({
    columns: 2,
    containerHeight: 800,
    scrollTop: 0,
    totalRows: 0,
    rowRange: [0, 10] as [number, number],
  });

  // Responsive columns and container dimensions via ResizeObserver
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

      const totalR = Math.ceil(items.length / cols);
      stateRef.current.totalRows = totalR;
      const sTop = el.scrollTop;
      const start = Math.max(0, Math.floor(sTop / rowHeight) - overscan);
      const end = Math.min(totalR, Math.ceil((sTop + height) / rowHeight) + overscan);
      stateRef.current.rowRange = [start, end];
      setRowRange([start, end]);
    };

    updateDimensions();

    const ro = new ResizeObserver(() => {
      updateDimensions();
    });
    ro.observe(el);

    return () => ro.disconnect();
  }, [containerRef, rowHeight, overscan, items.length]);

  // High-performance scroll listener: ONLY updates React state when row range changes
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    let rafId: number | null = null;
    const handleScroll = () => {
      if (rafId !== null) return;
      rafId = requestAnimationFrame(() => {
        rafId = null;
        const sTop = el.scrollTop;
        stateRef.current.scrollTop = sTop;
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
      });
    };

    el.addEventListener("scroll", handleScroll, { passive: true });
    return () => {
      el.removeEventListener("scroll", handleScroll);
      if (rafId !== null) cancelAnimationFrame(rafId);
    };
  }, [containerRef, rowHeight, overscan]);

  // Resync row range when items list changes
  useEffect(() => {
    const el = containerRef.current;
    const sTop = el ? el.scrollTop : 0;
    const height = stateRef.current.containerHeight;
    const cols = stateRef.current.columns;
    const totalR = Math.ceil(items.length / cols);
    stateRef.current.totalRows = totalR;

    const start = Math.max(0, Math.floor(sTop / rowHeight) - overscan);
    const end = Math.min(totalR, Math.ceil((sTop + height) / rowHeight) + overscan);
    stateRef.current.rowRange = [start, end];
    setRowRange([start, end]);
  }, [items, rowHeight, overscan, containerRef]);

  const totalRows = Math.ceil(items.length / columns);
  const totalHeight = totalRows * rowHeight;

  const [startRow, endRow] = rowRange;
  const visibleRows: { rowIndex: number; rowItems: T[]; top: number }[] = [];
  for (let r = startRow; r < endRow; r++) {
    const startIdx = r * columns;
    const endIdx = Math.min(items.length, startIdx + columns);
    visibleRows.push({
      rowIndex: r,
      rowItems: items.slice(startIdx, endIdx),
      top: r * rowHeight,
    });
  }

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
  filter,
  onFilterChange,
  onSearch,
  onDownload,
  playingSetId,
  onTogglePlay,
  downloadingSetIds,
}: {
  theme: Theme;
  beatmaps: BeatmapsetItem[];
  loading: boolean;
  filter: DiscoveryFilter;
  onFilterChange: (patch: Partial<DiscoveryFilter>) => void;
  onSearch: () => void;
  onDownload: (set: BeatmapsetItem, noVideo: boolean) => void;
  onDirectURI?: (uri: string) => void;
  playingSetId: number | null;
  onTogglePlay: (set: BeatmapsetItem) => void;
  downloadingSetIds: Set<number>;
}) {
  const [showAdvanced, setShowAdvanced] = useState(false);
  const scrollContainerRef = useRef<HTMLDivElement | null>(null);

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

  const modeButtons = [
    { label: "All Modes", value: -1 },
    { label: "osu!", value: 0 },
    { label: "Taiko", value: 1 },
    { label: "Catch", value: 2 },
    { label: "Mania", value: 3 },
  ];

  const statusButtons = [
    { label: "Ranked", value: "ranked" },
    { label: "Loved", value: "loved" },
    { label: "Qualified", value: "qualified" },
    { label: "All Status", value: "all" },
  ];

  // High-performance virtualization
  const { columns, totalHeight, visibleRows } = useVirtualGrid({
    items: beatmaps,
    containerRef: scrollContainerRef,
    rowHeight: 128,
    overscan: 2,
  });

  // Lifted difficulty drawer state: only 1 card drawer open at a time, 0 reflow of siblings
  const [openDiffsSetId, setOpenDiffsSetId] = useState<number | null>(null);

  const handleOpenDiffs = useCallback((id: number) => {
    setOpenDiffsSetId(id);
  }, []);

  const handleCloseDiffs = useCallback((id: number) => {
    setOpenDiffsSetId((curr) => (curr === id ? null : curr));
  }, []);

  return (
    <div className="flex flex-col h-full overflow-hidden p-6 gap-4">
      {/* Hardware-accelerated CSS keyframes for difficulty drawer */}
      <style>{`
        @keyframes dosumaDrawerIn {
          from { opacity: 0; transform: translateY(-4px); }
          to { opacity: 1; transform: translateY(0); }
        }
      `}</style>
      {/* Search Header Bar */}
      <div className="flex flex-col gap-3 shrink-0">
        <div className="flex items-center gap-3">
          <div className="relative flex-1">
            <span className="absolute left-3.5 top-1/2 -translate-y-1/2 opacity-50">
              <Icon name="search" size={18} color={theme.mutedForeground} />
            </span>
            <input
              type="text"
              placeholder="Search beatmap title, artist, or mapper..."
              value={filter.query}
              onChange={(e) => onFilterChange({ query: e.target.value })}
              onKeyDown={(e) => e.key === "Enter" && onSearch()}
              className="w-full h-11 pl-10 pr-4 rounded-xl text-sm outline-none transition-all placeholder:opacity-50 shadow-xs focus:ring-2 focus:ring-primary/40"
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
            variant="outline"
            onClick={() => setShowAdvanced(!showAdvanced)}
            className="h-11 px-4 rounded-xl shrink-0 flex items-center gap-2 shadow-xs transition-colors"
            style={{
              background: showAdvanced ? theme.accent : theme.secondary,
              color: showAdvanced ? theme.accentForeground : theme.foreground,
            }}
          >
            <Icon name="filter" size={16} />
            <span>Filters</span>
          </Button>
        </div>

        {/* Filter Pills & Toggles */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-0.5">
          {/* Modes */}
          <div className="flex items-center gap-1.5 overflow-x-auto py-0.5">
            {modeButtons.map((btn) => (
              <button
                key={btn.value}
                onClick={() => {
                  onFilterChange({ mode: btn.value });
                  onSearch();
                }}
                className="px-3.5 py-1.5 rounded-xl text-xs font-medium transition-all shadow-xs cursor-pointer"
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

          {/* Status & Video Toggle */}
          <div className="flex items-center gap-2">
            <div className="flex items-center gap-1">
              {statusButtons.map((btn) => (
                <button
                  key={btn.value}
                  onClick={() => {
                    onFilterChange({ status: btn.value });
                    onSearch();
                  }}
                  className="px-2.5 py-1 rounded-lg text-xs font-medium transition-all cursor-pointer"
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
              onClick={() => onFilterChange({ noVideo: !filter.noVideo })}
              title={
                filter.noVideo ? "Downloading without video (mini)" : "Downloading with full video"
              }
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs transition-colors shadow-xs cursor-pointer"
              style={{
                background: filter.noVideo ? theme.accent : theme.secondary,
                color: filter.noVideo ? theme.accentForeground : theme.mutedForeground,
              }}
            >
              <Icon name={filter.noVideo ? "videoOff" : "video"} size={14} />
              <span>{filter.noVideo ? "No Video" : "With Video"}</span>
            </button>
          </div>
        </div>

        {/* Animated Advanced Filter Drawer */}
        <AnimatePresence>
          {showAdvanced && (
            <motion.div
              initial={{ opacity: 0, height: 0, overflow: "hidden" }}
              animate={{ opacity: 1, height: "auto", overflow: "hidden" }}
              exit={{ opacity: 0, height: 0, overflow: "hidden" }}
              transition={snappy}
            >
              <div
                className="grid grid-cols-2 sm:grid-cols-4 gap-3.5 p-4 rounded-2xl shadow-xs"
                style={{ background: theme.card }}
              >
                <ScrubbableNumberInput
                  label="Min Stars (★)"
                  value={filter.minStars}
                  placeholder="0.0"
                  min={0}
                  max={12}
                  step={0.5}
                  precision={1}
                  theme={theme}
                  onChange={(val) => onFilterChange({ minStars: val })}
                />
                <ScrubbableNumberInput
                  label="Max Stars (★)"
                  value={filter.maxStars}
                  placeholder="10.0+"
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
                  placeholder="e.g. 160"
                  min={0}
                  max={400}
                  step={10}
                  precision={0}
                  theme={theme}
                  onChange={(val) => onFilterChange({ minBpm: val })}
                />
                <ScrubbableNumberInput
                  label="Max BPM"
                  value={filter.maxBpm}
                  placeholder="e.g. 240"
                  min={0}
                  max={500}
                  step={10}
                  precision={0}
                  theme={theme}
                  onChange={(val) => onFilterChange({ maxBpm: val })}
                />
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>

      <Separator className="my-0.5" />

      {/* Beatmaps Virtualized Viewport */}
      <div ref={scrollContainerRef} className="flex-1 min-h-0 overflow-y-auto pr-1">
        {loading ? (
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
          <div className="relative w-full pb-36" style={{ height: totalHeight }}>
            {visibleRows.map((row) => {
              const isRowActive = row.rowItems.some((s) => s.id === openDiffsSetId);
              return (
                <div
                  key={row.rowIndex}
                  className={`absolute left-0 right-0 grid gap-3.5 hover:z-50 ${
                    columns === 3 ? "grid-cols-3" : columns === 2 ? "grid-cols-2" : "grid-cols-1"
                  }`}
                  style={{
                    top: row.top,
                    height: 114,
                    zIndex: isRowActive ? 50 : undefined,
                  }}
                >
                  {row.rowItems.map((set) => (
                    <BeatmapCard
                      key={set.id}
                      set={set}
                      theme={theme}
                      showDiffs={openDiffsSetId === set.id}
                      onOpenDiffs={handleOpenDiffs}
                      onCloseDiffs={handleCloseDiffs}
                      isPlaying={playingSetId === set.id}
                      isDownloading={downloadingSetIds.has(set.id)}
                      isFav={favoriteIds.has(set.id)}
                      noVideo={filter.noVideo}
                      onTogglePlay={onTogglePlay}
                      onToggleFavorite={toggleFavorite}
                      onDownload={onDownload}
                    />
                  ))}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}

// Optimized Beatmap Card with Dynamic Right Dock and Theme Colors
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
    const [isHovered, setIsHovered] = useState(false);

    // Auto-close EVERYTHING when mouse leaves the card (or its floating drawer)
    const handleCardMouseLeave = () => {
      setIsHovered(false);
      onCloseDiffs(set.id);
    };

    const diffs = set.difficulties || [];
    const statusStyle = getStatusStyle(set.status);
    const primaryMode = diffs.length > 0 ? diffs[0].mode : 0;

    // Pure theme colors (Zero custom/hardcoded colors!)
    const bottomBg = theme.card;
    const topBg = theme.secondary;
    const drawerBg = theme.card;
    const textTitle = theme.foreground;
    const textSub = theme.mutedForeground;
    const textMuted = theme.mutedForeground;
    const borderColor = theme.border;

    return (
      <div
        onMouseEnter={() => setIsHovered(true)}
        onMouseLeave={handleCardMouseLeave}
        className={`relative select-none ${showDiffs ? "z-50" : isHovered ? "z-30" : "z-10"}`}
      >
        {/* Outer Container (Bottom background using theme.card, forms the right dock lip) */}
        <div
          className={`relative flex items-stretch h-[114px] transition-shadow duration-150 ${
            showDiffs
              ? "rounded-t-2xl rounded-b-none shadow-2xl"
              : "rounded-2xl shadow-xs hover:shadow-lg"
          }`}
          style={{
            background: bottomBg,
          }}
        >
          {/* Front Card Body (Top background using theme.secondary, sits over bottom layer) */}
          <div
            className={`flex-1 min-w-0 flex items-stretch overflow-hidden z-10 ${
              showDiffs ? "rounded-t-2xl rounded-b-none" : "rounded-2xl"
            }`}
            style={{ background: topBg }}
          >
            {/* Left: Thumbnail Cover Image (No card background image, only left side) */}
            <div
              className="relative w-28 sm:w-32 shrink-0 overflow-hidden"
              style={{ background: theme.muted }}
            >
              <img
                src={set.coverUrl}
                alt={set.title}
                loading="lazy"
                decoding="async"
                // @ts-expect-error fetchpriority attribute
                fetchpriority="low"
                className="w-full h-full object-cover"
                onError={(e) => {
                  (e.target as HTMLImageElement).src =
                    "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='400' height='200' fill='%23222'></svg>";
                }}
              />

              {/* Video Filmstrip Badge */}
              {set.hasVideo && (
                <div
                  className="absolute top-2 left-2 size-5 rounded-md flex items-center justify-center shadow-xs"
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

              {/* Audio Preview Play Button Overlay: appears on hover or when playing */}
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  onTogglePlay(set);
                }}
                title={isPlaying ? "Pause Audio Preview" : "Play Audio Preview"}
                className={`absolute inset-0 flex items-center justify-center transition-opacity duration-150 cursor-pointer ${
                  isPlaying
                    ? "opacity-100"
                    : isHovered
                      ? "opacity-100"
                      : "opacity-0 pointer-events-none"
                }`}
                style={{
                  background: isPlaying ? "transparent" : "rgba(0, 0, 0, 0.35)",
                }}
              >
                <div
                  className={`size-9 rounded-full flex items-center justify-center shadow-lg transition-transform hover:scale-105 active:scale-95 ${
                    isPlaying
                      ? "bg-primary text-primary-foreground"
                      : "backdrop-blur-xs opacity-90 hover:opacity-100"
                  }`}
                  style={
                    !isPlaying
                      ? {
                          background: theme.background,
                          color: theme.foreground,
                        }
                      : undefined
                  }
                >
                  <Icon name={isPlaying ? "pause" : "play"} size={16} />
                </div>
              </button>
            </div>

            {/* Middle Info Column: Balanced 12px top and bottom padding */}
            <div className="flex-1 py-3 px-3.5 flex flex-col justify-between min-w-0 pr-2">
              <div className="flex flex-col gap-0.5">
                {/* Title */}
                <h3
                  className="font-bold text-sm sm:text-[15px] leading-tight truncate"
                  style={{ color: textTitle }}
                  title={set.title}
                >
                  {set.title}
                </h3>

                {/* Artist & Mapper */}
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

                {/* Map Statistics: ALWAYS SHOWS in both hovered and unhovered states! */}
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
                {/* Status Pill - Fixed uniform width so all badges align identically */}
                <span
                  className="w-[78px] h-5 rounded-full text-[10px] font-black tracking-wider uppercase shrink-0 flex items-center justify-center text-center shadow-xs"
                  style={{
                    background: statusStyle.bg,
                    color: statusStyle.text,
                  }}
                >
                  {set.status}
                </span>

                {/* Official osu! Mode Icon + Difficulty Pills Row (Hover to open floating drawer) */}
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
                        className="w-1.5 sm:w-2 h-3.5 rounded-full transition-transform hover:scale-130 shadow-xs"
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

          {/* Right Dock Area: w-3.5 (14px) when unhovered, expands snugly to w-8 (32px) on hover */}
          <div
            className={`shrink-0 flex flex-col items-center justify-between py-3 rounded-r-2xl transition-[width] duration-150 ease-out overflow-hidden ${
              isHovered ? "w-8 px-1" : "w-3.5 px-0"
            }`}
          >
            {/* Heart Favorite Button */}
            <button
              onClick={(e) => {
                e.stopPropagation();
                onToggleFavorite(set.id);
              }}
              tabIndex={isHovered ? 0 : -1}
              aria-hidden={!isHovered}
              className={`size-6 rounded-md flex items-center justify-center transition-all duration-150 cursor-pointer ${
                isHovered
                  ? "opacity-100 pointer-events-auto scale-100"
                  : "opacity-0 pointer-events-none scale-75"
              } ${isFav ? "text-pink-500 bg-pink-500/15" : "hover:text-pink-400 hover:bg-accent"}`}
              style={!isFav ? { color: textMuted } : undefined}
              title={isFav ? "Favorited" : "Add to favorites"}
            >
              <Icon name={isFav ? "heartFilled" : "heart"} size={14} />
            </button>

            {/* Download Button */}
            <button
              disabled={isDownloading}
              tabIndex={isHovered ? 0 : -1}
              aria-hidden={!isHovered}
              onClick={(e) => {
                e.stopPropagation();
                onDownload(set, noVideo);
              }}
              className={`size-6 rounded-md flex items-center justify-center transition-all duration-150 cursor-pointer disabled:opacity-50 hover:bg-accent ${
                isHovered
                  ? "opacity-100 pointer-events-auto scale-100"
                  : "opacity-0 pointer-events-none scale-75"
              }`}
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

        {/* FLOATING Difficulty Drawer - Pure CSS hardware-accelerated slide-in (0 Framer Motion overhead) */}
        {showDiffs && (
          <div
            className="absolute top-full left-0 right-0 z-50 rounded-b-2xl shadow-2xl px-4 py-3"
            style={{
              background: drawerBg,
              animation: "dosumaDrawerIn 0.12s ease-out forwards",
            }}
          >
            {/* Header: Difficulties count & Date */}
            <div
              className="flex items-center justify-between pb-2 text-[11px] border-b mb-2"
              style={{
                color: textMuted,
                borderColor: borderColor,
              }}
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

            {/* Difficulties List */}
            <div className="flex flex-col gap-1.5 max-h-56 overflow-y-auto pr-1">
              {diffs.map((d) => (
                <div
                  key={d.id}
                  className="flex items-center gap-2.5 py-1 px-2 rounded-lg hover:bg-accent transition-colors text-xs"
                >
                  {/* Official osu! Mode Icon for this specific difficulty */}
                  <span style={{ color: textMuted }}>
                    <OsuModeIcon mode={d.mode} size={15} />
                  </span>

                  {/* Star Rating Pill */}
                  <span
                    className="px-2 py-0.5 rounded-full font-bold text-[11px] text-black shrink-0 min-w-[52px] text-center shadow-xs"
                    style={{ background: getStarColor(d.starRating) }}
                  >
                    ★ {d.starRating.toFixed(2)}
                  </span>

                  {/* Difficulty Name */}
                  <span
                    className="font-medium truncate flex-1"
                    style={{ color: theme.foreground }}
                    title={d.version}
                  >
                    {d.version}
                  </span>

                  {/* Mini specs */}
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
      prev.set.id === next.set.id &&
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
