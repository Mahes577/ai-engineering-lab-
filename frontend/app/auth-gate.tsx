"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

type TokenResponse = { data?: { access_token?: string; refresh_token?: string } };

export default function AuthGate({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let active = true;
    async function validateSession() {
      let access = sessionStorage.getItem("ail_access_token");
      const refresh = sessionStorage.getItem("ail_refresh_token");
      if (!access) {
        router.replace("/login");
        return;
      }

      let response = await fetch("/api/backend/v1/users/me", {
        headers: { Authorization: `Bearer ${access}` },
        cache: "no-store",
      });

      if (response.status === 401 && refresh) {
        const renewed = await fetch("/api/backend/v1/auth/refresh", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ refresh_token: refresh }),
          cache: "no-store",
        });
        if (renewed.ok) {
          const payload = await renewed.json() as TokenResponse;
          const nextAccess = payload.data?.access_token;
          const nextRefresh = payload.data?.refresh_token;
          if (nextAccess && nextRefresh) {
            sessionStorage.setItem("ail_access_token", nextAccess);
            sessionStorage.setItem("ail_refresh_token", nextRefresh);
            access = nextAccess;
            response = await fetch("/api/backend/v1/users/me", {
              headers: { Authorization: `Bearer ${access}` },
              cache: "no-store",
            });
          }
        }
      }

      if (!response.ok) {
        sessionStorage.removeItem("ail_access_token");
        sessionStorage.removeItem("ail_refresh_token");
        sessionStorage.removeItem("ail_user");
        if (active) router.replace("/login");
        return;
      }
      if (active) setReady(true);
    }

    validateSession().catch(() => {
      sessionStorage.removeItem("ail_access_token");
      sessionStorage.removeItem("ail_refresh_token");
      sessionStorage.removeItem("ail_user");
      if (active) router.replace("/login");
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
    const accessToken = sessionStorage.getItem("ail_access_token");
    if (refreshToken) {
      try {
        await fetch("/api/backend/v1/auth/logout", {
          method: "POST",
          headers: { "Content-Type": "application/json", Authorization: `Bearer ${accessToken ?? ""}` },
          body: JSON.stringify({ refresh_token: refreshToken }),
        });
      } catch { /* Local session is cleared even if the API is unavailable. */ }
    }
    sessionStorage.removeItem("ail_access_token");
    sessionStorage.removeItem("ail_refresh_token");
    sessionStorage.removeItem("ail_user");
    router.replace("/login");
  }
  return <button onClick={signOut} className="rounded-full border px-3 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50">Sign out</button>;
}
