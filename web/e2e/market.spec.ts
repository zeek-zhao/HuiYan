import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto("/");
});

test("shows the market snapshot, quote list and rendered chart", async ({
  page,
}) => {
  await expect(page.getByText("静态演示数据")).toBeVisible();
  await expect(page.getByRole("region", { name: "主要指数" })).toContainText(
    "上证指数",
  );
  await expect(page.getByRole("row", { name: /贵州茅台/ })).toBeVisible();
  await expect(page.getByRole("heading", { name: "平安银行" })).toBeVisible();
  await expect(
    page.getByRole("img", { name: "1d 演示价格走势" }),
  ).toBeVisible();
  await expect(page.locator(".trend-chart canvas")).toBeVisible();
});

test("filters by name and keeps the selected quote in sync", async ({
  page,
}) => {
  await page
    .getByRole("searchbox", { name: "搜索股票代码或名称" })
    .fill("茅台");
  await expect(page.getByRole("row", { name: /贵州茅台/ })).toBeVisible();
  await expect(page.locator("tbody tr")).toHaveCount(1);
  await expect(page.getByRole("heading", { name: "贵州茅台" })).toBeVisible();
  await page
    .getByRole("searchbox", { name: "搜索股票代码或名称" })
    .fill("不存在的标的");
  await expect(page.getByText("没有找到匹配的股票")).toBeVisible();
  await expect(page.getByText("选择一只股票查看详情")).toBeVisible();
});

test("persists watchlist changes and filters the watchlist tab", async ({
  page,
}) => {
  const stockRow = page.getByRole("row", { name: /贵州茅台/ });
  await stockRow.getByRole("button", { name: "添加贵州茅台自选" }).click();
  await expect(
    stockRow.getByRole("button", { name: "移除贵州茅台自选" }),
  ).toBeVisible();
  await expect(page.getByRole("tab", { name: "自选 1" })).toBeVisible();
  await page.getByRole("tab", { name: "自选 1" }).click();
  await expect(page.locator("tbody tr")).toHaveCount(1);
  await page.reload();
  await expect(page.getByRole("tab", { name: "自选 1" })).toBeVisible();
  await page.getByRole("tab", { name: "自选 1" }).click();
  await expect(page.getByRole("row", { name: /贵州茅台/ })).toBeVisible();
});

test("sorts the quote list by selected market field", async ({ page }) => {
  await page.getByRole("button", { name: /最新价/ }).click();
  await expect(page.locator("tbody tr").first()).toContainText("贵州茅台");
  await page.getByRole("button", { name: /代码 \/ 名称/ }).click();
  await expect(page.locator("tbody tr").first()).toContainText("平安银行");
});

test("switches chart periods and displays service errors", async ({ page }) => {
  await page.getByRole("tab", { name: "周" }).click();
  await expect(
    page.getByRole("img", { name: "1w 演示价格走势" }),
  ).toBeVisible();
  await page.route("**/api/v1/market/summary", (route) =>
    route.fulfill({
      status: 503,
      contentType: "application/json",
      body: JSON.stringify({
        error: { code: "unavailable", message: "测试中的服务不可用" },
      }),
    }),
  );
  await page.reload();
  await expect(page.getByRole("alert")).toContainText("测试中的服务不可用");
  await expect(page.getByText("非实时行情，仅供界面演示")).toBeVisible();
});

test("keeps the main content within a mobile viewport", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.reload();
  await expect(page.getByRole("heading", { name: "市场观察" })).toBeVisible();
  await expect(page.locator(".trend-chart canvas")).toBeVisible();
  const widths = await page.evaluate(() => ({
    viewport: document.documentElement.clientWidth,
    document: document.documentElement.scrollWidth,
  }));
  expect(widths.document).toBeLessThanOrEqual(widths.viewport);
});
