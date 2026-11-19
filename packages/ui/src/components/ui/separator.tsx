import * as React from "react";
import { cn } from "../../lib/utils";

const Separator = React.forwardRef<
  HTMLDivElement,
  React.HTMLAttributes<HTMLDivElement> & { orientation?: "horizontal" | "vertical" }
>(({ className, orientation = "horizontal", style, ...props }, ref) => {
  const isHorizontal = orientation === "horizontal";
  return (
    <div
      ref={ref}
      role="separator"
      className={cn(
        "shrink-0",
        isHorizontal
          ? "h-[1.5px] w-full bg-gradient-to-r from-transparent via-border to-transparent"
          : "h-full w-[1.5px] bg-gradient-to-b from-transparent via-border to-transparent",
        className,
      )}
      style={{
        background: isHorizontal
          ? "linear-gradient(90deg, transparent 0%, var(--border, rgba(120,120,128,0.45)) 50%, transparent 100%)"
          : "linear-gradient(180deg, transparent 0%, var(--border, rgba(120,120,128,0.45)) 50%, transparent 100%)",
        ...style,
      }}
      {...props}
    />
  );
});
Separator.displayName = "Separator";

export { Separator };
