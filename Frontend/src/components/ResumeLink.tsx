import { useState, type ReactNode } from "react";
import { profileApi } from "@/lib/endpoints";
import { mediaUrl } from "@/lib/config";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";

export function ResumeLink({
  userId,
  legacyUrl,
  className,
  children,
}: {
  userId: number;
  legacyUrl?: string;
  className?: string;
  children: ReactNode;
}) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);

  async function open() {
    const popup = window.open("", "_blank");
    setBusy(true);
    try {
      const url = legacyUrl ? mediaUrl(legacyUrl) : (await profileApi.resumeLink(userId)).data.url;
      if (popup) {
        popup.opener = null;
        popup.location.href = url;
      } else {
        window.location.assign(url);
      }
    } catch (e) {
      popup?.close();
      toast(e instanceof ApiError ? e.message : "Could not open resume", "err");
    } finally {
      setBusy(false);
    }
  }

  return (
    <button type="button" onClick={() => void open()} disabled={busy} className={className}>
      {children}
    </button>
  );
}
