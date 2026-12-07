import { test, expect } from "@playwright/test";

test("search shows results", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("search").fill("rust");
  const first = page.locator("#hits li a").first();
  await expect(first).toBeVisible();
  await expect(first).toHaveAttribute("href", /news\.ycombinator\.com\/item\?id=\d+/);
  await expect(page.locator("#meta")).toContainText("results");
});

test("empty search clears results", async ({ page }) => {
  await page.goto("/");
  const box = page.getByLabel("search");
  await box.fill("rust");
  await expect(page.locator("#hits li").first()).toBeVisible();
  await box.fill("");
  await expect(page.locator("#hits li")).toHaveCount(0);
});

test("unmatched query says nothing found", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("search").fill("zzqxjkvv");
  await expect(page.locator("#meta")).toHaveText("nothing found");
});
