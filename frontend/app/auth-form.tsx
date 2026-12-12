"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";

type Props = { mode: "login" | "register" };
type AuthPayload = {
  data?: {
    user?: unknown;
    tokens?: { access_token?: string; refresh_token?: string };
    verification_required?: boolean;
    verification_url?: string;
  };
  error?: { code?: string; message?: string };
};

export default function AuthForm({ mode }: Props) {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [verificationUrl, setVerificationUrl] = useState("");
  const [needsVerification, setNeedsVerification] = useState(false);
  const [busy, setBusy] = useState(false);
  const [resending, setResending] = useState(false);
  const isRegister = mode === "register";

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setNotice("");
    setVerificationUrl("");
    setNeedsVerification(false);
    setBusy(true);
    try {
      const response = await fetch(`/api/backend/v1/auth/${mode}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(isRegister
          ? { email, display_name: displayName, password }
          : { email, password }),
      });
      const payload = await response.json() as AuthPayload;
      if (!response.ok) {
        setError(payload.error?.message ?? "Unable to complete your request.");
        setNeedsVerification(payload.error?.code === "email_not_verified");
        return;
      }
      const result = payload.data;
      if (isRegister && result?.verification_required) {
        setNotice("Your account has been created. Verify your email address before signing in.");
        setVerificationUrl(result.verification_url ?? "");
        return;
      }
      const tokens = result?.tokens;
      if (!result || !tokens?.access_token || !tokens.refresh_token) {
        setError("The API response did not contain a valid session.");
        return;
      }
      sessionStorage.setItem("ail_access_token", tokens.access_token);
      sessionStorage.setItem("ail_refresh_token", tokens.refresh_token);
      sessionStorage.setItem("ail_user", JSON.stringify(result.user));
      router.replace("/dashboard");
      router.refresh();
    } catch {
      setError("Could not reach the API. Check that the backend is running.");
    } finally {
      setBusy(false);
    }
  }

  async function resendVerification() {
    setError("");
    setNotice("");
    setVerificationUrl("");
    setResending(true);
    try {
      const response = await fetch("/api/backend/v1/auth/resend-verification", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email }),
      });
      const payload = await response.json() as AuthPayload;
      if (!response.ok) throw new Error(payload.error?.message ?? "Unable to resend verification email.");
      setNotice(payload.data?.verification_url
        ? "Use the new verification link below."
        : "If this account needs verification, a new link has been sent.");
      setVerificationUrl(payload.data?.verification_url ?? "");
    } catch (e) {
      setError(e instanceof Error ? e.message : "Unable to resend verification email.");
    } finally {
      setResending(false);
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 px-5 py-12">
      <section className="w-full max-w-md rounded-3xl border bg-white p-8 shadow-soft sm:p-10">
        <Link href="/" className="text-sm font-bold text-slate-500">AI Engineering Lab</Link>
        <h1 className="mt-8 text-3xl font-bold">{isRegister ? "Create your account" : "Welcome back"}</h1>
        <p className="mt-2 text-sm leading-6 text-slate-500">
          {isRegister ? "Create an account to access your engineering workspace." : "Sign in to continue to your engineering workspace."}
        </p>
        <form onSubmit={submit} className="mt-8 space-y-5">
          {isRegister && <label className="block text-sm font-semibold">Display name
            <input required minLength={2} maxLength={100} value={displayName} onChange={e => setDisplayName(e.target.value)} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" autoComplete="name" />
          </label>}
          <label className="block text-sm font-semibold">Email
            <input required type="email" maxLength={254} value={email} onChange={e => setEmail(e.target.value)} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" autoComplete="email" />
          </label>
          <label className="block text-sm font-semibold">Password
            <input required type="password" minLength={isRegister ? 10 : 1} maxLength={72} value={password} onChange={e => setPassword(e.target.value)} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" autoComplete={isRegister ? "new-password" : "current-password"} />
            {isRegister && <span className="mt-1 block text-xs font-normal text-slate-400">Use at least 10 characters.</span>}
          </label>
          {error && <p role="alert" className="rounded-xl bg-red-50 p-3 text-sm text-red-700">{error}</p>}
          {notice && <div className="rounded-xl bg-lime-50 p-3 text-sm text-slate-700"><p>{notice}</p>{verificationUrl && <Link className="mt-2 inline-block font-semibold underline" href={verificationUrl}>Verify email address</Link>}</div>}
          {needsVerification && <button type="button" disabled={resending || !email} onClick={resendVerification} className="w-full rounded-xl border px-4 py-3 text-sm font-semibold disabled:opacity-60">{resending ? "Sending…" : "Resend verification email"}</button>}
          <button disabled={busy} className="w-full rounded-xl bg-ink px-5 py-3.5 font-semibold text-white disabled:opacity-60">
            {busy ? "Please wait…" : isRegister ? "Create account" : "Sign in"}
          </button>
        </form>
        <p className="mt-6 text-center text-sm text-slate-500">
          {isRegister ? "Already have an account? " : "New to the platform? "}
          <Link className="font-semibold text-slate-900 underline underline-offset-4" href={isRegister ? "/login" : "/register"}>
            {isRegister ? "Sign in" : "Create an account"}
          </Link>
        </p>
      </section>
    </main>
  );
}
