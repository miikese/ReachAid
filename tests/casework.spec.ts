import { test, expect } from "@playwright/test";
import { isolatedSQL } from "./database";

test("private complaints move from submission to assigned casework without exposing internal notes", async ({
  browser,
  page,
}) => {
  const database = process.env.DATABASE_URL || "";
  test.skip(
    process.env.APP_ENV !== "test" ||
      !new URL(database || "postgres://invalid/none").pathname.includes("test"),
    "Requires isolated PostgreSQL fixtures",
  );
  const stamp = Date.now(),
    password = "Isolated complaint browser fixture passphrase";
  const origin = process.env.PUBLIC_ORIGIN || "http://127.0.0.1:3200";
  const sql = isolatedSQL;
  sql("DELETE FROM rate_limits");
  const register = async (p: typeof page, email: string, role = "user") => {
    const response = await p.request.post("/api/v1/auth/register", {
      headers: { Origin: origin, "X-ReachAid-Request": "1" },
      data: {
        name: "Casework browser fixture",
        email,
        password,
        consent: true,
      },
    });
    expect(response.status()).toBe(201);
    sql(
      `UPDATE users SET email_verified=true,role='${role}' WHERE email='${email}'`,
    );
    expect(
      (
        await p.request.post("/api/v1/auth/login", {
          headers: { Origin: origin, "X-ReachAid-Request": "1" },
          data: { email, password },
        })
      ).status(),
    ).toBe(200);
  };
  const citizenEmail = `case-citizen-${stamp}@example.test`;
  await register(page, citizenEmail);
  await page.goto("/dashboard/complaints/new/");
  await page
    .getByLabel("Title", { exact: true })
    .fill("Browser fixture concern about community water");
  await page
    .getByLabel("Category", { exact: true })
    .selectOption("water-sanitation");
  await page
    .getByLabel("What happened?")
    .fill(
      "Private browser fixture details about a community water concern. These details must stay private.",
    );
  await page.getByLabel("Affected area (optional)").fill("Otukpo");
  await page.getByLabel("I understand how authorized staff").check();
  await page.getByRole("button", { name: "Submit privately" }).click();
  await expect(page).toHaveURL(/dashboard\/complaints\/\?case=/);
  await expect(
    page.getByRole("region", { name: "Complaint details" }),
  ).toContainText("Private browser fixture details");
  const id = new URL(page.url()).searchParams.get("case")!;
  const workerContext = await browser.newContext(),
    worker = await workerContext.newPage();
  const workerEmail = `case-admin-${stamp}@example.test`;
  await register(worker, workerEmail, "admin");
  const assignee = (await (await worker.request.get("/api/v1/auth/me")).json())
    .user.id;
  await worker.goto("/admin/complaints/");
  await expect(worker.getByText("No complaints here yet")).toBeVisible();
  const ownerContext = await browser.newContext(),
    owner = await ownerContext.newPage();
  const ownerEmail = process.env.E2E_OPERATOR_EMAIL || "",
    ownerPassword = process.env.E2E_OPERATOR_PASSWORD || "";
  expect(ownerEmail).toBeTruthy();
  expect(
    (
      await owner.request.post("/api/v1/auth/login", {
        headers: { Origin: origin, "X-ReachAid-Request": "1" },
        data: { email: ownerEmail, password: ownerPassword },
      })
    ).status(),
  ).toBe(200);
  await owner.goto("/super-admin/complaints/?case=" + id);
  await owner
    .getByLabel("Reason for accessing this complaint")
    .fill("Reviewing and assigning the controlled browser fixture case.");
  await owner
    .getByRole("button", { name: "Open private case", exact: true })
    .click();
  await owner
    .getByLabel("Administrator", { exact: true })
    .selectOption(assignee);
  await owner
    .getByLabel("Assignment reason")
    .fill("Assigning an independent administrator to the browser fixture.");
  await owner.getByRole("button", { name: "Save assignment" }).click();
  await expect(
    owner.getByRole("region", { name: "Complaint details" }),
  ).toContainText("Assigned");
  await worker.goto("/admin/complaints/?case=" + id);
  await worker
    .getByLabel("Reason for accessing this complaint")
    .fill("Investigating the private community concern assigned to me.");
  await worker
    .getByRole("button", { name: "Open private case", exact: true })
    .click();
  await worker.getByText("Add an internal note", { exact: true }).click();
  await worker
    .getByLabel("Internal note", { exact: true })
    .fill("Internal browser fixture note: never disclose this to the citizen.");
  await worker.getByRole("button", { name: "Save internal note" }).click();
  await expect(
    worker.getByRole("region", { name: "Complaint details" }),
  ).toContainText("Internal browser fixture note");
  await worker
    .getByLabel("Response visible to the complainant")
    .fill("Your private concern has been assigned and is being reviewed.");
  await worker
    .getByRole("button", { name: "Send response", exact: true })
    .click();
  await expect(
    worker.getByRole("region", { name: "Complaint details" }),
  ).toContainText("Your private concern has been assigned");
  await page.reload();
  await expect(
    page.getByRole("region", { name: "Complaint details" }),
  ).toContainText("Your private concern has been assigned");
  await expect(
    page.getByText("Internal browser fixture note", { exact: false }),
  ).toHaveCount(0);
  const strangerContext = await browser.newContext(),
    stranger = await strangerContext.newPage();
  await register(stranger, `case-stranger-${stamp}@example.test`);
  expect(
    (await stranger.request.get("/api/v1/complaints/" + id)).status(),
  ).toBe(404);
  expect(
    (await stranger.request.get("/api/v1/complaints/mine")).headers()[
      "cache-control"
    ],
  ).toBe("no-store");
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth + 1,
    ),
  ).toBeTruthy();
  await page.screenshot({
    path: ".runtime/private-complaint-mobile.png",
    fullPage: true,
  });
  await strangerContext.close();
  await ownerContext.close();
  await workerContext.close();
});
