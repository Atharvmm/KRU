import { useEffect, useState } from "react";
import { mediaUrl, PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { initials } from "@/lib/format";
import { cn } from "@/lib/cn";

const probed = new Map<string, Promise<boolean>>();

function probePhoto(url: string) {
  const existing = probed.get(url);
  if (existing) return existing;
  const pending = new Promise<boolean>((resolve) => {
    const img = new Image();
    img.onload = () => resolve(true);
    img.onerror = () => resolve(false);
    img.src = url;
  });
  probed.set(url, pending);
  return pending;
}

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
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!url) {
      setReady(false);
      return;
    }
    let cancelled = false;
    setReady(false);
    void probePhoto(url).then((ok) => {
      if (!cancelled) setReady(ok);
    });
    return () => {
      cancelled = true;
    };
  }, [url]);

  return (
    <div
      role="img"
      aria-label={name || "Profile photo"}
      className={cn(
        "relative shrink-0 overflow-hidden rounded-2xl bg-inset ring-1 ring-line/80",
        size === "sm" && "rounded-lg",
        sizes[size],
        className,
      )}
    >
      {url && ready ? (
        <img src={url} alt="" className="h-full w-full object-cover" />
      ) : (
        <div className="flex h-full w-full items-center justify-center bg-avatar-you font-semibold text-on-primary">
          {initials(name)}
        </div>
      )}
    </div>
  );
}
