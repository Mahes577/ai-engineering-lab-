import { Suspense } from "react";
import InvitationAcceptanceClient from "./invitation-acceptance-client";

export default function AcceptInvitationPage() {
  return <Suspense fallback={<div className="rounded-2xl border bg-white p-8 text-sm text-slate-500">Loading invitation…</div>}>
    <InvitationAcceptanceClient />
  </Suspense>;
}
