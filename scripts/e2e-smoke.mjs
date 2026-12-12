const base = process.env.E2E_BASE_URL ?? "http://127.0.0.1:3000";

async function call(path, { method = "GET", body, token } = {}) {
  const headers = {};
  if (body !== undefined) headers["content-type"] = "application/json";
  if (token) headers.authorization = `Bearer ${token}`;
  const response = await fetch(`${base}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
  });
  const payload = await response.json().catch(() => ({}));
  return { status: response.status, payload };
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

function verificationToken(url) {
  assert(typeof url === "string", "development verification URL was not returned");
  const parsed = new URL(url);
  const token = parsed.searchParams.get("token");
  assert(token, "verification URL did not contain a token");
  return token;
}

const suffix = `${Date.now()}-${Math.random().toString(16).slice(2)}`;
const email = `phase2-${suffix}@example.test`;
const password = "correct-horse-battery-123";

const registered = await call("/api/backend/v1/auth/register", {
  method: "POST",
  body: { email, display_name: "Phase Two E2E", password },
});
assert(registered.status === 201, `registration failed: ${JSON.stringify(registered.payload)}`);
assert(registered.payload.data.verification_required === true, "registration did not require email verification");
const firstToken = verificationToken(registered.payload.data.verification_url);

const blockedLogin = await call("/api/backend/v1/auth/login", {
  method: "POST",
  body: { email, password },
});
assert(blockedLogin.status === 403 && blockedLogin.payload.error?.code === "email_not_verified", "unverified login was not blocked");

const resent = await call("/api/backend/v1/auth/resend-verification", {
  method: "POST",
  body: { email },
});
assert(resent.status === 202, "verification resend failed");
const activeToken = verificationToken(resent.payload.data.verification_url);

const oldTokenResult = await call("/api/backend/v1/auth/verify-email", {
  method: "POST",
  body: { token: firstToken },
});
assert(oldTokenResult.status === 400, "resend did not revoke the previous verification token");

const verified = await call("/api/backend/v1/auth/verify-email", {
  method: "POST",
  body: { token: activeToken },
});
assert(verified.status === 200 && verified.payload.data.verified === true, "email verification failed");

const reused = await call("/api/backend/v1/auth/verify-email", {
  method: "POST",
  body: { token: activeToken },
});
assert(reused.status === 400, "verification token was reusable");

const loggedIn = await call("/api/backend/v1/auth/login", {
  method: "POST",
  body: { email, password },
});
assert(loggedIn.status === 200, `login failed: ${JSON.stringify(loggedIn.payload)}`);
const tokens = loggedIn.payload.data.tokens;
assert(tokens?.access_token && tokens?.refresh_token, "login did not issue both tokens");

const profile = await call("/api/backend/v1/users/me", { token: tokens.access_token });
assert(profile.status === 200 && profile.payload.data.email_verified_at, `authenticated profile was not returned: status=${profile.status} payload=${JSON.stringify(profile.payload)}`);

const created = await call("/api/backend/v1/organizations", {
  method: "POST",
  token: tokens.access_token,
  body: { name: "Phase Two Workspace", slug: `phase-two-${suffix}` },
});
assert(created.status === 201, `organization creation failed: ${JSON.stringify(created.payload)}`);

const ownMembership = await call(`/api/backend/v1/organizations/${created.payload.data.id}/members/me`, {
  token: tokens.access_token,
});
assert(ownMembership.status === 200 && ownMembership.payload.data.permissions.includes("members.manage"), "current owner membership permissions were not returned");

const organizations = await call("/api/backend/v1/organizations", { token: tokens.access_token });
assert(organizations.status === 200 && organizations.payload.data.some(item => item.id === created.payload.data.id), "created organization was not listed");

// Exercise invitation acceptance, permission boundaries, and invitation revocation end to end.
async function createVerifiedIdentity(label) {
  const identityEmail = `phase2-${label.toLowerCase().replace(/[^a-z0-9]+/g, "-")}-${suffix}@example.test`;
  const registration = await call("/api/backend/v1/auth/register", {
    method: "POST",
    body: { email: identityEmail, display_name: label, password },
  });
  assert(registration.status === 201, `secondary registration failed: ${JSON.stringify(registration.payload)}`);
  const token = verificationToken(registration.payload.data.verification_url);
  const verification = await call("/api/backend/v1/auth/verify-email", {
    method: "POST",
    body: { token },
  });
  assert(verification.status === 200, "secondary account verification failed");
  const login = await call("/api/backend/v1/auth/login", {
    method: "POST",
    body: { email: identityEmail, password },
  });
  assert(login.status === 200, "secondary account login failed");
  return { email: identityEmail, tokens: login.payload.data.tokens };
}

const member = await createVerifiedIdentity("Phase Two Member");
const invitation = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  method: "POST",
  token: tokens.access_token,
  body: { email: member.email, permissions: ["members.view"] },
});
assert(invitation.status === 201, `invitation creation failed: ${JSON.stringify(invitation.payload)}`);

const accepted = await call("/api/backend/v1/organizations/invitations/accept", {
  method: "POST",
  token: member.tokens.access_token,
  body: { token: invitation.payload.data.invitation_token },
});
assert(accepted.status === 200 && accepted.payload.data.accepted === true, "invitation acceptance failed");

const memberSelf = await call(`/api/backend/v1/organizations/${created.payload.data.id}/members/me`, {
  token: member.tokens.access_token,
});
assert(memberSelf.status === 200 && memberSelf.payload.data.permissions.includes("members.view"), "invited member could not read own permission context");

const acceptedInvitations = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  token: tokens.access_token,
});
assert(acceptedInvitations.status === 200 && acceptedInvitations.payload.data.find(item => item.id === invitation.payload.data.invitation.id)?.status === "accepted", "accepted invitation status was not reflected in listing");

const memberList = await call(`/api/backend/v1/organizations/${created.payload.data.id}/members`, {
  token: tokens.access_token,
});
assert(memberList.status === 200, "owner could not list organization members");
const memberRecord = memberList.payload.data.find(item => item.email === member.email);
assert(memberRecord, "accepted member was not listed");

const deniedInvite = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  method: "POST",
  token: member.tokens.access_token,
  body: { email: `unauthorized-${suffix}@example.test`, permissions: ["members.view"] },
});
assert(deniedInvite.status === 403, "member without members.invite permission could create an invitation");

const pendingInvitee = await createVerifiedIdentity("Revocation Target");
const pendingInvitation = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  method: "POST",
  token: tokens.access_token,
  body: { email: pendingInvitee.email, permissions: ["members.view"] },
});
assert(pendingInvitation.status === 201, "pending invitation creation failed");

const listedInvitations = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  token: tokens.access_token,
});
assert(listedInvitations.status === 200, "organization owner could not list invitations");
const pendingRecord = listedInvitations.payload.data.find(item => item.id === pendingInvitation.payload.data.invitation.id);
assert(pendingRecord?.status === "pending" && pendingRecord.permissions.includes("members.view"), "pending invitation status or permissions were not returned");

const deniedInvitationList = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  token: member.tokens.access_token,
});
assert(deniedInvitationList.status === 403, "member without members.manage could list invitations");

const revoked = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations/${pendingInvitation.payload.data.invitation.id}`, {
  method: "DELETE",
  token: tokens.access_token,
});
assert(revoked.status === 200 && revoked.payload.data.revoked === true, "invitation revocation failed");

const revokedList = await call(`/api/backend/v1/organizations/${created.payload.data.id}/invitations`, {
  token: tokens.access_token,
});
assert(revokedList.status === 200 && revokedList.payload.data.find(item => item.id === pendingInvitation.payload.data.invitation.id)?.status === "revoked", "revoked invitation status was not reflected in listing");

const revokedAcceptance = await call("/api/backend/v1/organizations/invitations/accept", {
  method: "POST",
  token: pendingInvitee.tokens.access_token,
  body: { token: pendingInvitation.payload.data.invitation_token },
});
assert(revokedAcceptance.status === 400, "revoked invitation was accepted");

const refreshed = await call("/api/backend/v1/auth/refresh", {
  method: "POST",
  body: { refresh_token: tokens.refresh_token },
});
assert(refreshed.status === 200, "refresh token rotation failed");
const rotated = refreshed.payload.data;

const replay = await call("/api/backend/v1/auth/refresh", {
  method: "POST",
  body: { refresh_token: tokens.refresh_token },
});
assert(replay.status === 401, "rotated refresh token replay was accepted");

const logout = await call("/api/backend/v1/auth/logout", {
  method: "POST",
  body: { refresh_token: rotated.refresh_token },
});
assert(logout.status === 200, "logout did not revoke refresh token");

const afterLogout = await call("/api/backend/v1/auth/refresh", {
  method: "POST",
  body: { refresh_token: rotated.refresh_token },
});
assert(afterLogout.status === 401, "logged-out refresh token was accepted");

const unknownResend = await call("/api/backend/v1/auth/resend-verification", {
  method: "POST",
  body: { email: `missing-${suffix}@example.test` },
});
assert(unknownResend.status === 202 && !unknownResend.payload.data.verification_url, "resend endpoint disclosed an unknown account");

console.log("Phase 2 API/frontend proxy smoke test passed: registration, verification, resend, login, profile, organization create/list, invitation acceptance/revocation, permission denial, refresh rotation/replay rejection, and logout.");
