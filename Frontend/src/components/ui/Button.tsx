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
      "rounded-full bg-primary text-on-primary font-semibold shadow-[0_10px_22px_-10px_rgba(240,109,42,0.7)] hover:bg-primary-hover hover:shadow-[0_14px_28px_-12px_rgba(240,109,42,0.78)]",
    secondary:
      "rounded-full bg-surface text-ink border border-line/90 font-semibold shadow-[var(--shadow-card)] hover:border-line-strong hover:bg-inset/70",
    ghost: "rounded-full bg-transparent text-muted font-medium hover:bg-inset hover:text-ink",
    amber:
      "rounded-full bg-amber-soft text-amber-deep border border-amber/35 font-semibold hover:bg-amber-soft/80",
    danger: "rounded-full bg-danger-soft text-danger border border-danger/15 font-semibold hover:bg-danger-soft/80",
  };
  return (
    <button
      className={cn(
        "inline-flex items-center justify-center gap-2 duration-200 ease-out active:scale-[0.98] disabled:pointer-events-none disabled:opacity-50",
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
