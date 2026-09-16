import type { ButtonHTMLAttributes } from "react";
import { cn } from "@/lib/cn";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "amber" | "danger";
  size?: "sm" | "md" | "lg";
};

export function Button({
  className,
  variant = "primary",
  size = "md",
  disabled,
  children,
  ...rest
}: Props) {
  const sizes = {
    sm: "h-9 px-3.5 text-[13px]",
    md: "h-11 px-5 text-[14px]",
    lg: "h-12 px-6 text-[15px]",
  };
  const variants = {
    primary:
      "rounded-full bg-primary text-on-primary font-semibold hover:bg-primary-hover",
    secondary:
      "rounded-full bg-surface text-ink border border-line hover:bg-inset font-semibold",
    ghost: "rounded-full bg-transparent text-muted hover:bg-inset hover:text-ink font-medium",
    amber:
      "rounded-full bg-amber-soft text-amber-deep border border-amber/40 font-semibold hover:bg-amber-soft/80",
    danger: "rounded-full bg-danger-soft text-danger border border-danger/20 font-semibold hover:bg-danger-soft/80",
  };
  return (
    <button
      className={cn(
        "inline-flex items-center justify-center gap-2 transition duration-150 ease-out active:scale-[0.98] disabled:pointer-events-none disabled:opacity-50",
        sizes[size],
        variants[variant],
        className,
      )}
      disabled={disabled}
      {...rest}
    >
      {children}
    </button>
  );
}
