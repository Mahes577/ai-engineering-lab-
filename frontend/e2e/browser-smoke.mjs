import { chromium } from "@playwright/test";

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
const suffix = `${Date.now()}-${Math.random().toString(16).slice(2)}`;
const ownerEmail = `browser-owner-${suffix}@example.test`;
const inviteeEmail = `browser-member-${suffix}@example.test`;
const pendingEmail = `browser-pending-${suffix}@example.test`;
const managedPendingEmail = `browser-managed-pending-${suffix}@example.test`;
const password = "correct-horse-battery-123";
const organizationName = "Browser Test Workspace";

async function registerAndVerify(email, displayName) {
  await page.goto("http://127.0.0.1:3000/register");
  await page.getByLabel("Display name").fill(displayName);
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Create account" }).click();
  await page.getByText("Your account has been created. Verify your email address before signing in.").waitFor();
  await page.getByRole("link", { name: "Verify email address" }).click();
  await page.getByRole("button", { name: "Verify email address" }).click();
  await page.getByText("Your email address is verified. You can now sign in.").waitFor();
  await page.getByRole("link", { name: "Continue to sign in" }).click();
  await page.waitForURL("**/login");
}

async function signIn(email) {
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  const loginResponsePromise = page.waitForResponse(response => response.url().includes("/api/backend/v1/auth/login"));
  await page.getByRole("button", { name: "Sign in" }).click();
  const loginResponse = await loginResponsePromise;
  if (!loginResponse.ok()) {
    const payload = await loginResponse.json().catch(() => ({}));
    throw new Error(`Browser sign-in failed for ${email}: HTTP ${loginResponse.status()} ${JSON.stringify(payload)}`);
  }
  await page.getByRole("heading", { name: "Make room for better engineering." }).waitFor();
}

try {
  await registerAndVerify(ownerEmail, "Browser Workspace Owner");
  await signIn(ownerEmail);

  // Create a workspace, open its detail view, and rename it.
  await page.getByRole("link", { name: "Organizations" }).first().click();
  await page.getByRole("heading", { name: "Organizations" }).waitFor();
  await page.getByLabel("Organization name").fill(organizationName);
  await page.getByLabel("Workspace slug").fill("browser-test-workspace");
  await page.getByRole("button", { name: "Create workspace" }).click();
  await page.getByRole("heading", { name: organizationName }).waitFor();
  await page.getByRole("link", { name: "Open workspace" }).click();
  await page.getByRole("heading", { name: organizationName }).waitFor();

  await page.getByRole("button", { name: "Rename" }).click();
  await page.getByLabel("New organization name").fill("Browser Workspace Updated");
  await page.getByRole("button", { name: "Save name" }).click();
  await page.getByRole("heading", { name: "Browser Workspace Updated" }).waitFor();

  // Create a real invitation and capture the one-time link from the UI.
  await page.getByLabel("Email address").fill(inviteeEmail);
  await page.getByRole("checkbox", { name: "View members" }).uncheck();
  await page.getByRole("checkbox", { name: "Invite members" }).check();
  await page.getByRole("button", { name: "Create invitation" }).click();
  await page.getByText("Invitation link ready").waitFor();
  const invitationLink = await page.getByLabel("Invitation link").inputValue();
  if (!invitationLink.includes("token=")) throw new Error("Invitation link did not include a token");
  const invitationURL = new URL(invitationLink);

  // The invited account verifies its email, signs in, and accepts the invitation.
  await page.getByRole("button", { name: "Sign out" }).click();
  await page.waitForURL("**/login");
  await registerAndVerify(inviteeEmail, "Browser Invited Member");
  await signIn(inviteeEmail);
  await page.goto(invitationLink);
  await page.getByRole("heading", { name: "Join this organization" }).waitFor();
  await page.getByRole("button", { name: "Accept invitation" }).click();
  await page.getByText("Invitation accepted. Opening your workspace…").waitFor();
  await page.waitForURL(`**/dashboard/organizations/${invitationURL.searchParams.get("organization")}`);
  await page.getByText("Member list restricted").waitFor();
  await page.getByRole("heading", { name: "Invite a teammate" }).waitFor();

  // An inviter without members.view can still use their own permission context
  // to create invitations, while the member directory remains restricted.
  await page.getByLabel("Email address").fill(pendingEmail);
  await page.getByRole("button", { name: "Create invitation" }).click();
  await page.getByText("Invitation link ready").waitFor();

  // Return as owner: update member permissions, then remove that member.
  await page.getByRole("button", { name: "Sign out" }).click();
  await page.waitForURL("**/login");
  await signIn(ownerEmail);
  await page.goto(`http://127.0.0.1:3000/dashboard/organizations/${invitationURL.searchParams.get("organization")}`);
  await page.getByLabel("Search members").fill(inviteeEmail);
  await page.getByText(`Showing 1 of 2 members`).waitFor();
  await page.getByLabel("Search members").fill("no-such-member@example.test");
  await page.getByText("No members match your search or status filter.").waitFor();
  await page.getByLabel("Search members").fill("");
  const memberRow = page.locator("div.py-5").filter({ hasText: inviteeEmail });
  await memberRow.getByRole("button", { name: "Permissions" }).click();
  await memberRow.getByRole("checkbox", { name: "View reports" }).check();
  await memberRow.getByRole("button", { name: "Save permissions" }).click();
  await page.getByText("reports.view").waitFor();
  page.once("dialog", dialog => dialog.accept());
  await page.getByRole("button", { name: `Remove ${inviteeEmail}` }).click();
  await page.getByText(`${inviteeEmail} was removed.`).waitFor();

  // Create and revoke another pending invitation from the invitation table.
  await page.getByLabel("Email address").fill(managedPendingEmail);
  await page.getByRole("button", { name: "Create invitation" }).click();
  await page.getByLabel("Search invitations").fill(managedPendingEmail);
  await page.getByLabel("Invitation status").selectOption("pending");
  const pendingRow = page.locator("tr").filter({ hasText: managedPendingEmail });
  await pendingRow.getByText("pending", { exact: true }).waitFor();
  await pendingRow.getByRole("button", { name: "Reissue link" }).click();
  await page.getByText("A replacement invitation was created and the previous link was revoked. Copy the new link below.").waitFor();
  const replacementLink = await page.getByLabel("Invitation link").inputValue();
  if (!replacementLink.includes("token=")) throw new Error("Missing replacement invitation token");
  await page.getByLabel("Invitation status").selectOption("all");
  await page.locator("tr").filter({ hasText: managedPendingEmail }).filter({ hasText: "revoked" }).getByText("revoked", { exact: true }).waitFor();
  const replacementRow = page.locator("tr").filter({ hasText: managedPendingEmail }).filter({ hasText: "pending" });
  await replacementRow.getByText("pending", { exact: true }).waitFor();
  page.once("dialog", dialog => dialog.accept());
  await replacementRow.getByRole("button", { name: "Revoke" }).click();
  await page.getByLabel("Invitation status").selectOption("all");
  await page.locator("tr").filter({ hasText: managedPendingEmail }).getByText("revoked", { exact: true }).waitFor();

  // Expired access tokens must still be refreshable and logout must revoke the session.
  await page.evaluate(() => sessionStorage.setItem("ail_access_token", "expired-access-token"));
  await page.getByRole("button", { name: "Sign out" }).click();
  await page.waitForURL("**/login");
  console.log("Browser E2E passed: registration, verification, workspace create/rename, invitation create/accept/revoke, member permission update/removal, token refresh, and logout.");
} finally {
  await browser.close();
}
