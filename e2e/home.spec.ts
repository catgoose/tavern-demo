import { expect, test } from "@playwright/test";

test("homepage links to realtime demo", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "tavern-demo" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Open the realtime demo" })).toBeVisible();
});

test("realtime page receives stream updates", async ({ page }) => {
  await page.goto("/realtime");
  await expect(page.getByRole("heading", { name: "Realtime Demo" })).toBeVisible();
  await expect(page.locator("#stream-status")).toContainText(/connecting|connected|live/);
  await expect(page.locator("#clock-count")).not.toHaveText("0", { timeout: 10_000 });
});
