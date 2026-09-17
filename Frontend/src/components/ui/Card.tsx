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
        "rounded-[1.35rem] border border-line/80 bg-surface shadow-[var(--shadow-card)]",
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
    default: "bg-inset text-muted border-line/80",
    primary: "bg-primary-soft text-primary-deep border-primary/20",
    sage: "bg-sage-soft text-sage-deep border-line/70",
    amber: "bg-amber-soft text-amber-deep border-amber/35",
  };
  return (
    <span
      className={cn(
        "inline-flex h-6 items-center gap-1 rounded-full border px-2.5 text-[11px] font-semibold tracking-[0.02em]",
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
    <div className="flex flex-col items-center justify-center gap-2 rounded-[1.5rem] border border-dashed border-line/80 bg-surface/60 px-6 py-16 text-center shadow-[var(--shadow-card)]">
      <h3 className="text-[16px] font-semibold tracking-tight text-ink">{title}</h3>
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
