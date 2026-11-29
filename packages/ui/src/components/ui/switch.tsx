import * as React from "react";
import { cn } from "../../lib/utils";

export interface SwitchIndicatorProps {
  checked?: boolean;
  size?: "sm" | "md";
  showStateText?: boolean;
}

export function SwitchIndicator({
  checked = false,
  size = "md",
  showStateText = false,
}: SwitchIndicatorProps) {
  const isSm = size === "sm";

  return (
    <span className="inline-flex items-center gap-1.5 shrink-0">
      <span
        aria-hidden="true"
        className={cn(
          "relative inline-flex shrink-0 items-center rounded-full border transition-colors duration-150",
          isSm ? "h-4 w-7" : "h-5.5 w-10",
          checked ? "bg-primary border-primary" : "bg-background border-border",
        )}
      >
        <span
          className={cn(
            "inline-block rounded-full transition-transform duration-150",
            isSm ? "size-2.5" : "size-4",
            isSm
              ? checked
                ? "translate-x-3.5"
                : "translate-x-0.5"
              : checked
                ? "translate-x-5"
                : "translate-x-0.5",
            checked ? "bg-primary-foreground" : "bg-muted-foreground",
          )}
        />
      </span>
      {showStateText && (
        <span
          className={cn(
            "text-[11px] font-semibold uppercase tracking-wide min-w-[22px] text-left",
            checked ? "text-foreground" : "text-muted-foreground",
          )}
        >
          {checked ? "On" : "Off"}
        </span>
      )}
    </span>
  );
}

export interface SwitchProps extends Omit<
  React.ButtonHTMLAttributes<HTMLButtonElement>,
  "onChange"
> {
  checked?: boolean;
  onCheckedChange?: (checked: boolean) => void;
  size?: "sm" | "md";
  showStateText?: boolean;
}

const Switch = React.forwardRef<HTMLButtonElement, SwitchProps>(
  (
    {
      className,
      checked = false,
      onCheckedChange,
      size = "md",
      showStateText = false,
      disabled,
      onClick,
      onKeyDown,
      ...props
    },
    ref,
  ) => {
    const toggle = () => {
      if (disabled) return;
      onCheckedChange?.(!checked);
    };

    const handleClick = (e: React.MouseEvent<HTMLButtonElement>) => {
      onClick?.(e);
      if (!e.defaultPrevented) toggle();
    };

    const handleKeyDown = (e: React.KeyboardEvent<HTMLButtonElement>) => {
      onKeyDown?.(e);
      if (e.defaultPrevented || disabled) return;
      if (e.key === " " || e.key === "Enter") {
        e.preventDefault();
        toggle();
      }
    };

    return (
      <button
        ref={ref}
        type="button"
        role="switch"
        aria-checked={checked}
        disabled={disabled}
        onClick={handleClick}
        onKeyDown={handleKeyDown}
        className={cn(
          "inline-flex items-center rounded-full cursor-pointer select-none transition-opacity",
          "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/50",
          disabled && "cursor-not-allowed opacity-50",
          className,
        )}
        {...props}
      >
        <SwitchIndicator checked={checked} size={size} showStateText={showStateText} />
      </button>
    );
  },
);
Switch.displayName = "Switch";

export { Switch };
