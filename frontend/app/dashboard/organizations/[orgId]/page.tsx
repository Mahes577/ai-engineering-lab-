import OrganizationDetailClient from "./organization-detail-client";

export default async function OrganizationDetailPage({ params }: { params: Promise<{ orgId: string }> }) {
  const { orgId } = await params;
  return <OrganizationDetailClient organizationId={orgId} />;
}
