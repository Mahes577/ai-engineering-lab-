"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

type TokenResponse = { data?: { access_token?: string; refresh_token?: string } };

let refreshInFlight: { token: string; promise: Promise<TokenResponse | null> } | null = null;

function renewSession(refreshToken: string): Promise<TokenResponse | null> {
  if (refreshInFlight?.token === refreshToken) return refreshInFlight.promise;

  let promise: Promise<TokenResponse | null>;
  promise = (async () => {
    try {
      const response = await fetch("/api/backend/v1/auth/refresh", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
        cache: "no-store",
      });
      if (!response.ok) return null;
      const payload = await response.json() as TokenResponse;
      const accessToken = payload.data?.access_token;
      const nextRefreshToken = payload.data?.refresh_token;
      if (!accessToken || !nextRefreshToken) return null;
      sessionStorage.setItem("ail_access_token", accessToken);
      sessionStorage.setItem("ail_refresh_token", nextRefreshToken);
      return payload;
    } catch {
      return null;
    } finally {
      if (refreshInFlight?.promise === promise) refreshInFlight = null;
    }
  })();

  refreshInFlight = { token: refreshToken, promise };
  return promise;
}

function clearLocalSession() {
  sessionStorage.removeItem("ail_access_token");
  sessionStorage.removeItem("ail_refresh_token");
  sessionStorage.removeItem("ail_user");
}

export default function AuthGate({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let active = true;
    async function validateSession() {
      let access = sessionStorage.getItem("ail_access_token");
      let refresh = sessionStorage.getItem("ail_refresh_token");

      // Recover when the access token is missing but a refresh session remains.
      if (!access && refresh) {
        const renewed = await renewSession(refresh);
        access = renewed?.data?.access_token ?? null;
        refresh = renewed?.data?.refresh_token ?? refresh;
      }
      if (!access) {
        if (active) router.replace("/login");
        return;
      }

      let response = await fetch("/api/backend/v1/users/me", {
        headers: { Authorization: `Bearer ${access}` },
        cache: "no-store",
      });

      if (response.status === 401 && refresh) {
        // Another navigation may already have rotated this refresh token.
        // Reuse the newest stored pair instead of replaying the old token.
        const latestAccess = sessionStorage.getItem("ail_access_token");
        const latestRefresh = sessionStorage.getItem("ail_refresh_token");
        if (latestAccess && latestRefresh && latestRefresh !== refresh) {
          access = latestAccess;
          refresh = latestRefresh;
          response = await fetch("/api/backend/v1/users/me", {
            headers: { Authorization: `Bearer ${access}` },
            cache: "no-store",
          });
        } else {
          const renewed = await renewSession(refresh);
          const nextAccess = renewed?.data?.access_token;
          const nextRefresh = renewed?.data?.refresh_token;
          if (nextAccess && nextRefresh) {
            access = nextAccess;
            refresh = nextRefresh;
            response = await fetch("/api/backend/v1/users/me", {
              headers: { Authorization: `Bearer ${access}` },
              cache: "no-store",
            });
          }
        }
      }

      if (!response.ok) {
        if (active) {
          clearLocalSession();
          router.replace("/login");
        }
        return;
      }
      if (active) setReady(true);
    }

    validateSession().catch(() => {
      if (active) {
        clearLocalSession();
        router.replace("/login");
      }
    });
    return () => { active = false; };
  }, [pathname, router]);

  if (!ready) return <div className="flex min-h-screen items-center justify-center text-sm text-slate-500">Checking your session…</div>;
  return <>{children}</>;
}

export function SignOutButton() {
  const router = useRouter();
  async function signOut() {
    const refreshToken = sessionStorage.getItem("ail_refresh_token");
    if (refreshToken) {
      try {
        await fetch("/api/backend/v1/auth/logout", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ refresh_token: refreshToken }),
        });
      } catch { /* Local session is cleared even if the API is unavailable. */ }
    }
    clearLocalSession();
    router.replace("/login");
  }
  return <button onClick={signOut} className="rounded-full border px-3 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50">Sign out</button>;
}
