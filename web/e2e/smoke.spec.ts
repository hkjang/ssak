import { expect, test } from "@playwright/test";

test("login, version display, admin navigation and route refresh work without page errors", async ({
  page,
}) => {
  const pageErrors: string[] = [];
  page.on("pageerror", (error) => pageErrors.push(error.message));

  await page.goto("/login");
  await expect(page.getByRole("heading", { name: "로그인" })).toBeVisible();
  await expect(page.getByText(/ssak (v0\.1\.0|vdev)/)).toBeVisible();

  await page.getByLabel("아이디").fill(process.env.E2E_USERNAME || "admin");
  await page
    .getByLabel("비밀번호")
    .fill(process.env.E2E_PASSWORD || "ssak-test-password-123");
  await page.getByRole("button", { name: "로그인" }).click();
  await expect(page.getByRole("heading", { name: "대시보드" })).toBeVisible();

  await page.getByRole("link", { name: "워크플로", exact: true }).click();
  await expect(page.getByRole("heading", { name: "워크플로" })).toBeVisible();
  await page.reload();
  await expect(page).toHaveURL(/\/workflows$/);
  await expect(page.getByRole("heading", { name: "워크플로" })).toBeVisible();

  await page.getByText("admin", { exact: true }).last().click();
  await expect(page.getByText(/ssak (v0\.1\.0|vdev)/)).toBeVisible();
  await page.waitForTimeout(400);
  await page.screenshot({ path: "/tmp/ssak-dashboard.png", fullPage: true });
  expect(pageErrors).toEqual([]);
});
