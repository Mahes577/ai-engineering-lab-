"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { ArrowUpRight, Building2, LoaderCircle } from "lucide-react";
import { apiRequest } from "@/lib/api";

type Organization = { id: string; name: string; slug: string; created_at: string };

export default function OrganizationsPage() {
  const [items, setItems] = useState<Organization[]>([]);
  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    const organizations = await apiRequest<Organization[]>("/organizations");
    setItems(organizations ?? []);
  }, []);

  useEffect(() => {
    load().catch(e => setError(e instanceof Error ? e.message : "Unable to load organizations."))
      .finally(() => setLoading(false));
  }, [load]);

  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(""); setSaving(true);
    try {
      await apiRequest<Organization>("/organizations", {
        method: "POST", body: JSON.stringify({ name: name.trim(), slug: slug.trim() }),
      });
      setName(""); setSlug(""); await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Unable to create organization.");
    } finally {
      setSaving(false);
    }
  }

  return <section>
    <div className="flex flex-wrap items-end justify-between gap-4">
      <div><p className="text-xs font-bold tracking-widest text-slate-400">TEAM WORKSPACES</p><h1 className="mt-2 text-3xl font-bold">Organizations</h1><p className="mt-2 text-sm text-slate-500">Create a workspace or manage the teams you belong to.</p></div>
      <span className="rounded-full bg-white px-4 py-2 text-xs font-semibold text-slate-500">{items.length} workspace{items.length === 1 ? "" : "s"}</span>
    </div>
    <form onSubmit={create} className="mt-8 grid gap-4 rounded-2xl border bg-white p-6 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
      <label className="text-sm font-semibold">Organization name<input required minLength={2} maxLength={120} value={name} onChange={e => { setName(e.target.value); setSlug(e.target.value.toLowerCase().trim().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "")); }} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" placeholder="Engineering team"/></label>
      <label className="text-sm font-semibold">Workspace slug<input required minLength={2} maxLength={80} pattern="[a-z0-9]+(-[a-z0-9]+)*" value={slug} onChange={e => setSlug(e.target.value)} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" placeholder="engineering-team"/></label>
      <button disabled={saving} className="rounded-xl bg-ink px-5 py-3.5 text-sm font-semibold text-white disabled:opacity-60">{saving ? "Creating…" : "Create workspace"}</button>
    </form>
    {error && <p role="alert" className="mt-4 rounded-xl bg-red-50 p-4 text-sm text-red-700">{error}</p>}
    <div className="mt-8">
      <h2 className="font-bold">Your workspaces</h2>
      {loading ? <p className="mt-4 flex items-center gap-2 text-sm text-slate-500"><LoaderCircle size={16} className="animate-spin"/> Loading organizations…</p> : items.length === 0 ? <p className="mt-4 rounded-2xl border border-dashed p-8 text-sm text-slate-500">No organizations yet. Create your first workspace above.</p> :
        <ul className="mt-4 grid gap-3 sm:grid-cols-2">{items.map(item => <li key={item.id} className="rounded-2xl border bg-white p-5 transition hover:shadow-soft"><div className="flex items-start justify-between gap-3"><span className="rounded-xl bg-lime-100 p-3"><Building2 size={20}/></span><span className="text-xs text-slate-400">Created {new Date(item.created_at).toLocaleDateString()}</span></div><h3 className="mt-5 font-bold">{item.name}</h3><p className="mt-1 text-sm text-slate-500">{item.slug}</p><Link href={`/dashboard/organizations/${item.id}`} className="mt-5 inline-flex items-center gap-2 text-sm font-semibold">Open workspace <ArrowUpRight size={15}/></Link></li>)}</ul>}
    </div>
  </section>;
}
