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

const organizations = await call("/api/backend/v1/organizations", { token: tokens.access_token });
assert(organizations.status === 200 && organizations.payload.data.some(item => item.id === created.payload.data.id), "created organization was not listed");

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
  token: tokens.access_token,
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

console.log("Phase 2 API/frontend proxy smoke test passed: registration, verification, resend, login, profile, organization create/list, refresh rotation, replay rejection, and logout.");
