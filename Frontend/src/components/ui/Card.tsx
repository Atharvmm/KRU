import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

export function Card({
  className,
  children,
  padded = true,
}: {
  className?: string;
  children: ReactNode;
  padded?: boolean;
}) {
  return (
    <div
      className={cn(
        "rounded-2xl border border-line bg-surface shadow-[var(--shadow-card)]",
        padded && "p-6",
        className,
      )}
    >
      {children}
    </div>
  );
}

export function Chip({
  children,
  tone = "default",
}: {
  children: ReactNode;
  tone?: "default" | "primary" | "sage" | "amber";
}) {
  const tones = {
    default: "bg-inset text-muted border-line",
    primary: "bg-primary-soft text-primary-deep border-primary/25",
    sage: "bg-sage-soft text-sage-deep border-line",
    amber: "bg-amber-soft text-amber-deep border-amber/40",
  };
  return (
    <span
      className={cn(
        "inline-flex h-6 items-center gap-1 rounded-full border px-2.5 font-mono text-[12px] font-medium",
        tones[tone],
      )}
    >
      {children}
    </span>
  );
}

export function Empty({
  title,
  body,
  action,
}: {
  title: string;
  body?: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 rounded-2xl border border-dashed border-line bg-inset/40 px-6 py-16 text-center">
      <h3 className="text-[16px] font-semibold text-ink">{title}</h3>
      {body ? <p className="max-w-sm text-[14px] leading-6 text-muted">{body}</p> : null}
      {action ? <div className="mt-3">{action}</div> : null}
    </div>
  );
}

export function Spinner({ label = "Loading" }: { label?: string }) {
  return (
    <div className="flex items-center justify-center gap-2 py-16 text-muted" role="status">
      <span className="h-4 w-4 animate-spin rounded-full border-2 border-line border-t-primary" />
      <span className="text-[13px]">{label}</span>
    </div>
  );
}
