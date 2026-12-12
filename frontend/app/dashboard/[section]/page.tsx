import { notFound } from "next/navigation";
const sections = {
  labs: { title: "Labs", description: "Hands-on engineering environments and guided experiments." },
  challenges: { title: "Challenges", description: "Practice engineering skills through focused challenges." },
  projects: { title: "Projects", description: "Organize collaborative work and build real deliverables." },
  assessments: { title: "Assessments", description: "Evaluate skills against clear, transparent objectives." },
  reports: { title: "Reports", description: "Review activity and understand meaningful outcomes." }
} as const;
export function generateStaticParams() { return Object.keys(sections).map((section) => ({ section })); }
export default async function SectionPage({ params }: { params: Promise<{ section: string }> }) {
  const { section } = await params;
  if (!(section in sections)) notFound();
  const content = sections[section as keyof typeof sections];
  return <section className="rounded-2xl border bg-white p-8 sm:p-12"><p className="text-xs font-bold uppercase tracking-widest text-slate-400">Workspace module</p><h1 className="mt-3 text-3xl font-bold">{content.title}</h1><p className="mt-3 max-w-xl leading-7 text-slate-500">{content.description}</p><p className="mt-8 rounded-xl bg-slate-50 p-5 text-sm text-slate-600">This module is a navigation-ready placeholder. Product workflows will be added here; no simulated data or integrations are presented as real.</p></section>;
}
