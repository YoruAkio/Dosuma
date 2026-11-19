import { useState } from "react";
import { Icon } from "./Icon";
import { Button } from "./ui/button";
import { Badge } from "./ui/badge";
import { Separator } from "./ui/separator";
import type { Theme } from "../theme";

export interface DownloadItemView {
  setId: number;
  title: string;
  artist: string;
  creator: string;
  coverUrl: string;
  noVideo: boolean;
  status: string;
  progress: number;
  bytesRead: number;
  totalBytes: number;
  speedBytes: number;
  savedPath?: string;
  error?: string;
  createdAt: number;
}

export function DownloadsPage({
  theme,
  downloads,
  onCancel,
  onRetry,
  onImport,
  onClearCompleted,
}: {
  theme: Theme;
  downloads: DownloadItemView[];
  onCancel: (setId: number) => void;
  onRetry: (item: DownloadItemView) => void;
  onImport: (setId: number) => void;
  onClearCompleted: () => void;
}) {
  const [tab, setTab] = useState<"all" | "active" | "completed">("all");

  const activeDownloads = downloads.filter(
    (d) => d.status === "downloading" || d.status === "pending",
  );
  const completedDownloads = downloads.filter((d) => d.status === "completed");

  const filtered = downloads.filter((d) => {
    if (tab === "active") return d.status === "downloading" || d.status === "pending";
    if (tab === "completed") return d.status === "completed";
    return true;
  });

  return (
    <div className="flex flex-col h-full overflow-hidden p-6 gap-5">
      {/* Top Header & Actions */}
      <div className="flex flex-col gap-3">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-1.5">
            <button
              onClick={() => setTab("all")}
              className="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all shadow-xs cursor-pointer"
              style={{
                background: tab === "all" ? theme.primary : theme.secondary,
                color: tab === "all" ? theme.primaryForeground : theme.mutedForeground,
              }}
            >
              All ({downloads.length})
            </button>
            <button
              onClick={() => setTab("active")}
              className="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all shadow-xs cursor-pointer"
              style={{
                background: tab === "active" ? theme.primary : theme.secondary,
                color: tab === "active" ? theme.primaryForeground : theme.mutedForeground,
              }}
            >
              Active ({activeDownloads.length})
            </button>
            <button
              onClick={() => setTab("completed")}
              className="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all shadow-xs cursor-pointer"
              style={{
                background: tab === "completed" ? theme.primary : theme.secondary,
                color: tab === "completed" ? theme.primaryForeground : theme.mutedForeground,
              }}
            >
              Completed ({completedDownloads.length})
            </button>
          </div>

          {completedDownloads.length > 0 && (
            <Button
              size="sm"
              variant="outline"
              onClick={onClearCompleted}
              className="h-8 px-3.5 rounded-xl text-xs shadow-xs"
            >
              Clear Completed
            </Button>
          )}
        </div>
        <Separator className="mt-1" />
      </div>

      {/* Downloads List */}
      <div className="flex-1 min-h-0 overflow-y-auto pr-1">
        {filtered.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-64 gap-2 opacity-50">
            <Icon name="download" size={36} />
            <p className="text-sm">No downloads in this view.</p>
          </div>
        ) : (
          <div className="flex flex-col gap-3 pb-4">
            {filtered.map((item) => {
              const isDownloading = item.status === "downloading";
              const isCompleted = item.status === "completed";
              const isFailed = item.status === "failed";
              const isCancelled = item.status === "cancelled";

              const formatMB = (bytes: number) => (bytes / (1024 * 1024)).toFixed(1);
              const speedMB = (item.speedBytes / (1024 * 1024)).toFixed(1);

              return (
                <div
                  key={item.setId}
                  className="flex items-center gap-4 p-4 rounded-2xl transition-all shadow-xs"
                  style={{
                    background: theme.card,
                  }}
                >
                  {/* Thumbnail */}
                  <div className="size-14 rounded-lg overflow-hidden shrink-0 bg-muted">
                    <img
                      src={item.coverUrl}
                      alt={item.title}
                      className="size-full object-cover"
                      onError={(e) => {
                        (e.target as HTMLImageElement).src =
                          "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='80' height='80' fill='%23222'></svg>";
                      }}
                    />
                  </div>

                  {/* Metadata & Progress */}
                  <div className="flex flex-col flex-1 min-w-0 gap-1">
                    <h4
                      className="font-semibold text-sm line-clamp-1"
                      style={{ color: theme.foreground }}
                    >
                      {item.title}
                    </h4>
                    <p
                      className="text-xs line-clamp-1 opacity-70"
                      style={{ color: theme.mutedForeground }}
                    >
                      {item.artist} <span className="opacity-50">•</span> {item.creator}
                    </p>

                    {/* Progress Bar & Details */}
                    {isDownloading && (
                      <div className="flex flex-col gap-1 mt-1">
                        <div className="w-full h-1.5 rounded-full overflow-hidden bg-muted">
                          <div
                            className="h-full rounded-full transition-all duration-300"
                            style={{
                              width: `${Math.max(4, Math.min(100, item.progress))}%`,
                              background: theme.primary,
                            }}
                          />
                        </div>
                        <div className="flex items-center justify-between text-[11px] opacity-75">
                          <span>
                            {formatMB(item.bytesRead)} MB /{" "}
                            {item.totalBytes > 0 ? `${formatMB(item.totalBytes)} MB` : "..."} (
                            {Math.round(item.progress)}%)
                          </span>
                          <span className="font-medium text-emerald-400">{speedMB} MB/s</span>
                        </div>
                      </div>
                    )}

                    {isFailed && (
                      <p className="text-xs text-red-400 line-clamp-1">
                        {item.error || "Download failed. Check network or mirror availability."}
                      </p>
                    )}

                    {isCompleted && item.savedPath && (
                      <p className="text-[11px] opacity-60 line-clamp-1 font-mono">
                        Saved: {item.savedPath}
                      </p>
                    )}
                  </div>

                  {/* Status Badge & Action Buttons */}
                  <div className="flex items-center gap-3 shrink-0">
                    <Badge
                      variant={isCompleted ? "default" : isFailed ? "destructive" : "secondary"}
                    >
                      {item.status}
                    </Badge>

                    {(isDownloading || item.status === "pending") && (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => onCancel(item.setId)}
                        className="h-8 px-3 rounded-xl text-xs shadow-xs"
                      >
                        Cancel
                      </Button>
                    )}

                    {isCompleted && (
                      <Button
                        size="sm"
                        onClick={() => onImport(item.setId)}
                        className="h-8 px-3.5 rounded-xl text-xs font-medium flex items-center gap-1.5 shadow-xs"
                        style={{
                          background: theme.primary,
                          color: theme.primaryForeground,
                        }}
                      >
                        <Icon name="gamepad" size={14} />
                        <span>Import to osu!</span>
                      </Button>
                    )}

                    {(isFailed || isCancelled) && (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => onRetry(item)}
                        className="h-8 px-3 rounded-xl text-xs flex items-center gap-1 shadow-xs"
                      >
                        <Icon name="refresh" size={13} />
                        <span>Retry</span>
                      </Button>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
