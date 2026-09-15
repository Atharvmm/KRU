import { useEffect } from "react";
import { setTokens } from "@/lib/api";
import { Spinner } from "@/components/ui/Card";

export function OAuthCallbackPage() {
  useEffect(() => {
    const hash = window.location.hash.startsWith("#") ? window.location.hash.slice(1) : "";
    const search = window.location.search.startsWith("?") ? window.location.search.slice(1) : "";
    const params = new URLSearchParams(hash.includes("access_token") ? hash.replace(/^\/?auth\/callback\??/, "") : search);
    const access = params.get("access_token");
    const refresh = params.get("refresh_token");
    const isNew = params.get("is_new_user") === "1";
    if (access) {
      setTokens(access, refresh ?? undefined);
      window.location.replace(isNew ? "/onboarding" : "/discover");
    } else {
      window.location.replace("/login");
    }
  }, []);
  return <Spinner label="Finishing sign-in…" />;
}
