import { chromium } from "@playwright/test";

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
const suffix = `${Date.now()}-${Math.random().toString(16).slice(2)}`;
const email = `browser-${suffix}@example.test`;
const password = "correct-horse-battery-123";

try {
  await page.goto("http://127.0.0.1:3000/register");
  await page.getByLabel("Display name").fill("Browser E2E User");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Create account" }).click();
  await page.getByText("Your account has been created. Verify your email address before signing in.").waitFor();

  await page.getByRole("link", { name: "Verify email address" }).click();
  await page.getByRole("button", { name: "Verify email address" }).click();
  await page.getByText("Your email address is verified. You can now sign in.").waitFor();
  await page.getByRole("link", { name: "Continue to sign in" }).click();

  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await page.getByRole("heading", { name: "Make room for better engineering." }).waitFor();

  // Force an expired access token while retaining the refresh token.
  // Navigation must transparently rotate the session and keep the user signed in.
  await page.evaluate(() => sessionStorage.setItem("ail_access_token", "expired-access-token"));
  await page.getByRole("link", { name: "Organizations" }).first().click();
  await page.getByRole("heading", { name: "Organizations" }).waitFor();
  await page.getByLabel("Organization name").fill("Browser Test Workspace");
  await page.getByRole("button", { name: "Create workspace" }).click();
  await page.getByRole("heading", { name: "Browser Test Workspace" }).waitFor();

  // Logout must still revoke the refresh session when the access token has expired.
  await page.evaluate(() => sessionStorage.setItem("ail_access_token", "expired-access-token"));
  const logoutResponsePromise = page.waitForResponse(response => response.url().includes("/api/backend/v1/auth/logout"));
  await page.getByRole("button", { name: "Sign out" }).click();
  const logoutResponse = await logoutResponsePromise;
  if (!logoutResponse.ok()) throw new Error(`Logout failed with HTTP ${logoutResponse.status()}`);
  await page.waitForURL("**/login");
  console.log("Browser E2E passed: registration, verification, login, organization creation, and sign-out.");
} finally {
  await browser.close();
}
