import { useState, memo, useCallback } from "react";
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

  return (
    <div className="flex flex-col h-full overflow-hidden p-6 gap-4">
      {/* Search Header Bar */}
      <div className="flex flex-col gap-3">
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

      {/* Beatmaps Grid View (2-Column Grid on standard windows) */}
      <div className="flex-1 min-h-0 overflow-y-auto pr-1">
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
          <div className="grid grid-cols-1 min-[680px]:grid-cols-2 gap-3 pb-6">
            {beatmaps.map((set) => (
              <BeatmapCard
                key={set.id}
                set={set}
                theme={theme}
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
        )}
      </div>
    </div>
  );
}

// Optimized & Memoized Beatmap Card component
const BeatmapCard = memo(function BeatmapCard({
  set,
  theme,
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
  isPlaying: boolean;
  isDownloading: boolean;
  isFav: boolean;
  noVideo: boolean;
  onTogglePlay: (set: BeatmapsetItem) => void;
  onToggleFavorite: (id: number) => void;
  onDownload: (set: BeatmapsetItem, noVideo: boolean) => void;
}) {
  const [isHovered, setIsHovered] = useState(false);
  const [showDiffs, setShowDiffs] = useState(false);

  // Auto-close EVERYTHING when mouse leaves the card
  const handleCardMouseLeave = () => {
    setIsHovered(false);
    setShowDiffs(false);
  };

  const diffs = set.difficulties || [];
  const statusStyle = getStatusStyle(set.status);
  const primaryMode = diffs.length > 0 ? diffs[0].mode : 0;

  return (
    <div
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={handleCardMouseLeave}
      className={`group relative flex flex-col rounded-2xl overflow-hidden shadow-xs transition-shadow duration-150 select-none border-0 ${
        showDiffs ? "ring-2 ring-primary/40 shadow-xl" : "hover:shadow-lg"
      }`}
      style={{
        background: theme.card,
        contentVisibility: "auto",
        containIntrinsicSize: "0 108px",
      }}
    >
      {/* Background Banner with ZERO blur filters to guarantee 60-120fps scrolling */}
      <div
        className="absolute inset-0 bg-cover bg-center opacity-15 pointer-events-none"
        style={{ backgroundImage: `url(${set.coverUrl})` }}
      />
      <div
        className="absolute inset-0 pointer-events-none"
        style={{
          background:
            "linear-gradient(90deg, rgba(16,19,25,0.96) 0%, rgba(16,19,25,0.86) 50%, rgba(16,19,25,0.96) 100%)",
        }}
      />

      {/* Main Horizontal Card Row */}
      <div className="relative z-10 flex items-stretch min-h-[96px]">
        {/* Left Cover Thumbnail */}
        <div className="relative w-28 sm:w-32 shrink-0 overflow-hidden bg-black/50">
          <img
            src={set.coverUrl}
            alt={set.title}
            loading="lazy"
            className="w-full h-full object-cover"
            onError={(e) => {
              (e.target as HTMLImageElement).src =
                "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='400' height='200' fill='%23111'></svg>";
            }}
          />

          {/* Video Filmstrip Badge */}
          {set.hasVideo && (
            <div
              className="absolute top-2 left-2 size-5.5 rounded-md bg-black/85 flex items-center justify-center text-white/90 shadow-sm"
              title="Beatmap contains background video"
            >
              <Icon name="film" size={12} />
            </div>
          )}

          {/* Audio Preview Play Button Overlay: only shows when card is hovered or playing */}
          <button
            onClick={(e) => {
              e.stopPropagation();
              onTogglePlay(set);
            }}
            title={isPlaying ? "Pause Audio Preview" : "Play Audio Preview"}
            className={`absolute inset-0 flex items-center justify-center bg-black/50 transition-opacity duration-150 cursor-pointer ${
              isPlaying
                ? "opacity-100"
                : isHovered
                  ? "opacity-100"
                  : "opacity-0 pointer-events-none"
            }`}
          >
            <div
              className={`size-9 rounded-full flex items-center justify-center text-white shadow-lg transition-transform hover:scale-105 active:scale-95 ${
                isPlaying ? "bg-primary text-primary-foreground" : "bg-white/30 hover:bg-white/40"
              }`}
            >
              <Icon name={isPlaying ? "pause" : "play"} size={16} />
            </div>
          </button>
        </div>

        {/* Middle Info Column */}
        <div className="flex-1 p-3 flex flex-col justify-between min-w-0 pr-1">
          <div>
            {/* Title */}
            <h3
              className="font-bold text-sm sm:text-base leading-tight text-white truncate"
              title={set.title}
            >
              {set.title}
            </h3>

            {/* Artist & Mapper */}
            <p
              className="text-xs text-white/80 truncate mt-0.5"
              title={`by ${set.artist} • mapped by ${set.creator}`}
            >
              <span className="font-medium">by {set.artist}</span>{" "}
              <span className="text-white/40">•</span>{" "}
              <span className="text-white/60">mapped by</span>{" "}
              <span className="text-white/95 font-medium">{set.creator}</span>
            </p>

            {/* Stats Row: only appears when hovered, matching Image 2 */}
            <div
              className={`flex items-center gap-2.5 text-[11px] text-white/70 overflow-hidden transition-all duration-150 ${
                isHovered ? "h-4.5 opacity-100 mt-1" : "h-0 opacity-0 mt-0 pointer-events-none"
              }`}
            >
              <span className="flex items-center gap-1" title="Total plays">
                <Icon name="play" size={11} className="text-white/60" />
                <span>{formatNumber(set.playCount)}</span>
              </span>
              <span className="flex items-center gap-1" title="Favourites">
                <Icon name="heart" size={11} className="text-white/60" />
                <span>{formatNumber(set.favourites)}</span>
              </span>
              {set.date && (
                <span className="flex items-center gap-1" title="Approved / Updated date">
                  <Icon name="check" size={11} className="text-white/60" />
                  <span>{set.date}</span>
                </span>
              )}
              <span className="text-white/30">•</span>
              <span className="text-white/60">{Math.round(set.bpm)} BPM</span>
            </div>
          </div>

          {/* Status Badge + Official osu! Mode Icon + Difficulty Pills */}
          <div className="flex items-center gap-2 mt-1.5 pt-0.5">
            {/* Status Pill */}
            <span
              className="px-2.5 py-0.5 rounded-full text-[10px] font-black tracking-wider uppercase shrink-0 shadow-xs"
              style={{
                background: statusStyle.bg,
                color: statusStyle.text,
              }}
            >
              {set.status}
            </span>

            {/* Official osu! Mode Icon (e.g. Taiko, Standard, Catch, Mania) */}
            <OsuModeIcon mode={primaryMode} size={18} className="text-white/85" />

            {/* Difficulty Pills Row */}
            <div
              onMouseEnter={() => setShowDiffs(true)}
              onClick={() => setShowDiffs((prev) => !prev)}
              className="flex items-center gap-1 py-1 px-1.5 rounded-lg hover:bg-white/10 transition-colors cursor-pointer"
              title="Hover to view difficulties"
            >
              {diffs.slice(0, 10).map((d) => (
                <span
                  key={d.id}
                  className="w-1.5 sm:w-2 h-3.5 sm:h-4 rounded-full transition-transform hover:scale-130 shadow-xs"
                  style={{ background: getStarColor(d.starRating) }}
                  title={`${d.version} (${d.starRating.toFixed(2)}★)`}
                />
              ))}
              {diffs.length > 10 && (
                <span className="text-[10px] text-white/70 font-semibold pl-0.5">
                  +{diffs.length - 10}
                </span>
              )}
            </div>
          </div>
        </div>

        {/* Right Action Column: HIDDEN when not hovered, exactly matching Image 1! */}
        <div
          className={`flex flex-col items-center justify-between p-2.5 shrink-0 transition-opacity duration-150 ${
            isHovered ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
          }`}
        >
          {/* Heart Favorite Button */}
          <button
            onClick={() => onToggleFavorite(set.id)}
            className={`size-8 rounded-lg flex items-center justify-center transition-all cursor-pointer ${
              isFav
                ? "text-pink-500 hover:text-pink-400 bg-pink-500/10"
                : "text-white/40 hover:text-pink-400 hover:bg-white/10"
            }`}
            title={isFav ? "Favorited" : "Add to favorites"}
          >
            <Icon name={isFav ? "heartFilled" : "heart"} size={16} />
          </button>

          {/* Download Button */}
          <button
            disabled={isDownloading}
            onClick={() => onDownload(set, noVideo)}
            className="size-9 rounded-xl flex items-center justify-center bg-white/10 hover:bg-white/20 text-white transition-all shadow-xs hover:scale-105 active:scale-95 disabled:opacity-50 cursor-pointer"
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
              size={18}
              className={isDownloading ? "animate-spin" : ""}
            />
          </button>
        </div>
      </div>

      {/* Expanded Difficulty Drawer: opens on hover, auto-closes when unhovered */}
      <AnimatePresence>
        {showDiffs && (
          <motion.div
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
            exit={{ opacity: 0, height: 0 }}
            transition={snappy}
            className="relative z-10 border-t border-white/10 bg-[#12151b] px-4 py-3"
          >
            <div className="flex items-center justify-between pb-2 text-[11px] text-white/50 border-b border-white/10 mb-2">
              <span className="font-medium">Difficulties ({diffs.length})</span>
              {set.date && (
                <span className="text-[10px] text-white/40 bg-white/5 px-2 py-0.5 rounded">
                  {set.date}
                </span>
              )}
            </div>
            <div className="flex flex-col gap-1.5 max-h-52 overflow-y-auto pr-1">
              {diffs.map((d) => (
                <div
                  key={d.id}
                  className="flex items-center gap-2.5 py-1 px-2 rounded-lg hover:bg-white/10 transition-colors text-xs"
                >
                  {/* Official osu! Mode Icon for this specific difficulty (e.g. Taiko, Standard, Catch, Mania) */}
                  <OsuModeIcon mode={d.mode} size={15} className="text-white/80 shrink-0" />

                  {/* Star Rating Pill */}
                  <span
                    className="px-2 py-0.5 rounded-full font-bold text-[11px] text-black shrink-0 min-w-[52px] text-center shadow-xs"
                    style={{ background: getStarColor(d.starRating) }}
                  >
                    ★ {d.starRating.toFixed(2)}
                  </span>

                  {/* Difficulty Name */}
                  <span className="text-white/90 font-medium truncate flex-1" title={d.version}>
                    {d.version}
                  </span>

                  {/* Mini specs */}
                  <div className="flex items-center gap-2 text-[10px] text-white/50 shrink-0">
                    <span>CS {d.cs.toFixed(1)}</span>
                    <span>AR {d.ar.toFixed(1)}</span>
                    <span>OD {d.od.toFixed(1)}</span>
                    <span>HP {d.hp.toFixed(1)}</span>
                  </div>
                </div>
              ))}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
});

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
