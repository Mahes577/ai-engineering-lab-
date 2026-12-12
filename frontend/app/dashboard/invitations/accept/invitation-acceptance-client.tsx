"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { ArrowLeft, CheckCircle2, LoaderCircle, MailCheck } from "lucide-react";
import { apiRequest } from "@/lib/api";

export default function InvitationAcceptanceClient() {
  const params = useSearchParams();
  const router = useRouter();
  const organization = params.get("organization") ?? "";
  const [token, setToken] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [accepted, setAccepted] = useState(false);

  useEffect(() => {
    // Read the one-time token from the URL fragment so it is not sent to the
    // web server, reverse-proxy access logs, or Referer headers.
    setToken(new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "");
    window.history.replaceState(null, "", window.location.pathname + window.location.search);
  }, []);

  async function accept() {
    setBusy(true); setError("");
    try {
      await apiRequest<{ accepted: boolean }>("/organizations/invitations/accept", {
        method: "POST", body: JSON.stringify({ token }),
      });
      setAccepted(true);
      window.setTimeout(() => router.replace(`/dashboard/organizations/${organization}`), 900);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Unable to accept invitation.");
    } finally {
      setBusy(false);
    }
  }

  if (!token || !organization) return <section className="mx-auto max-w-xl rounded-2xl border bg-white p-8"><h1 className="text-2xl font-bold">Invitation link is incomplete</h1><p className="mt-3 text-sm leading-6 text-slate-500">Open the complete invitation link shared by your organization manager.</p><Link href="/dashboard/organizations" className="mt-6 inline-flex items-center gap-2 text-sm font-semibold"><ArrowLeft size={16}/> Organizations</Link></section>;

  return <section className="mx-auto max-w-xl rounded-2xl border bg-white p-8 sm:p-10">
    <span className="inline-flex rounded-2xl bg-lime-100 p-4"><MailCheck size={24}/></span>
    <p className="mt-6 text-xs font-bold tracking-widest text-slate-400">TEAM INVITATION</p>
    <h1 className="mt-2 text-3xl font-bold">Join this organization</h1>
    <p className="mt-3 text-sm leading-7 text-slate-500">Accept the invitation using the account whose email address received this link. The invitation is single-use and expires after seven days.</p>
    {accepted ? <p role="status" className="mt-6 flex items-center gap-2 rounded-xl bg-emerald-50 p-4 text-sm font-semibold text-emerald-800"><CheckCircle2 size={18}/> Invitation accepted. Opening your workspace…</p> : <>
      {error && <p role="alert" className="mt-5 rounded-xl bg-rose-50 p-4 text-sm text-rose-700">{error}</p>}
      <button onClick={accept} disabled={busy} className="mt-7 inline-flex w-full items-center justify-center gap-2 rounded-xl bg-ink px-5 py-3.5 text-sm font-semibold text-white disabled:opacity-50">{busy && <LoaderCircle size={16} className="animate-spin"/>}{busy ? "Accepting…" : "Accept invitation"}</button>
    </>}
    <Link href="/dashboard/organizations" className="mt-5 inline-flex items-center gap-2 text-sm font-semibold text-slate-500"><ArrowLeft size={15}/> Back to organizations</Link>
  </section>;
}
