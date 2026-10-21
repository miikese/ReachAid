import { test, expect } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";
import { readFileSync, existsSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { isolatedSQL } from "./database";
const password = "A long unique E2E fixture passphrase";
test.beforeEach(() => {
  const database = process.env.DATABASE_URL || "";
  if (
    process.env.APP_ENV === "test" &&
    new URL(database || "postgres://invalid/none").pathname.includes("test")
  ) {
    // Independent browser fixtures share one loopback IP. Keep real runtime
    // throttles enabled and reset only the isolated test buckets per workflow.
    isolatedSQL("DELETE FROM rate_limits");
  }
});
test("closed pilot homepage explains access without implying an outage", async ({
  page,
}) => {
  await page.route("**/api/v1/auth/me", (route) =>
    route.fulfill({ json: { user: null } }),
  );
  await page.route("**/api/v1/config", (route) =>
    route.fulfill({
      json: {
        demo_mode: false,
        release: "production",
        release_state: "pilot",
        registration_open: false,
        mail_delivery: "capture",
        freshness_days: 90,
      },
    }),
  );
  const directoryRequests: string[] = [];
  page.on("request", (request) => {
    if (request.url().includes("/api/v1/services?"))
      directoryRequests.push(request.url());
  });
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "A careful start for local care." }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Sign in with your pilot account" }),
  ).toHaveAttribute("href", "/login/?next=/");
  await expect(
    page.getByText("No account needed", { exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("heading", { name: "The directory is taking a moment." }),
  ).toHaveCount(0);
  expect(directoryRequests).toEqual([]);
});
test("approved pilot operator sees access confirmation while keeping the current password", async ({
  page,
}) => {
  await page.route("**/api/v1/auth/me", (route) =>
    route.fulfill({
      json: {
        user: {
          id: "10000000-0000-4000-8000-000000000111",
          name: "Approved operator",
          email: "approved@example.test",
          role: "super_admin",
          email_verified: true,
          pilot_access: false,
          password_change_required: false,
          password_change_recommended: true,
          csrf: "fixture-csrf",
        },
      },
    }),
  );
  await page.route("**/api/v1/config", (route) =>
    route.fulfill({
      json: {
        demo_mode: false,
        release: "production",
        release_state: "pilot",
        registration_open: false,
        mail_delivery: "capture",
        freshness_days: 90,
      },
    }),
  );
  await page.goto("/about/");
  await expect(
    page.getByText("Your account has directory access.", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText(
      "Directory access is limited to accounts approved by the operator.",
      { exact: false },
    ),
  ).toHaveCount(0);
});
test("operator can keep their initial password or change it and remembers only their email", async ({
  page,
}) => {
  const database = process.env.DATABASE_URL || "";
  test.skip(
    process.env.APP_ENV !== "test" ||
      !new URL(database || "postgres://invalid/none").pathname.includes("test"),
    "Requires an isolated test database",
  );
  const email = "onboarding-" + Date.now() + "@example.test";
  const temporary = "Temp1234!fixture";
  const permanent = "A different unique operator test passphrase";
  const registered = await page.request.post("/api/v1/auth/register", {
    headers: {
      Origin: process.env.PUBLIC_ORIGIN || "http://127.0.0.1:3200",
      "X-ReachAid-Request": "1",
    },
    data: {
      email,
      name: "Isolated onboarding fixture",
      password: temporary,
      consent: true,
    },
  });
  expect(registered.status()).toBe(201);
  // Only this isolated test fixture is elevated. Production bootstrap is one-time.
  isolatedSQL(
    `UPDATE users SET role='admin',email_verified=true,password_change_required=true WHERE email='${email}'`,
  );
  await page.goto("/login/");
  await expect(
    page.getByLabel("Email address", { exact: true }),
  ).toHaveAttribute("autocomplete", "username");
  await expect(page.getByLabel("Password", { exact: true })).toHaveAttribute(
    "autocomplete",
    "current-password",
  );
  await page.getByLabel("Email address", { exact: true }).fill(email);
  await page.getByLabel("Password", { exact: true }).fill(temporary);
  await page.getByLabel("Remember my email on this device").check();
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/admin\//);
  expect((await page.request.get("/api/v1/admin/overview")).status()).toBe(200);
  await page.goto("/dashboard/security/");
  await expect(
    page.getByRole("heading", {
      name: "Change password (optional)",
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Set up an authenticator" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Keep my current password" }).click();
  await expect(
    page.getByText("Your current password is unchanged.", { exact: false }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Keep my current password" }),
  ).toHaveCount(0);
  const kept = await (await page.request.get("/api/v1/auth/me")).json();
  expect(kept.user.password_change_required).toBe(false);
  expect(kept.user.password_change_recommended).toBe(false);
  expect((await page.request.get("/api/v1/admin/overview")).status()).toBe(200);
  const change = page.locator("section").filter({
    has: page.getByRole("heading", {
      name: "Change password (optional)",
      exact: true,
    }),
  });
  await change.getByLabel("Current password", { exact: true }).fill(temporary);
  await change.getByLabel("New password", { exact: true }).fill(permanent);
  await change
    .getByRole("button", { name: "Update password and sign out" })
    .click();
  await expect(page).toHaveURL(/\/login\/\?password=changed/);
  await expect(page.getByLabel("Email address", { exact: true })).toHaveValue(
    email,
  );
  await expect(
    page.getByLabel("Remember my email on this device"),
  ).toBeChecked();
  await page.getByLabel("Password", { exact: true }).fill(permanent);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/admin\//);
  expect((await page.request.get("/api/v1/admin/overview")).status()).toBe(200);
  const stored = await page.evaluate(() => JSON.stringify(localStorage));
  expect(stored).toContain(email);
  expect(stored).not.toContain(temporary);
  expect(stored).not.toContain(permanent);
  const me = await (await page.request.get("/api/v1/auth/me")).json();
  await page.request.post("/api/v1/auth/logout", {
    headers: {
      Origin: new URL(page.url()).origin,
      "X-ReachAid-Request": "1",
      "X-CSRF-Token": me.user.csrf,
    },
    data: {},
  });
  await page.goto("/login/");
  await page.getByLabel("Remember my email on this device").uncheck();
  await page.reload();
  await expect(page.getByLabel("Email address", { exact: true })).toHaveValue(
    "",
  );
});
test("guest discovery, Trust Passport, HelpPath, correction and mobile navigation", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto("/");
  await expect(
    page.getByRole("heading", {
      name: "The right help shouldn’t be hard to find.",
    }),
  ).toBeVisible();
  await expect(
    page.getByText("Fictional services for testing.", { exact: false }),
  ).toBeVisible();
  await page
    .getByRole("textbox", { name: "What support are you looking for?" })
    .fill("care");
  await page.getByRole("button", { name: "Find support", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Find your next step." }),
  ).toBeVisible();
  await expect(page.locator(".service-card").first()).toBeVisible();
  await page.locator(".service-card h3 a").first().click();
  await expect(page.locator(".passport-title")).toBeVisible();
  await expect(
    page.getByText("Availability confirmed", { exact: true }),
  ).toBeVisible();
  await page
    .getByRole("link", { name: "Report an issue", exact: true })
    .click();
  await page.getByLabel("What needs checking?").selectOption("phone");
  await page
    .getByLabel("What did you notice? (optional)")
    .fill("Factual fixture report " + Date.now());
  await page.getByRole("button", { name: "Submit for review" }).click();
  await expect(
    page.getByText("Your report has been received for review.", {
      exact: false,
    }),
  ).toBeVisible();
  await page.goto("/help-path/");
  await page.getByLabel("Maternal & child health", { exact: true }).check();
  await page.getByRole("button", { name: "Continue", exact: true }).click();
  await page.getByLabel("City or area", { exact: true }).fill("Otukpo");
  await page.getByRole("button", { name: "Continue", exact: true }).click();
  await page
    .getByRole("button", { name: "Find my options", exact: true })
    .click();
  await expect(page.locator(".service-card")).toHaveCount(1);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  await page.getByRole("button", { name: "Open navigation" }).click();
  await page
    .getByRole("navigation", { name: "Main navigation" })
    .getByRole("link", { name: "Find support", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Find your next step." }),
  ).toBeVisible();
  await expect
    .poll(() =>
      page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    )
    .toBe(true);
  expect(errors).toEqual([]);
});
test("registration, saved services, access boundaries, export and deletion", async ({
  page,
}) => {
  const name = "Fixture resident",
    email = "e2e-" + Date.now() + "@example.test";
  await page.goto("/register/");
  await page.getByLabel("Your name", { exact: true }).fill(name);
  await page.getByLabel("Email address", { exact: true }).fill(email);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("checkbox").check();
  await page
    .getByRole("button", { name: "Create account", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Hello, " + name + "." }),
  ).toBeVisible();
  await page.goto("/explore/");
  await page.locator(".service-card h3 a").first().click();
  await page.getByRole("button", { name: "Save service", exact: true }).click();
  await expect(
    page.getByText("Saved to your account.", { exact: true }),
  ).toBeVisible();
  await page.goto("/dashboard/saved/");
  await expect(page.locator(".service-card")).toHaveCount(1);
  const forbidden = await page.request.get("/api/v1/admin/overview");
  expect(forbidden.status()).toBe(403);
  const me = await page.request.get("/api/v1/auth/me");
  const { user } = await me.json();
  const escalation = await page.request.post("/api/v1/provider/organizations", {
    headers: {
      Origin: "http://127.0.0.1:3200",
      "X-ReachAid-Request": "1",
      "X-CSRF-Token": user.csrf,
    },
    data: {
      name: "Cannot claim before verification",
      description: "Unverified account test.",
      website: "",
    },
  });
  expect(escalation.status()).toBe(403);
  await page.goto("/dashboard/privacy/");
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export my account data" }).click();
  expect((await download).suggestedFilename()).toBe("reachaid-account.json");
  await page.getByLabel("Current password").fill(password);
  await page.getByLabel("Type DELETE to confirm").fill("DELETE");
  await page
    .getByRole("button", { name: "Permanently delete my account" })
    .click();
  await expect(
    page.getByRole("heading", {
      name: "The right help shouldn’t be hard to find.",
    }),
  ).toBeVisible();
  expect(
    (await (await page.request.get("/api/v1/auth/me")).json()).user,
  ).toBeNull();
});
test("operator sees real queues, aggregate counts and protected evidence workflow", async ({
  page,
}) => {
  const c = existsSync(".runtime/operator.json")
    ? JSON.parse(readFileSync(".runtime/operator.json", "utf8"))
    : {
        email: process.env.E2E_OPERATOR_EMAIL,
        password: process.env.E2E_OPERATOR_PASSWORD,
      };
  expect(c.email).toBeTruthy();
  await page.goto("/login/?next=/admin/");
  await page.getByLabel("Email address", { exact: true }).fill(c.email);
  await page.getByLabel("Password", { exact: true }).fill(c.password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(
    page.getByText("REACHAID OPERATIONS", { exact: false }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", {
      name: "Make the gaps visible. Keep people private.",
    }),
  ).toBeVisible();
  const me = await (await page.request.get("/api/v1/auth/me")).json();
  await page.request.post("/api/v1/listing-reports", {
    headers: {
      Origin: "http://127.0.0.1:3200",
      "X-ReachAid-Request": "1",
      "X-CSRF-Token": me.user.csrf,
    },
    data: {
      service_id: "d1000000-0000-4000-8000-000000000001",
      category: "other",
      description: "Operator review fixture " + Date.now(),
    },
  });
  await page
    .getByRole("link", { name: "Community Signal", exact: true })
    .click();
  await expect(page.locator(".record-list article").first()).toBeVisible();
  await page
    .locator(".review-form")
    .first()
    .getByRole("combobox", { name: "Decision", exact: true })
    .selectOption("resolved");
  await page
    .locator(".review-form")
    .first()
    .getByLabel("Documented reason")
    .fill(
      "Reviewed the fictional test report; no real service details changed.",
    );
  await page
    .locator(".review-form")
    .first()
    .getByRole("button", { name: "Record decision", exact: false })
    .click();
  await expect(
    page.getByText("Review decision saved with an audit record."),
  ).toBeVisible();
  await page.getByRole("link", { name: "Audit log", exact: true }).click();
  await expect(
    page.getByText("report.resolution", { exact: true }).first(),
  ).toBeVisible();
  await page.goto("/admin/operations/");
  await expect(
    page.getByRole("heading", { name: "Operational health", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText("Application responding · Database reachable", {
      exact: false,
    }),
  ).toBeVisible();
  await expect(
    page.getByText("Recent API server errors:", { exact: false }),
  ).toBeVisible();
  await expect(
    page.getByText("Last scheduled backup:", { exact: false }),
  ).toBeVisible();
});
test("keyboard access, theme persistence, responsive layout and automated accessibility", async ({
  page,
}) => {
  await page.goto("/");
  await page.keyboard.press("Tab");
  await expect(
    page.getByRole("link", { name: "Skip to content" }),
  ).toBeFocused();
  await page.keyboard.press("Enter");
  await page.getByRole("button", { name: "Use dark theme" }).click();
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("button", { name: "Use light theme" }).click();
  for (const width of [320, 390, 768, 1440]) {
    await page.setViewportSize({ width, height: 1000 });
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
  }
  await page.setViewportSize({ width: 1440, height: 1000 });
  const result = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(
    result.violations.map((v) => ({
      id: v.id,
      description: v.description,
      nodes: v.nodes.map((n) => n.target),
    })),
  ).toEqual([]);
  await page.screenshot({
    path: ".runtime/reachaid-desktop.png",
    fullPage: true,
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({
    path: ".runtime/reachaid-mobile.png",
    fullPage: true,
  });
});

test("verified representative submits draft and independent operator reviews evidence", async ({
  page,
  browser,
}) => {
  const email = "provider-" + Date.now() + "@example.test",
    name = "Fixture provider";
  await page.goto("/register/");
  await page.getByLabel("Your name", { exact: true }).fill(name);
  await page.getByLabel("Email address", { exact: true }).fill(email);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("checkbox").check();
  await page
    .getByRole("button", { name: "Create account", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Hello, " + name + "." }),
  ).toBeVisible();
  // Operator-only capture is a local test fixture, never an application endpoint.
  const captured = process.env.DATABASE_URL
    ? execFileSync("go", ["run", "./cmd/ops", "mail"], {
        cwd: "services/api",
        encoding: "utf8",
      })
    : execFileSync("python3", ["scripts/local.py", "ops", "mail"], {
        encoding: "utf8",
      });
  const line = captured
    .split("\n")
    .find((line) => line.startsWith(email + " email "));
  expect(line).toBeTruthy();
  const mail = JSON.parse(line!.slice((email + " email ").length));
  await page.goto(mail.url);
  await page
    .getByRole("button", { name: "Confirm email", exact: true })
    .click();
  await expect(
    page.getByText("Your account has been updated.", { exact: false }),
  ).toBeVisible();
  await page.goto("/provider/");
  await page.getByRole("button", { name: "Organization", exact: true }).click();
  await page
    .getByLabel("Organization name", { exact: true })
    .fill("DEMO — E2E organization " + Date.now());
  await page
    .getByLabel("What does your organization do?")
    .fill("Fictional community organization for end-to-end validation only.");
  await page
    .getByRole("button", { name: "Create private draft", exact: false })
    .click();
  await expect(
    page.getByText("Draft organisation created.", { exact: false }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Services", exact: true }).click();
  const serviceName = "DEMO — E2E healthcare " + Date.now();
  await page.getByLabel("Service name", { exact: true }).fill(serviceName);
  await page
    .getByLabel("Service description", { exact: true })
    .fill(
      "Fictional healthcare information for automated end-to-end testing only.",
    );
  await page
    .getByRole("button", { name: "Save service draft", exact: false })
    .click();
  await expect(
    page.getByText("Service draft saved.", { exact: false }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Verification", exact: true }).click();
  await page
    .getByLabel("Public evidence URL")
    .fill("https://example.test/e2e-evidence");
  await page
    .getByLabel("Private review note")
    .fill(
      "Fictional evidence reference; this note is restricted to authorized reviewers.",
    );
  await page
    .getByRole("button", {
      name: "Submit for independent review",
      exact: false,
    })
    .click();
  await expect(
    page.getByText("Evidence submitted privately", { exact: false }),
  ).toBeVisible();
  const c = existsSync(".runtime/operator.json")
    ? JSON.parse(readFileSync(".runtime/operator.json", "utf8"))
    : {
        email: process.env.E2E_OPERATOR_EMAIL,
        password: process.env.E2E_OPERATOR_PASSWORD,
      };
  const admin = await browser.newContext();
  const reviewer = await admin.newPage();
  await reviewer.goto(
    "http://127.0.0.1:3200/login/?next=/admin/verifications/",
  );
  await reviewer.getByLabel("Email address", { exact: true }).fill(c.email);
  await reviewer.getByLabel("Password", { exact: true }).fill(c.password);
  await reviewer.getByRole("button", { name: "Sign in", exact: true }).click();
  const card = reviewer.locator(".record-list article").filter({
    has: reviewer.getByRole("heading", { name: serviceName, exact: true }),
  });
  await expect(card).toBeVisible();
  await card
    .getByRole("combobox", { name: "Decision", exact: true })
    .selectOption("approved");
  await card
    .getByLabel("Documented reason")
    .fill(
      "Fictional test evidence independently reviewed; no real facility is represented.",
    );
  await card.getByRole("checkbox", { name: /I independently checked/ }).check();
  await card
    .getByRole("button", { name: "Record decision", exact: false })
    .click();
  await expect(
    reviewer.getByText("Review decision saved with an audit record."),
  ).toBeVisible();
  await page.goto(
    "/explore/?q=" + encodeURIComponent(serviceName) + "&city=Otukpo",
  );
  await page.getByRole("link", { name: serviceName, exact: true }).click();
  await expect(page).toHaveURL(/\/service\/\?id=/);
  await expect(
    page
      .locator(".trust-passport")
      .getByText("Verified information", { exact: true }),
  ).toBeVisible();
  const response = await page.request.get(
    "/api/v1/services/" + new URL(page.url()).searchParams.get("id"),
  );
  expect(await response.text()).not.toContain("this note is restricted");
  // A provider proposal must remain private until the separate operator approves it.
  const serviceId = new URL(page.url()).searchParams.get("id");
  await page.goto("/provider/");
  await page.getByRole("button", { name: "Services", exact: true }).click();
  const serviceCard = page
    .locator(".record-list article")
    .filter({
      has: page.getByRole("heading", { name: serviceName, exact: true }),
    })
    .first();
  await serviceCard
    .getByRole("button", { name: "Propose a service update" })
    .click();
  await serviceCard
    .getByLabel("Updated service name", { exact: true })
    .fill(serviceName + " updated");
  await serviceCard
    .getByRole("button", { name: "Submit proposed update", exact: true })
    .click();
  await expect(
    page.getByText("Proposed update submitted for independent review.", {
      exact: false,
    }),
  ).toBeVisible();
  expect(
    (await (await page.request.get("/api/v1/services/" + serviceId)).json())
      .name,
  ).toBe(serviceName);
  await reviewer.goto("/admin/changes/");
  const changeCard = reviewer.locator(".record-list article").filter({
    has: reviewer.getByRole("heading", { name: serviceName, exact: true }),
  });
  await changeCard
    .getByRole("combobox", { name: "Decision", exact: true })
    .selectOption("approved");
  await changeCard
    .getByLabel("Documented reason")
    .fill(
      "Fictional service update independently checked against the test source.",
    );
  await changeCard
    .getByRole("checkbox", { name: /I independently checked/ })
    .check();
  await changeCard
    .getByRole("button", { name: "Record decision", exact: false })
    .click();
  await expect(
    reviewer.getByText("Review decision saved with an audit record."),
  ).toBeVisible();
  await expect
    .poll(
      async () =>
        (await (await page.request.get("/api/v1/services/" + serviceId)).json())
          .name,
    )
    .toBe(serviceName + " updated");
  await page.getByRole("button", { name: "Claims", exact: true }).click();
  await page
    .getByLabel("Facility name or public identifier")
    .fill("DEMO Community Care Network");
  await page.getByRole("button", { name: "Search organizations" }).click();
  await page
    .getByRole("button", { name: "Request ownership", exact: true })
    .click();
  await page
    .getByLabel("HTTPS evidence reference", { exact: true })
    .fill("https://example.test/fixture-ownership");
  await page
    .getByLabel("Private explanation")
    .fill(
      "Fictional organization ownership evidence for isolated browser validation.",
    );
  await page.getByRole("button", { name: "Submit ownership claim" }).click();
  await expect(
    page.getByText("Claim submitted.", { exact: false }),
  ).toBeVisible();
  await reviewer.goto("/admin/claims/");
  const claimCard = reviewer.locator(".record-list article").filter({
    has: reviewer.getByRole("heading", {
      name: "DEMO Community Care Network",
      exact: true,
    }),
  });
  await claimCard
    .getByRole("combobox", { name: "Decision", exact: true })
    .selectOption("approved");
  await claimCard
    .getByLabel("Documented reason")
    .fill(
      "Fictional claimant independently confirmed for the isolated demo organization.",
    );
  await claimCard
    .getByRole("checkbox", { name: /I independently checked/ })
    .check();
  await claimCard
    .getByRole("button", { name: "Record decision", exact: false })
    .click();
  await expect(
    reviewer.getByText("Review decision saved with an audit record."),
  ).toBeVisible();
  await admin.close();
});

test("offline public listings require opt-in, show sync time and exclude account data", async ({
  page,
  context,
}) => {
  await page.goto("/register/");
  await page.getByLabel("Your name", { exact: true }).fill("Offline fixture");
  await page
    .getByLabel("Email address", { exact: true })
    .fill("offline-" + Date.now() + "@example.test");
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("checkbox").check();
  await page
    .getByRole("button", { name: "Create account", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Hello, Offline fixture." }),
  ).toBeVisible();
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
  });
  await page.goto("/dashboard/privacy/");
  await page.reload();
  await page
    .getByRole("checkbox", {
      name: "Keep previously viewed public listings offline on this device",
    })
    .check();
  await page.goto("/explore/");
  await page.locator(".service-card h3 a").first().click();
  await expect(page.locator(".passport-title")).toBeVisible();
  const id = new URL(page.url()).searchParams.get("id");
  await expect
    .poll(() =>
      page.evaluate(
        async (id) =>
          !!(await (
            await caches.open("reachaid-public-v1")
          ).match("/api/v1/services/" + id)),
        id,
      ),
    )
    .toBe(true);
  const cached = await page.evaluate(async () => {
    const names = await caches.keys();
    return (
      await Promise.all(
        names.map(async (name) =>
          (await (await caches.open(name)).keys()).map(
            (r) => new URL(r.url).pathname,
          ),
        ),
      )
    ).flat();
  });
  expect(
    cached.some(
      (path) =>
        path.startsWith("/api/v1/auth/") ||
        path.startsWith("/api/v1/users/") ||
        path.startsWith("/dashboard/"),
    ),
  ).toBe(false);
  await context.setOffline(true);
  await page.reload();
  await expect(
    page.getByText("Offline copy: information may have changed.", {
      exact: false,
    }),
  ).toBeVisible();
  await expect(page.getByText("Last synced", { exact: false })).toBeVisible();
  await expect(page.locator(".passport-title")).toBeVisible();
  await context.setOffline(false);
  await page.goto("/dashboard/privacy/");
  await page
    .getByRole("checkbox", {
      name: "Keep previously viewed public listings offline on this device",
    })
    .uncheck();
  await expect
    .poll(() =>
      page.evaluate(
        async () => !(await caches.keys()).includes("reachaid-public-v1"),
      ),
    )
    .toBe(true);
  const me = await (await page.request.get("/api/v1/auth/me")).json();
  const response = await page.request.delete("/api/v1/users/me", {
    headers: {
      Origin: "http://127.0.0.1:3200",
      "X-ReachAid-Request": "1",
      "X-CSRF-Token": me.user.csrf,
    },
    data: { password, confirmation: "DELETE" },
  });
  expect(response.status()).toBe(200);
});

test("account security enrolls an authenticator and revokes every session", async ({
  page,
}) => {
  const email = "mfa-" + Date.now() + "@example.test";
  await page.goto("/register/");
  await page.getByLabel("Your name", { exact: true }).fill("MFA fixture");
  await page.getByLabel("Email address", { exact: true }).fill(email);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("checkbox").check();
  await page
    .getByRole("button", { name: "Create account", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Hello, MFA fixture." }),
  ).toBeVisible();
  await page.goto("/dashboard/security/");
  await page
    .getByRole("heading", { name: "Set up an authenticator" })
    .waitFor();
  const setup = page.locator("section").filter({
    has: page.getByRole("heading", { name: "Set up an authenticator" }),
  });
  await setup.getByLabel("Current password", { exact: true }).fill(password);
  await setup
    .getByRole("button", { name: "Prepare authenticator setup" })
    .click();
  const secret = await setup.locator("code").innerText();
  const { createHmac } = await import("node:crypto");
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  let bits = "";
  for (const c of secret)
    bits += alphabet.indexOf(c).toString(2).padStart(5, "0");
  const key = Buffer.from(
    (bits.match(/.{8}/g) || []).map((x) => parseInt(x, 2)),
  );
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000)));
  const mac = createHmac("sha1", key).update(counter).digest();
  const offset = mac[19] & 15;
  const otp = String(
    (mac.readUInt32BE(offset) & 0x7fffffff) % 1000000,
  ).padStart(6, "0");
  await setup.getByLabel("Authenticator code", { exact: true }).fill(otp);
  await setup.getByRole("button", { name: "Enable authenticator" }).click();
  await expect(
    page.getByRole("heading", { name: "Save your recovery codes now" }),
  ).toBeVisible();
  await expect(
    page.getByText("Second factor confirmed for this session", {
      exact: false,
    }),
  ).toBeVisible();
  const logout = page.locator("section").filter({
    has: page.getByRole("heading", { name: "Sign out every device" }),
  });
  await logout.getByLabel("Current password", { exact: true }).fill(password);
  await logout.getByRole("button", { name: "Sign out all devices" }).click();
  await expect(
    page.getByText("Sign in to continue", { exact: true }),
  ).toBeVisible();
});
