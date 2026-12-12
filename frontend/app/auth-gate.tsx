"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

export default function AuthGate({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let active = true;
    const token = sessionStorage.getItem("ail_access_token");
    if (!token) {
      router.replace("/login");
      return () => { active = false; };
    }
    fetch("/api/backend/v1/users/me", {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    }).then(async response => {
      if (!response.ok) {
        sessionStorage.removeItem("ail_access_token");
        sessionStorage.removeItem("ail_refresh_token");
        sessionStorage.removeItem("ail_user");
        if (active) router.replace("/login");
        return;
      }
      if (active) setReady(true);
    }).catch(() => {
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
    if (refreshToken) {
      try {
        await fetch("/api/backend/v1/auth/logout", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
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
