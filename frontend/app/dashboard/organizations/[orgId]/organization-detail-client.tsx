"use client";

import Link from "next/link";
import { useCallback, useEffect, useMemo, useState } from "react";
import { ArrowLeft, Building2, Copy, LoaderCircle, MailPlus, Pencil, RefreshCw, Shield, Trash2, UserRound, Users } from "lucide-react";
import { apiRequest } from "@/lib/api";

type Organization = { id: string; name: string; slug: string; created_at: string; updated_at: string };
type User = { id: string; email: string; display_name: string };
type Member = { user_id: string; email: string; display_name: string; status: string; permissions: string[]; joined_at: string };
type Invitation = { id: string; organization_id: string; email: string; expires_at: string; created_at: string; status: "pending" | "accepted" | "revoked" | "expired"; permissions: string[] };
type Permission = { key: string; label: string; description: string; group: string };

const permissions: Permission[] = [
  { key: "organization.view", label: "View workspace", description: "Open organization details.", group: "Workspace" },
  { key: "organization.manage", label: "Manage workspace", description: "Rename and administer the workspace.", group: "Workspace" },
  { key: "members.view", label: "View members", description: "See the member directory.", group: "People" },
  { key: "members.invite", label: "Invite members", description: "Create member invitations.", group: "People" },
  { key: "members.manage", label: "Manage members", description: "Change member permissions and remove members.", group: "People" },
  { key: "projects.manage", label: "Manage projects", description: "Create and manage team projects.", group: "Product" },
  { key: "assessments.manage", label: "Manage assessments", description: "Create and manage assessments.", group: "Product" },
  { key: "reports.view", label: "View reports", description: "Access organization reports.", group: "Product" },
];

function message(error: unknown) {
  return error instanceof Error ? error.message : "Something went wrong. Please try again.";
}

function Status({ value }: { value: string }) {
  const styles: Record<string, string> = {
    active: "bg-emerald-50 text-emerald-700",
    pending: "bg-amber-50 text-amber-700",
    accepted: "bg-emerald-50 text-emerald-700",
    revoked: "bg-slate-100 text-slate-500",
    expired: "bg-rose-50 text-rose-700",
    suspended: "bg-rose-50 text-rose-700",
  };
  return <span className={`rounded-full px-2.5 py-1 text-xs font-semibold capitalize ${styles[value] ?? "bg-slate-100 text-slate-600"}`}>{value}</span>;
}

export default function OrganizationDetailClient({ organizationId }: { organizationId: string }) {
  const [organization, setOrganization] = useState<Organization | null>(null);
  const [members, setMembers] = useState<Member[]>([]);
  const [invitations, setInvitations] = useState<Invitation[]>([]);
  const [currentUser, setCurrentUser] = useState<User | null>(null);
  const [currentMembership, setCurrentMembership] = useState<Member | null>(null);
  const [memberAccess, setMemberAccess] = useState(true);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [name, setName] = useState("");
  const [editingName, setEditingName] = useState(false);
  const [email, setEmail] = useState("");
  const [invitePermissions, setInvitePermissions] = useState<string[]>(["organization.view", "members.view"]);
  const [inviteLink, setInviteLink] = useState("");
  const [drafts, setDrafts] = useState<Record<string, string[]>>({});
  const [editingMember, setEditingMember] = useState("");
  const [memberQuery, setMemberQuery] = useState("");
  const [memberStatus, setMemberStatus] = useState("all");
  const [invitationQuery, setInvitationQuery] = useState("");
  const [invitationStatus, setInvitationStatus] = useState("all");

  const load = useCallback(async () => {
    setError("");
    const [org, me, membership] = await Promise.all([
      apiRequest<Organization>(`/organizations/${organizationId}`),
      apiRequest<User>("/users/me"),
      apiRequest<Member>(`/organizations/${organizationId}/members/me`),
    ]);
    setOrganization(org);
    setName(org.name);
    setCurrentUser(me);
    setCurrentMembership(membership);

    if (membership.permissions.includes("members.view")) {
      const rows = await apiRequest<Member[]>(`/organizations/${organizationId}/members`);
      setMembers(rows);
      setMemberAccess(true);
    } else {
      setMembers([]);
      setMemberAccess(false);
    }

    const canManage = membership.permissions.includes("members.manage");
    const canManageWorkspace = membership.permissions.includes("organization.manage");
    const initialPermissions = permissions
      .filter(permission => canManageWorkspace || membership.permissions.includes(permission.key))
      .map(permission => permission.key);
    const preferredPermissions = ["organization.view", "members.view", "members.invite"]
      .filter(value => initialPermissions.includes(value))
      .slice(0, 2);
    setInvitePermissions(preferredPermissions.length ? preferredPermissions : initialPermissions.slice(0, 2));

    if (canManage) {
      const invites = await apiRequest<Invitation[]>(`/organizations/${organizationId}/invitations`);
      setInvitations(invites);
    } else {
      setInvitations([]);
    }
  }, [organizationId]);

  useEffect(() => {
    load().catch(e => setError(message(e))).finally(() => setLoading(false));
  }, [load]);

  const self = currentMembership;
  const isManager = Boolean(self?.permissions.includes("organization.manage"));
  const canInvite = Boolean(self?.permissions.includes("members.invite"));
  const canManageMembers = Boolean(self?.permissions.includes("members.manage"));
  const grantablePermissions = useMemo(
    () => permissions.filter(permission => isManager || self?.permissions.includes(permission.key)),
    [isManager, self],
  );
  const filteredMembers = useMemo(() => {
    const query = memberQuery.trim().toLowerCase();
    return members.filter(member => {
      const matchesQuery = !query || [member.display_name, member.email, ...member.permissions].some(value => value.toLowerCase().includes(query));
      return matchesQuery && (memberStatus === "all" || member.status === memberStatus);
    });
  }, [members, memberQuery, memberStatus]);
  const filteredInvitations = useMemo(() => {
    const query = invitationQuery.trim().toLowerCase();
    return invitations.filter(invitation => {
      const matchesQuery = !query || [invitation.email, ...invitation.permissions].some(value => value.toLowerCase().includes(query));
      return matchesQuery && (invitationStatus === "all" || invitation.status === invitationStatus);
    });
  }, [invitations, invitationQuery, invitationStatus]);

  async function rename(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy("rename"); setError(""); setNotice("");
    try {
      const updated = await apiRequest<Organization>(`/organizations/${organizationId}`, {
        method: "PATCH", body: JSON.stringify({ name }),
      });
      setOrganization(updated); setEditingName(false); setNotice("Workspace name updated.");
    } catch (e) { setError(message(e)); }
    finally { setBusy(""); }
  }

  async function invite(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault(); setBusy("invite"); setError(""); setNotice(""); setInviteLink("");
    try {
      const result = await apiRequest<{ invitation: Invitation; invitation_token: string; delivery: string }>(
        `/organizations/${organizationId}/invitations`,
        { method: "POST", body: JSON.stringify({ email, permissions: invitePermissions }) },
      );
      const link = `${window.location.origin}/dashboard/invitations/accept?organization=${organizationId}#token=${encodeURIComponent(result.invitation_token)}`;
      setInviteLink(link); setEmail(""); setNotice("Invitation created. Copy the secure link and share it with the invited person.");
      await load();
    } catch (e) { setError(message(e)); }
    finally { setBusy(""); }
  }

  async function savePermissions(member: Member) {
    const selected = drafts[member.user_id] ?? member.permissions;
    setBusy(`member:${member.user_id}`); setError(""); setNotice("");
    try {
      await apiRequest<{ updated: boolean }>(
        `/organizations/${organizationId}/members/${member.user_id}/permissions`,
        { method: "PATCH", body: JSON.stringify({ permissions: selected }) },
      );
      setEditingMember(""); setDrafts(current => { const next = { ...current }; delete next[member.user_id]; return next; });
      setNotice(`Permissions updated for ${member.email}.`); await load();
    } catch (e) { setError(message(e)); }
    finally { setBusy(""); }
  }

  async function removeMember(member: Member) {
    if (!window.confirm(`Remove ${member.email} from this workspace? They will lose access immediately.`)) return;
    setBusy(`member:${member.user_id}`); setError(""); setNotice("");
    try {
      await apiRequest<{ removed: boolean }>(`/organizations/${organizationId}/members/${member.user_id}`, { method: "DELETE" });
      setNotice(`${member.email} was removed.`); await load();
    } catch (e) { setError(message(e)); }
    finally { setBusy(""); }
  }

  async function reissueInvitation(invitation: Invitation) {
    setBusy(`invite:${invitation.id}`); setError(""); setNotice(""); setInviteLink("");
    try {
      const result = await apiRequest<{ invitation: Invitation; invitation_token: string }>(
        `/organizations/${organizationId}/invitations`,
        { method: "POST", body: JSON.stringify({ email: invitation.email, permissions: invitation.permissions }) },
      );
      const link = `${window.location.origin}/dashboard/invitations/accept?organization=${organizationId}#token=${encodeURIComponent(result.invitation_token)}`;
      setInviteLink(link);
      if (invitation.status === "pending") {
        try {
          await apiRequest<{ revoked: boolean }>(`/organizations/${organizationId}/invitations/${invitation.id}`, { method: "DELETE" });
          setNotice("A replacement invitation was created and the previous link was revoked. Copy the new link below.");
        } catch {
          setNotice("A new invitation was created, but the previous link could not be revoked. Revoke the older invitation manually.");
        }
      } else {
        setNotice("A new invitation link was created. Copy and share it with the teammate.");
      }
      await load();
    } catch (e) { setError(message(e)); }
    finally { setBusy(""); }
  }

  async function revokeInvitation(invitation: Invitation) {
    if (!window.confirm(`Revoke the invitation for ${invitation.email}?`)) return;
    setBusy(`invite:${invitation.id}`); setError(""); setNotice("");
    try {
      await apiRequest<{ revoked: boolean }>(`/organizations/${organizationId}/invitations/${invitation.id}`, { method: "DELETE" });
      setNotice("Invitation revoked."); await load();
    } catch (e) { setError(message(e)); }
    finally { setBusy(""); }
  }

  async function copyLink() {
    try { await navigator.clipboard.writeText(inviteLink); setNotice("Invitation link copied."); }
    catch { setError("Clipboard access is unavailable. Select and copy the invitation link manually."); }
  }

  if (loading) return <div className="flex items-center gap-3 py-16 text-sm text-slate-500"><LoaderCircle className="animate-spin" size={18}/> Loading organization…</div>;
  if (!organization) return <section className="rounded-2xl border bg-white p-8"><p role="alert" className="text-sm text-rose-700">{error || "Organization not found."}</p><Link className="mt-5 inline-flex items-center gap-2 text-sm font-semibold" href="/dashboard/organizations"><ArrowLeft size={16}/> All organizations</Link></section>;

  return <section className="space-y-8">
    <Link href="/dashboard/organizations" className="inline-flex items-center gap-2 text-sm font-semibold text-slate-500 hover:text-slate-900"><ArrowLeft size={16}/> All organizations</Link>
    <div className="rounded-3xl border bg-white p-6 sm:p-8">
      <div className="flex flex-wrap items-start justify-between gap-5">
        <div className="flex items-start gap-4"><span className="rounded-2xl bg-lime-100 p-4"><Building2 size={24}/></span><div><p className="text-xs font-bold tracking-widest text-slate-400">ORGANIZATION WORKSPACE</p><h1 className="mt-2 text-3xl font-bold">{organization.name}</h1><p className="mt-1 text-sm text-slate-500">{organization.slug}</p></div></div>
        {isManager && <button onClick={() => setEditingName(value => !value)} className="inline-flex items-center gap-2 rounded-xl border px-4 py-2.5 text-sm font-semibold"><Pencil size={15}/> Rename</button>}
      </div>
      {editingName && <form onSubmit={rename} className="mt-6 flex flex-wrap gap-3"><input aria-label="New organization name" required minLength={2} maxLength={120} value={name} onChange={e => setName(e.target.value)} className="min-w-0 flex-1 rounded-xl border px-4 py-3 text-sm"/><button disabled={busy === "rename"} className="rounded-xl bg-ink px-5 py-3 text-sm font-semibold text-white disabled:opacity-50">{busy === "rename" ? "Saving…" : "Save name"}</button></form>}
      <div className="mt-6 flex flex-wrap gap-5 border-t pt-5 text-sm text-slate-500"><span className="inline-flex items-center gap-2"><Users size={16}/> {memberAccess ? `${members.length} members` : "Member list restricted"}</span><span>Created {new Date(organization.created_at).toLocaleDateString()}</span></div>
    </div>

    {(error || notice) && <div role={error ? "alert" : "status"} className={`rounded-xl p-4 text-sm ${error ? "bg-rose-50 text-rose-700" : "bg-emerald-50 text-emerald-700"}`}>{error || notice}</div>}

    {canInvite && <div className="rounded-2xl border bg-white p-6">
      <div className="flex items-center gap-3"><span className="rounded-xl bg-slate-100 p-3"><MailPlus size={19}/></span><div><h2 className="font-bold">Invite a teammate</h2><p className="mt-1 text-sm text-slate-500">Create a one-time invitation link, valid for seven days.</p></div></div>
      <form onSubmit={invite} className="mt-5 space-y-5">
        <label className="block text-sm font-semibold">Email address<input type="email" required maxLength={254} value={email} onChange={e => setEmail(e.target.value)} placeholder="teammate@company.com" className="mt-2 w-full rounded-xl border px-4 py-3 font-normal outline-none focus:border-slate-500"/></label>
        <div><p className="text-sm font-semibold">Access permissions</p><div className="mt-3 grid gap-3 sm:grid-cols-2">{grantablePermissions.map(permission=><label key={permission.key} className="flex cursor-pointer items-start gap-3 rounded-xl border p-3"><input type="checkbox" checked={invitePermissions.includes(permission.key)} onChange={e => setInvitePermissions(current => e.target.checked ? [...current, permission.key] : current.filter(value => value !== permission.key))} className="mt-1 accent-lime-600"/><span><span className="block text-sm font-semibold">{permission.label}</span><span className="mt-0.5 block text-xs leading-5 text-slate-500">{permission.description}</span></span></label>)}</div></div>
        <button disabled={busy === "invite" || invitePermissions.length === 0} className="rounded-xl bg-ink px-5 py-3 text-sm font-semibold text-white disabled:opacity-50">{busy === "invite" ? "Creating invitation…" : "Create invitation"}</button>
      </form>
      {inviteLink && <div className="mt-5 rounded-xl border border-emerald-200 bg-emerald-50 p-4"><p className="text-sm font-semibold text-emerald-800">Invitation link ready</p><div className="mt-3 flex flex-wrap gap-2"><input readOnly aria-label="Invitation link" value={inviteLink} className="min-w-0 flex-1 rounded-lg border bg-white px-3 py-2 text-xs"/><button onClick={copyLink} className="inline-flex items-center gap-2 rounded-lg bg-emerald-700 px-4 py-2 text-xs font-semibold text-white"><Copy size={14}/> Copy link</button></div><p className="mt-2 text-xs text-emerald-800">The link is shown only once. Save it now; the server stores only a hash of the invitation token.</p></div>}
    </div>}

    <div className="rounded-2xl border bg-white p-6">
      <div className="flex flex-wrap items-center justify-between gap-3"><div className="flex items-center gap-3"><span className="rounded-xl bg-slate-100 p-3"><Users size={19}/></span><div><h2 className="font-bold">Members</h2><p className="mt-1 text-sm text-slate-500">People and their workspace access.</p></div></div><button onClick={() => load().catch(e => setError(message(e)))} className="inline-flex items-center gap-2 rounded-lg border px-3 py-2 text-xs font-semibold"><RefreshCw size={14}/> Refresh</button></div>
      {!memberAccess ? <p className="mt-5 rounded-xl bg-slate-50 p-5 text-sm text-slate-500">You do not have permission to view the member directory.</p> : members.length === 0 ? <p className="mt-5 text-sm text-slate-500">No active members found.</p> : <><div className="mt-5 grid gap-3 sm:grid-cols-[1fr_180px]"><label className="text-xs font-semibold text-slate-500">Search members<input type="search" value={memberQuery} onChange={event => setMemberQuery(event.target.value)} placeholder="Name, email or permission" className="mt-1.5 w-full rounded-xl border px-3 py-2.5 text-sm font-normal text-slate-900"/></label><label className="text-xs font-semibold text-slate-500">Member status<select value={memberStatus} onChange={event => setMemberStatus(event.target.value)} className="mt-1.5 w-full rounded-xl border bg-white px-3 py-2.5 text-sm font-normal text-slate-900"><option value="all">All statuses</option><option value="active">Active</option><option value="suspended">Suspended</option></select></label></div><p className="mt-3 text-xs text-slate-400">Showing {filteredMembers.length} of {members.length} members</p><div className="mt-3 divide-y">{filteredMembers.length === 0 ? <p className="py-6 text-sm text-slate-500">No members match your search or status filter.</p> : filteredMembers.map(member => <div key={member.user_id} className="py-5 first:pt-0 last:pb-0"><div className="flex flex-wrap items-start justify-between gap-4"><div className="flex min-w-0 items-start gap-3"><span className="rounded-xl bg-slate-100 p-3"><UserRound size={18}/></span><div className="min-w-0"><p className="break-all text-sm font-semibold">{member.display_name || member.email}{member.user_id === currentUser?.id && <span className="ml-2 text-xs font-normal text-slate-400">(you)</span>}</p><p className="mt-1 break-all text-xs text-slate-500">{member.email}</p><div className="mt-2 flex flex-wrap gap-1.5"><Status value={member.status}/>{member.permissions.map(permission=><span key={permission} className="rounded-md bg-slate-100 px-2 py-1 text-[10px] text-slate-600">{permission}</span>)}</div></div></div>{canManageMembers && member.status === "active" && <div className="flex gap-2"><button onClick={() => { setEditingMember(editingMember === member.user_id ? "" : member.user_id); setDrafts(current => ({ ...current, [member.user_id]: [...member.permissions] })); }} className="rounded-lg border px-3 py-2 text-xs font-semibold">Permissions</button>{(isManager || member.user_id === currentUser?.id || !member.permissions.includes("organization.manage")) && <button onClick={() => removeMember(member)} disabled={busy === `member:${member.user_id}`} aria-label={`Remove ${member.email}`} className="rounded-lg border border-rose-200 p-2 text-rose-700 disabled:opacity-50"><Trash2 size={15}/></button>}</div>}</div>
        {editingMember === member.user_id && <div className="mt-4 rounded-xl bg-slate-50 p-4"><p className="mb-3 inline-flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-slate-500"><Shield size={14}/> Assign permissions</p><div className="grid gap-2 sm:grid-cols-2">{grantablePermissions.map(permission=><label key={permission.key} className="flex items-center gap-2 text-xs"><input type="checkbox" checked={(drafts[member.user_id] ?? member.permissions).includes(permission.key)} onChange={e => setDrafts(current => ({ ...current, [member.user_id]: e.target.checked ? [...(current[member.user_id] ?? member.permissions), permission.key] : (current[member.user_id] ?? member.permissions).filter(value => value !== permission.key) }))} className="accent-lime-600"/>{permission.label}</label>)}</div><div className="mt-4 flex gap-2"><button onClick={() => savePermissions(member)} disabled={busy === `member:${member.user_id}`} className="rounded-lg bg-ink px-4 py-2 text-xs font-semibold text-white disabled:opacity-50">{busy === `member:${member.user_id}` ? "Saving…" : "Save permissions"}</button><button onClick={() => setEditingMember("")} className="rounded-lg border px-4 py-2 text-xs font-semibold">Cancel</button></div></div>}
      </div>)}</div></>}
    </div>

    {canManageMembers && <div className="rounded-2xl border bg-white p-6">
      <div className="flex items-center gap-3"><span className="rounded-xl bg-slate-100 p-3"><MailPlus size={19}/></span><div><h2 className="font-bold">Invitations</h2><p className="mt-1 text-sm text-slate-500">Track pending, accepted, revoked and expired invitations.</p></div></div>
      {invitations.length === 0 ? <p className="mt-5 text-sm text-slate-500">No invitations have been created yet.</p> : <><div className="mt-5 grid gap-3 sm:grid-cols-[1fr_180px]"><label className="text-xs font-semibold text-slate-500">Search invitations<input type="search" value={invitationQuery} onChange={event => setInvitationQuery(event.target.value)} placeholder="Email or permission" className="mt-1.5 w-full rounded-xl border px-3 py-2.5 text-sm font-normal text-slate-900"/></label><label className="text-xs font-semibold text-slate-500">Invitation status<select value={invitationStatus} onChange={event => setInvitationStatus(event.target.value)} className="mt-1.5 w-full rounded-xl border bg-white px-3 py-2.5 text-sm font-normal text-slate-900"><option value="all">All statuses</option><option value="pending">Pending</option><option value="accepted">Accepted</option><option value="revoked">Revoked</option><option value="expired">Expired</option></select></label></div><p className="mt-3 text-xs text-slate-400">Showing {filteredInvitations.length} of {invitations.length} invitations</p><div className="mt-3 overflow-x-auto"><table className="w-full min-w-[560px] text-left text-sm"><thead><tr className="border-b text-xs text-slate-400"><th className="pb-3 font-semibold">EMAIL</th><th className="pb-3 font-semibold">STATUS</th><th className="pb-3 font-semibold">EXPIRES</th><th className="pb-3 font-semibold">ACCESS</th><th className="pb-3"/></tr></thead><tbody>{filteredInvitations.map(invitation=><tr key={invitation.id} className="border-b last:border-0"><td className="py-4 font-medium">{invitation.email}</td><td className="py-4"><Status value={invitation.status}/></td><td className="py-4 text-xs text-slate-500">{new Date(invitation.expires_at).toLocaleDateString()}</td><td className="py-4"><div className="flex max-w-52 flex-wrap gap-1">{invitation.permissions.map(permission=><span key={permission} className="rounded bg-slate-100 px-1.5 py-1 text-[10px] text-slate-600">{permission}</span>)}</div></td><td className="py-4 text-right">{canInvite && invitation.status !== "accepted" && <div className="flex justify-end gap-2"><button onClick={() => reissueInvitation(invitation)} disabled={busy === `invite:${invitation.id}`} className="rounded-lg border px-3 py-2 text-xs font-semibold disabled:opacity-50">{busy === `invite:${invitation.id}` ? "Working…" : "Reissue link"}</button>{invitation.status === "pending" && <button onClick={() => revokeInvitation(invitation)} disabled={busy === `invite:${invitation.id}`} className="rounded-lg border border-rose-200 px-3 py-2 text-xs font-semibold text-rose-700 disabled:opacity-50">Revoke</button>}</div>}</td></tr>)}</tbody></table></div></>}
    </div>}
  </section>;
}
