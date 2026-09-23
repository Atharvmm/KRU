import { mediaUrl, PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { initials } from "@/lib/format";
import { cn } from "@/lib/cn";

export function Avatar({
  src,
  name,
  size = "md",
  className,
}: {
  src?: string | null;
  name?: string;
  size?: "sm" | "md" | "lg" | "xl";
  className?: string;
}) {
  const sizes = { sm: "h-8 w-8 text-[11px]", md: "h-10 w-10 text-[12px]", lg: "h-14 w-14 text-[16px]", xl: "h-20 w-20 text-[22px]" };
  const url = PROFILE_MEDIA_ENABLED ? mediaUrl(src) : "";
  return (
    <div
      className={cn(
        "relative shrink-0 overflow-hidden rounded-2xl bg-inset ring-1 ring-line/80",
        size === "sm" && "rounded-lg",
        sizes[size],
        className,
      )}
    >
      {url ? (
        <img src={url} alt={name ?? ""} className="h-full w-full object-cover" />
      ) : (
        <div className="flex h-full w-full items-center justify-center bg-avatar-you font-semibold text-on-primary">
          {initials(name)}
        </div>
      )}
    </div>
  );
}
