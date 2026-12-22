import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  // All scenarios in the container share one IP and one request budget.
  workers: 1,
  use: { launchOptions: { slowMo: 80 } },
});
