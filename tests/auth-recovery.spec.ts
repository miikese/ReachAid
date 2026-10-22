import { test, expect } from "@playwright/test";

const user = {
  id: "00000000-0000-0000-0000-000000000001",
  email: "recovery@example.test",
  name: "Recovery test",
  role: "super_admin",
  email_verified: true,
  pilot_access: true,
  csrf: "isolated-csrf",
  password_change_required: false,
  password_change_recommended: true,
};
const security = {
  mfa_required: true,
  mfa_enabled: false,
  mfa_authenticated: false,
  is_operator: true,
  active_sessions: 1,
  reauthentication_due: true,
  password_change_recommended: true,
  last_email_status: "not_requested",
};

for (const failure of ["network", "unavailable", "expired"] as const) {
  test(`security ${failure} failure offers recovery and hides unknown-status forms`, async ({
    page,
  }) => {
    await page.route("**/api/v1/auth/me", (route) =>
      route.fulfill({ json: { user } }),
    );
    let recovered = false;
    let attempts = 0;
    await page.route("**/api/v1/auth/security", (route) => {
      attempts++;
      if (recovered) return route.fulfill({ json: security });
      if (failure === "network") return route.abort("failed");
      return route.fulfill({
        status: failure === "expired" ? 401 : 503,
        json: { detail: "Please sign in again." },
      });
    });
    const passwordWrites: string[] = [];
    page.on("request", (request) => {
      if (
        request.method() === "POST" &&
        request.url().includes("auth/password")
      )
        passwordWrites.push(request.url());
    });
    await page.goto("/dashboard/security/");
    await expect(
      page.getByRole("heading", {
        name: "Account security is temporarily unavailable",
      }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Change password (optional)" }),
    ).toHaveCount(0);
    await expect(
      page.getByRole("link", { name: "Return to account dashboard" }),
    ).toHaveAttribute("href", "/dashboard/");
    if (failure === "expired")
      await expect(
        page.getByRole("link", { name: "Sign in again", exact: true }),
      ).toBeVisible();
    expect(attempts).toBe(1);
    recovered = true;
    await page
      .getByRole("button", { name: "Retry loading security settings" })
      .click();
    await expect(
      page.getByRole("heading", { name: "Set up an authenticator" }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Change password (optional)" }),
    ).toBeVisible();
    expect(attempts).toBe(2);
    expect(passwordWrites).toEqual([]);
  });
}

for (const scenario of [
  "unavailable",
  "mfa-needed",
  "mfa-confirmed",
  "expired",
] as const) {
  test(`successful login handles ${scenario} security status without a redirect loop`, async ({
    page,
  }) => {
    let signedIn = false;
    await page.route("**/api/v1/auth/me", (route) =>
      route.fulfill({ json: { user: signedIn ? user : null } }),
    );
    await page.route("**/api/v1/auth/login", (route) => {
      signedIn = true;
      return route.fulfill({ json: { message: "Signed in." } });
    });
    let requests = 0;
    await page.route("**/api/v1/auth/security", (route) => {
      requests++;
      if (scenario === "unavailable") return route.abort("failed");
      if (scenario === "expired")
        return route.fulfill({
          status: 401,
          json: { detail: "Your session has expired. Please sign in again." },
        });
      return route.fulfill({
        json: {
          ...security,
          mfa_enabled: true,
          mfa_authenticated: scenario === "mfa-confirmed",
          reauthentication_due: false,
        },
      });
    });
    await page.route("**/api/v1/users/me/**", (route) =>
      route.fulfill({ json: { items: [] } }),
    );
    await page.route("**/api/v1/admin/**", (route) =>
      route.fulfill({ status: 403, json: { detail: "Use MFA to continue." } }),
    );
    await page.goto("/login/");
    await page.getByLabel("Email address", { exact: true }).fill(user.email);
    await page
      .getByLabel("Password", { exact: true })
      .fill("isolated-not-a-real-password");
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    if (scenario === "expired") {
      await expect(
        page.getByRole("alert").filter({ hasText: "session has expired" }),
      ).toContainText("session has expired");
      await expect(page).toHaveURL(/\/login\/$/);
    } else if (scenario === "unavailable") {
      await expect(page).toHaveURL(/\/dashboard\/$/);
      await expect(
        page.getByRole("heading", { name: "Hello, Recovery test." }),
      ).toBeVisible();
    } else if (scenario === "mfa-needed") {
      await expect(page).toHaveURL(/\/dashboard\/security\/$/);
      await expect(
        page.getByRole("heading", { name: "Confirm your second factor" }),
      ).toBeVisible();
    } else {
      await expect(page).toHaveURL(/\/admin\/$/);
    }
    expect(requests).toBeLessThanOrEqual(2);
  });
}

test("an account-details outage after login can recover without resubmitting credentials", async ({
  page,
}) => {
  let signedIn = false;
  let recovered = false;
  let logins = 0;
  await page.route("**/api/v1/auth/login", (route) => {
    signedIn = true;
    logins++;
    return route.fulfill({ json: { message: "Signed in." } });
  });
  await page.route("**/api/v1/auth/me", (route) =>
    signedIn && !recovered
      ? route.abort("failed")
      : route.fulfill({ json: { user: signedIn ? user : null } }),
  );
  await page.route("**/api/v1/users/me/**", (route) =>
    route.fulfill({ json: { items: [] } }),
  );
  await page.goto("/login/");
  await page.getByLabel("Email address", { exact: true }).fill(user.email);
  await page
    .getByLabel("Password", { exact: true })
    .fill("isolated-not-a-real-password");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(
    page.getByText(
      "Sign-in succeeded, but account details could not be loaded.",
      { exact: false },
    ),
  ).toBeVisible();
  recovered = true;
  await page
    .getByRole("button", { name: "Retry opening your account" })
    .click();
  await expect(page).toHaveURL(/\/dashboard\/$/);
  expect(logins).toBe(1);
});
