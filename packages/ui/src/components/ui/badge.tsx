import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/utils";

const badgeVariants = cva(
  "inline-flex items-center justify-center gap-1.5 h-6 px-2.5 rounded-lg text-[10px] font-semibold uppercase tracking-wider select-none transition-colors",
  {
    variants: {
      variant: {
        default: "bg-secondary text-foreground",
        secondary: "bg-secondary text-foreground",
        primary: "bg-primary text-primary-foreground shadow-xs",
        outline: "bg-secondary/70 text-secondary-foreground shadow-xs",
        destructive: "bg-destructive/15 text-destructive",
        success: "bg-emerald-500/15 text-emerald-400",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

export interface BadgeProps
  extends React.HTMLAttributes<HTMLSpanElement>, VariantProps<typeof badgeVariants> {
  icon?: React.ReactNode;
}

function Badge({ className, variant, icon, children, ...props }: BadgeProps) {
  return (
    <span className={cn(badgeVariants({ variant }), className)} {...props}>
      {icon}
      <span className="leading-none translate-y-[0.5px]">{children}</span>
    </span>
  );
}

export { Badge, badgeVariants };
