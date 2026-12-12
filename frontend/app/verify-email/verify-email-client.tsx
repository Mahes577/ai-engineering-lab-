"use client";

import Link from "next/link";
import { useState } from "react";

export default function VerifyEmailClient({ token }: { token: string }) {
  const [status, setStatus] = useState<"ready" | "working" | "success" | "error">(token ? "ready" : "error");
  const [message, setMessage] = useState(token ? "" : "The verification link is missing its token.");

  async function verify() {
    setStatus("working");
    setMessage("");
    try {
      const response = await fetch("/api/backend/v1/auth/verify-email", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ token }),
      });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload?.error?.message ?? "This verification link is invalid or expired.");
      setStatus("success");
      setMessage("Your email address is verified. You can now sign in.");
    } catch (error) {
      setStatus("error");
      setMessage(error instanceof Error ? error.message : "Unable to verify email address.");
    }
  }

  return <main className="flex min-h-screen items-center justify-center bg-slate-50 px-5 py-12">
    <section className="w-full max-w-md rounded-3xl border bg-white p-8 shadow-soft sm:p-10">
      <p className="text-sm font-bold text-slate-500">AI Engineering Lab</p>
      <h1 className="mt-8 text-3xl font-bold">Verify your email</h1>
      <p className="mt-3 text-sm leading-6 text-slate-500">Confirm that you own the email address used to create this account.</p>
      {message && <p role="status" className={`mt-6 rounded-xl p-4 text-sm ${status === "success" ? "bg-lime-50 text-slate-700" : "bg-red-50 text-red-700"}`}>{message}</p>}
      {status === "ready" || status === "working" ? <button onClick={verify} disabled={status === "working"} className="mt-6 w-full rounded-xl bg-ink px-5 py-3.5 font-semibold text-white disabled:opacity-60">{status === "working" ? "Verifying…" : "Verify email address"}</button> : null}
      {status === "success" && <Link href="/login" className="mt-6 block rounded-xl bg-ink px-5 py-3.5 text-center font-semibold text-white">Continue to sign in</Link>}
      {status === "error" && <Link href="/login" className="mt-6 block text-center text-sm font-semibold underline">Back to sign in</Link>}
    </section>
  </main>;
}
