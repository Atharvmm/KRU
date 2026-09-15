import { ACCESS_KEY, API_BASE, REFRESH_KEY } from "./config";
import type { Envelope, TokenPair } from "@/types/api";

export class ApiError extends Error {
  status: number;
  code: string;
  details?: unknown;

  constructor(status: number, code: string, message: string, details?: unknown) {
    super(message);
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

export function getAccess() {
  return localStorage.getItem(ACCESS_KEY);
}
export function getRefresh() {
  return localStorage.getItem(REFRESH_KEY);
}
export function setTokens(access: string, refresh?: string) {
  localStorage.setItem(ACCESS_KEY, access);
  if (refresh) localStorage.setItem(REFRESH_KEY, refresh);
}
export function clearTokens() {
  localStorage.removeItem(ACCESS_KEY);
  localStorage.removeItem(REFRESH_KEY);
}

let refreshInFlight: Promise<boolean> | null = null;

async function tryRefresh(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  const token = getRefresh();
  if (!token) return false;
  refreshInFlight = (async () => {
    try {
      const res = await fetch(`${API_BASE}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: token }),
      });
      if (!res.ok) {
        clearTokens();
        return false;
      }
      const json = (await res.json()) as Envelope<TokenPair>;
      if (!json.success || !json.data) {
        clearTokens();
        return false;
      }
      setTokens(json.data.access_token, json.data.refresh_token);
      return true;
    } catch {
      return false;
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}

type RequestOpts = {
  method?: string;
  body?: unknown;
  auth?: boolean;
  headers?: Record<string, string>;
  retry?: boolean;
};

export async function api<T, M = unknown>(
  path: string,
  opts: RequestOpts = {},
): Promise<{ data: T; meta?: M }> {
  const { method = "GET", body, auth = true, headers = {}, retry = true } = opts;
  const h: Record<string, string> = { ...headers };
  const isForm = typeof FormData !== "undefined" && body instanceof FormData;
  if (!isForm && body !== undefined) h["Content-Type"] = "application/json";
  const access = getAccess();
  if (auth && access) h.Authorization = `Bearer ${access}`;

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers: h,
    body: body === undefined ? undefined : isForm ? (body as FormData) : JSON.stringify(body),
  });

  if (res.status === 401 && auth && retry && !path.startsWith("/auth/refresh")) {
    const ok = await tryRefresh();
    if (ok) return api<T, M>(path, { ...opts, retry: false });
  }

  if (res.status === 204) return { data: undefined as T };

  const json = (await res.json().catch(() => null)) as Envelope<T, M> | null;
  if (!json) {
    throw new ApiError(res.status, "invalid_response", "The server returned an unexpected response.");
  }
  if (!json.success || !res.ok) {
    throw new ApiError(
      res.status,
      json.error?.code ?? "error",
      json.error?.message ?? "Something went wrong",
      json.error?.details,
    );
  }
  return { data: json.data as T, meta: json.meta };
}

export const get = <T, M = unknown>(path: string, auth = true) => api<T, M>(path, { auth });
export const post = <T>(path: string, body?: unknown, auth = true) =>
  api<T>(path, { method: "POST", body, auth });
export const patch = <T>(path: string, body?: unknown) => api<T>(path, { method: "PATCH", body });
export const put = <T>(path: string, body?: unknown) => api<T>(path, { method: "PUT", body });
export const del = <T>(path: string) => api<T>(path, { method: "DELETE" });
