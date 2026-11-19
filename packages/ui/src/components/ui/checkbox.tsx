import * as React from "react";
import { cn } from "../../lib/utils";

export interface CheckboxProps extends Omit<
  React.ButtonHTMLAttributes<HTMLButtonElement>,
  "onChange"
> {
  checked?: boolean;
  onCheckedChange?: (checked: boolean) => void;
  label?: React.ReactNode;
  description?: React.ReactNode;
}

const Checkbox = React.forwardRef<HTMLButtonElement, CheckboxProps>(
  (
    { className, checked = false, onCheckedChange, label, description, disabled, style, ...props },
    ref,
  ) => {
    const handleClick = () => {
      if (disabled) return;
      onCheckedChange?.(!checked);
    };

    const handleKeyDown = (e: React.KeyboardEvent<HTMLButtonElement>) => {
      if (disabled) return;
      if (e.key === " " || e.key === "Enter") {
        e.preventDefault();
        onCheckedChange?.(!checked);
      }
    };

    const box = (
      <button
        ref={ref}
        type="button"
        role="checkbox"
        aria-checked={checked}
        disabled={disabled}
        onClick={handleClick}
        onKeyDown={handleKeyDown}
        className={cn(
          "relative flex size-5.5 shrink-0 items-center justify-center rounded-lg transition-all duration-150 cursor-pointer select-none",
          "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/50",
          disabled && "cursor-not-allowed opacity-50",
          checked
            ? "bg-primary text-primary-foreground shadow-xs active:scale-95"
            : "bg-secondary/80 hover:bg-secondary text-transparent active:scale-95",
          className,
        )}
        style={style}
        {...props}
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="3.2"
          strokeLinecap="round"
          strokeLinejoin="round"
          className={cn(
            "size-3.5 transition-all duration-150",
            checked ? "scale-100 opacity-100" : "scale-50 opacity-0",
          )}
        >
          <polyline points="20 6 9 17 4 12" />
        </svg>
      </button>
    );

    if (!label && !description) {
      return box;
    }

    return (
      <label
        onClick={handleClick}
        className={cn(
          "inline-flex items-start gap-3 select-none cursor-pointer",
          disabled && "cursor-not-allowed opacity-50",
        )}
      >
        <div className="pt-0.5">{box}</div>
        <div className="flex flex-col">
          {label && <span className="text-sm font-medium leading-tight">{label}</span>}
          {description && (
            <span className="text-xs text-muted-foreground mt-0.5 leading-snug">{description}</span>
          )}
        </div>
      </label>
    );
  },
);
Checkbox.displayName = "Checkbox";

export { Checkbox };
