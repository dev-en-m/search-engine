import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "e2e",
  projects: [{ name: "smoke", use: { baseURL: "http://localhost:8080" } }],
});
