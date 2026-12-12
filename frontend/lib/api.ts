export type APIEnvelope<T> = { data?: T; error?: { code?: string; message?: string } };

export class APIError extends Error {
  constructor(message: string, public readonly status: number, public readonly code?: string) {
    super(message);
    this.name = "APIError";
  }
}

type TokenPayload = { data?: { access_token?: string; refresh_token?: string } };
let refreshFlight: { token: string; promise: Promise<string | null> } | null = null;

async function refreshAccessToken(refreshToken: string): Promise<string | null> {
  if (refreshFlight?.token === refreshToken) return refreshFlight.promise;
  const promise = (async () => {
    try {
      const response = await fetch("/api/backend/v1/auth/refresh", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
        cache: "no-store",
      });
      if (!response.ok) return null;
      const payload = await response.json() as TokenPayload;
      const access = payload.data?.access_token;
      const nextRefresh = payload.data?.refresh_token;
      if (!access || !nextRefresh) return null;
      sessionStorage.setItem("ail_access_token", access);
      sessionStorage.setItem("ail_refresh_token", nextRefresh);
      return access;
    } catch {
      return null;
    } finally {
      if (refreshFlight?.token === refreshToken) refreshFlight = null;
    }
  })();
  refreshFlight = { token: refreshToken, promise };
  return promise;
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const access = sessionStorage.getItem("ail_access_token");
  if (access) headers.set("Authorization", `Bearer ${access}`);
  if (init.body && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");

  let response = await fetch(`/api/backend/v1${path}`, { ...init, headers, cache: "no-store" });
  if (response.status === 401) {
    const latestRefresh = sessionStorage.getItem("ail_refresh_token");
    if (latestRefresh) {
      const latestAccess = sessionStorage.getItem("ail_access_token");
      let renewed: string | null = null;
      if (latestAccess && latestAccess !== access) renewed = latestAccess;
      else renewed = await refreshAccessToken(latestRefresh);
      if (renewed) {
        headers.set("Authorization", `Bearer ${renewed}`);
        response = await fetch(`/api/backend/v1${path}`, { ...init, headers, cache: "no-store" });
      }
    }
  }

  const payload = await response.json().catch(() => ({})) as APIEnvelope<T>;
  if (!response.ok) {
    throw new APIError(payload.error?.message ?? `Request failed (HTTP ${response.status}).`, response.status, payload.error?.code);
  }
  return payload.data as T;
}
