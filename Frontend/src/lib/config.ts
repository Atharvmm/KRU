const raw = (import.meta.env.VITE_API_URL ?? "").replace(/\/$/, "");

/** Origin used for REST, uploads, and OAuth start URLs. Empty = same-origin Vite proxy. */
export const API_ORIGIN = raw;

export const API_BASE = `${API_ORIGIN}/api/v1`;

export function wsUrl(accessToken: string) {
  const http = API_ORIGIN || window.location.origin;
  const proto = http.startsWith("https") ? "wss" : "ws";
  const host = http.replace(/^https?:\/\//, "");
  return `${proto}://${host}/api/v1/chat/ws?token=${encodeURIComponent(accessToken)}`;
}

export function mediaUrl(path?: string | null) {
  if (!path) return "";
  if (/^https?:\/\//i.test(path)) return path;
  const origin = API_ORIGIN || window.location.origin;
  return path.startsWith("/") ? `${origin}${path}` : `${origin}/${path}`;
}

/** Photo + resume uploads. Off until R2 (or other object storage) is wired. */
export const PROFILE_MEDIA_ENABLED = import.meta.env.VITE_PROFILE_MEDIA_ENABLED === "true";

export const ACCESS_KEY = "kru_access";
export const REFRESH_KEY = "kru_refresh";
export const MODE_KEY = "kru_mode";
export const HACKATHON_KEY = "kru_hackathon_id";
export const PROJECT_KEY = "kru_project_id";
