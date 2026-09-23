import { Link } from "react-router-dom";
import { cn } from "@/lib/cn";

const LOGO_SRC = "/kru-logo.png";

export function Logo({
  compact = false,
  className,
  to = "/",
}: {
  compact?: boolean;
  className?: string;
  to?: string;
}) {
  return (
    <Link to={to} className={cn("inline-flex shrink-0 items-center select-none", className)} aria-label="KRU home">
      <img
        src={LOGO_SRC}
        alt="KRU"
        draggable={false}
        className={cn("w-auto object-contain object-left", compact ? "h-8" : "h-9 sm:h-10")}
      />
    </Link>
  );
}
