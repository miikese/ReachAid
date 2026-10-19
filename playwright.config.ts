import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "tests",
  workers: 1,
  timeout: Number(process.env.E2E_TIMEOUT_MS || 120000),
  use: {
    baseURL: process.env.APP_URL || "http://127.0.0.1:3200",
    browserName: "chromium",
    launchOptions: {
      executablePath: process.env.CHROME_BIN || "/usr/bin/google-chrome",
      args: ["--no-sandbox", "--disable-gpu", "--renderer-process-limit=2"],
    },
    screenshot: "only-on-failure",
  },
  reporter: "list",
});
