import type { CSSProperties } from "react";
import { motion } from "motion/react";
import { Icon } from "./Icon";
import { snappy } from "../motion";
import type { Appearance } from "../settings";
import type { Theme } from "../theme";

// top shell bar showing active section title, theme toggle, and optional custom window controls
export function AppHeader({
  title,
  theme,
  appearance,
  onToggleTheme,
  customTitleBar = false,
  isMaximized = false,
  onMinimize,
  onToggleMaximize,
  onClose,
}: {
  title: string;
  theme: Theme;
  appearance: Appearance;
  onToggleTheme: () => void;
  customTitleBar?: boolean;
  isMaximized?: boolean;
  onMinimize?: () => void;
  onToggleMaximize?: () => void;
  onClose?: () => void;
}) {
  const dragStyle = customTitleBar
    ? ({ background: theme.sidebar, "--app-region": "drag" } as CSSProperties)
    : ({ background: theme.sidebar } as CSSProperties);
  const noDragStyle = customTitleBar ? ({ "--app-region": "no-drag" } as CSSProperties) : undefined;

  return (
    <header
      className={`h-11 flex items-center justify-between pl-5 ${customTitleBar ? "pr-2" : "pr-5"} border-0 outline-none shrink-0 z-20 select-none`}
      style={dragStyle}
    >
      <div className="flex items-center gap-2.5 min-w-0">
        <span
          className="text-xs font-semibold tracking-wide truncate"
          style={{ color: theme.sidebarForeground }}
        >
          {title}
        </span>
      </div>

      <div className="flex items-center gap-2" style={noDragStyle}>
        <motion.button
          type="button"
          className="inline-flex items-center justify-center size-7 p-0 border-0 rounded-md bg-transparent cursor-pointer transition-colors hover:bg-sidebar-accent"
          style={{ color: theme.mutedForeground }}
          whileTap={{ scale: 0.9 }}
          transition={snappy}
          onClick={onToggleTheme}
          title={appearance === "dark" ? "Switch to light mode" : "Switch to dark mode"}
          aria-label={appearance === "dark" ? "Switch to light mode" : "Switch to dark mode"}
        >
          <Icon name={appearance === "dark" ? "sun" : "moon"} size={16} color="currentColor" />
        </motion.button>

        {customTitleBar && (
          <div className="flex items-center ml-1">
            <button
              type="button"
              className="inline-flex items-center justify-center w-8 h-7 rounded-sm border-0 bg-transparent cursor-pointer transition-colors duration-120 text-muted-foreground hover:text-foreground hover:bg-foreground/10"
              onClick={onMinimize}
              title="Minimize"
              aria-label="Minimize"
            >
              <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden="true">
                <path d="M0 5H10" stroke="currentColor" strokeWidth="1" />
              </svg>
            </button>
            <button
              type="button"
              className="inline-flex items-center justify-center w-8 h-7 rounded-sm border-0 bg-transparent cursor-pointer transition-colors duration-120 text-muted-foreground hover:text-foreground hover:bg-foreground/10"
              onClick={onToggleMaximize}
              title={isMaximized ? "Restore" : "Maximize"}
              aria-label={isMaximized ? "Restore" : "Maximize"}
            >
              {isMaximized ? (
                <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden="true">
                  <path d="M2.5 2.5V0.5H9.5V7.5H7.5" stroke="currentColor" strokeWidth="1" />
                  <rect
                    x="0.5"
                    y="2.5"
                    width="7"
                    height="7"
                    stroke="currentColor"
                    strokeWidth="1"
                  />
                </svg>
              ) : (
                <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden="true">
                  <rect
                    x="0.5"
                    y="0.5"
                    width="9"
                    height="9"
                    stroke="currentColor"
                    strokeWidth="1"
                  />
                </svg>
              )}
            </button>
            <button
              type="button"
              className="inline-flex items-center justify-center w-8 h-7 rounded-sm border-0 bg-transparent cursor-pointer transition-colors duration-120 text-muted-foreground hover:text-white hover:bg-[#e81123]"
              onClick={onClose}
              title="Close"
              aria-label="Close"
            >
              <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden="true">
                <path d="M0.5 0.5L9.5 9.5M9.5 0.5L0.5 9.5" stroke="currentColor" strokeWidth="1" />
              </svg>
            </button>
          </div>
        )}
      </div>
    </header>
  );
}
