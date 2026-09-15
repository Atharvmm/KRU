import { Link } from "react-router-dom";

export function Logo({ compact = false }: { compact?: boolean }) {
  return (
    <Link to="/" className="flex items-center gap-2 select-none">
      <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-[11px] font-extrabold tracking-wide text-white">
        KRU
      </span>
      {!compact ? (
        <span className="hidden text-[15px] font-bold tracking-tight text-ink sm:inline">KRU</span>
      ) : null}
    </Link>
  );
}
