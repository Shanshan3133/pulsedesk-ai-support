import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests/browser",
  workers: 1,
  retries: 1,
  failOnFlakyTests: true,
  reporter: [["list"], ["html", { open: "never", outputFolder: "reports/browser" }]],
  use: { baseURL: "http://127.0.0.1:3000", viewport: { width: 1500, height: 950 },
    trace: "retain-on-failure", screenshot: "only-on-failure" },
  webServer: {
    command: "npx vinext dev --hostname 127.0.0.1 --port 3000",
    url: "http://127.0.0.1:3000",
    env: { NEXT_PUBLIC_API_BASE_URL: "http://127.0.0.1:8080" },
    timeout: 120000,
  },
});
