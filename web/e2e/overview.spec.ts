import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Email", { exact: true }).fill("admin@openlog.local");
  await page.getByLabel("Password", { exact: true }).fill("openlog-dev-password");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { name: "8 things need you" })).toBeVisible();
});

test("overview: a line leads to its page with the same range, a chart shows its values", async ({ page }) => {
  await page.getByLabel("Time range").selectOption("7d");
  await expect(page.getByRole("heading", { name: "What changed in the last 7 days" })).toBeVisible();
  const chart = page.getByTestId("overview-machines").getByTestId("overview-chart").first();
  await chart.hover();
  await expect(chart.getByText("9 other hosts")).toBeVisible();
  await page.getByTestId("overview-applications").getByRole("link", { name: "9 services" }).click();
  await expect(page).toHaveURL(/\/apm\?range=7d/);
});

test("overview: sections are dragged into another order", async ({ page }) => {
  await page.getByRole("button", { name: "Edit" }).click();
  const row = (s: string) => page.locator(`[data-section="${s}"]`);
  await row("security").dragTo(row("first"));
  await expect(page.getByRole("heading", { level: 2 }).nth(2)).toHaveText("Security");
  await page.getByRole("button", { name: "Show Machines" }).click();
  await expect(page.getByTestId("overview-machines")).toHaveCount(0);
  await page.getByRole("button", { name: "Done" }).click();
});
