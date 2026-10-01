import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  reporter: "list",
  outputDir: "../test-results",
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL || "http://web:8080",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
});
