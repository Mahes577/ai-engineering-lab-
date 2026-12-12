import Link from "next/link";
import { BookOpen, FlaskConical, Trophy, FolderKanban, ClipboardCheck, ChartNoAxesCombined, Sparkles, Building2 } from "lucide-react";
import AuthGate, { SignOutButton } from "../auth-gate";

const nav = [
  { label: "Learn", href: "/dashboard", icon: BookOpen },
  { label: "Organizations", href: "/dashboard/organizations", icon: Building2 },
  { label: "Labs", href: "/dashboard/labs", icon: FlaskConical },
  { label: "Challenges", href: "/dashboard/challenges", icon: Trophy },
  { label: "Projects", href: "/dashboard/projects", icon: FolderKanban },
  { label: "Assessments", href: "/dashboard/assessments", icon: ClipboardCheck },
  { label: "Reports", href: "/dashboard/reports", icon: ChartNoAxesCombined },
];

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  return <AuthGate>
    <div className="min-h-screen bg-slate-50 md:grid md:grid-cols-[245px_1fr]">
      <aside className="border-b bg-white p-5 md:min-h-screen md:border-b-0 md:border-r">
        <Link href="/" className="flex items-center gap-3 font-bold"><span className="rounded-xl bg-ink p-3 text-accent"><Sparkles size={19} /></span>AI Engineering Lab</Link>
        <p className="mb-3 mt-10 px-3 text-[11px] font-bold uppercase tracking-widest text-slate-400">Workspace</p>
        <nav className="grid grid-cols-3 gap-1 sm:grid-cols-6 md:grid-cols-1">
          {nav.map(({ label, href, icon: Icon }) => <Link key={label} href={href} className="flex items-center gap-3 rounded-xl px-3 py-3 text-sm font-medium text-slate-600 hover:bg-slate-100"><Icon size={18} />{label}</Link>)}
        </nav>
      </aside>
      <div>
        <header className="flex h-[72px] items-center justify-between border-b bg-white px-6">
          <div><p className="text-xs text-slate-400">Workspace</p><p className="font-semibold">Overview</p></div>
          <SignOutButton />
        </header>
        <main className="mx-auto max-w-6xl p-6 sm:p-10">{children}</main>
      </div>
    </div>
  </AuthGate>;
}
