import { defineConfig } from "@playwright/test";

const appBinary = process.env.APP_BINARY ?? "tavern-demo";

export default defineConfig({
  testDir: "./",
  timeout: 30_000,
  use: {
    baseURL: "http://127.0.0.1:8080",
    headless: true,
  },
  webServer: {
    command: `./${appBinary}`,
    url: "http://127.0.0.1:8080/healthz",
    reuseExistingServer: !process.env.CI,
    cwd: process.cwd(),
    stdout: "ignore",
    stderr: "pipe",
    gracefulShutdown: { signal: "SIGTERM", timeout: 5_000 },
  },
});
