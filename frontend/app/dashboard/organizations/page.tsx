"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";

type Organization = { id: string; name: string; slug: string; created_at: string };
type APIResponse<T> = { data?: T; error?: { message?: string } };

export default function OrganizationsPage() {
  const [items, setItems] = useState<Organization[]>([]);
  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    const token = sessionStorage.getItem("ail_access_token");
    const response = await fetch("/api/backend/v1/organizations", {
      headers: { Authorization: `Bearer ${token ?? ""}` },
      cache: "no-store",
    });
    const payload = await response.json() as APIResponse<Organization[]>;
    if (!response.ok) throw new Error(payload.error?.message ?? "Unable to load organizations.");
    setItems(payload.data ?? []);
  }, []);

  useEffect(() => {
    load().catch(e => setError(e instanceof Error ? e.message : "Unable to load organizations."))
      .finally(() => setLoading(false));
  }, [load]);

  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSaving(true);
    try {
      const token = sessionStorage.getItem("ail_access_token");
      const response = await fetch("/api/backend/v1/organizations", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${token ?? ""}` },
        body: JSON.stringify({ name, slug }),
      });
      const payload = await response.json() as APIResponse<Organization>;
      if (!response.ok) throw new Error(payload.error?.message ?? "Unable to create organization.");
      setName("");
      setSlug("");
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Unable to create organization.");
    } finally {
      setSaving(false);
    }
  }

  return <section>
    <div className="flex flex-wrap items-end justify-between gap-4">
      <div><p className="text-xs font-bold tracking-widest text-slate-400">TEAM WORKSPACES</p><h1 className="mt-2 text-3xl font-bold">Organizations</h1><p className="mt-2 text-sm text-slate-500">Create a workspace or open one you already belong to.</p></div>
    </div>
    <form onSubmit={create} className="mt-8 grid gap-4 rounded-2xl border bg-white p-6 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
      <label className="text-sm font-semibold">Organization name<input required minLength={2} maxLength={120} value={name} onChange={e => { setName(e.target.value); setSlug(e.target.value.toLowerCase().trim().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "")); }} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" placeholder="Engineering team" /></label>
      <label className="text-sm font-semibold">Workspace slug<input required minLength={2} maxLength={80} pattern="[a-z0-9]+(-[a-z0-9]+)*" value={slug} onChange={e => setSlug(e.target.value)} className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500" placeholder="engineering-team" /></label>
      <button disabled={saving} className="rounded-xl bg-ink px-5 py-3.5 text-sm font-semibold text-white disabled:opacity-60">{saving ? "Creating…" : "Create workspace"}</button>
    </form>
    {error && <p role="alert" className="mt-4 rounded-xl bg-red-50 p-4 text-sm text-red-700">{error}</p>}
    <div className="mt-8">
      <h2 className="font-bold">Your workspaces</h2>
      {loading ? <p className="mt-4 text-sm text-slate-500">Loading organizations…</p> : items.length === 0 ? <p className="mt-4 rounded-2xl border border-dashed p-8 text-sm text-slate-500">No organizations yet. Create your first workspace above.</p> :
        <ul className="mt-4 grid gap-3 sm:grid-cols-2">{items.map(item => <li key={item.id} className="rounded-2xl border bg-white p-5"><h3 className="font-bold">{item.name}</h3><p className="mt-1 text-sm text-slate-500">{item.slug}</p><p className="mt-4 text-xs text-slate-400">Created {new Date(item.created_at).toLocaleDateString()}</p></li>)}</ul>}
    </div>
  </section>;
}
