import { Link } from "react-router-dom";

export function Logo({ compact = false }: { compact?: boolean }) {
  return (
    <Link to="/" className="flex items-center gap-2 select-none">
      <span className="relative flex h-8 w-8 items-center justify-center rounded-full bg-primary text-[11px] font-extrabold tracking-wide text-on-primary shadow-[0_8px_16px_-8px_rgba(240,109,42,0.85)]">
        KRU
        <span className="absolute -right-0.5 -top-0.5 h-2 w-2 rounded-full bg-brand-dot ring-2 ring-canvas" />
      </span>
      {!compact ? (
        <span className="hidden text-[15px] font-extrabold tracking-tight text-ink sm:inline">
          KRU
        </span>
      ) : null}
    </Link>
  );
}
