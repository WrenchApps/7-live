import { test, expect } from "@playwright/test";

const url = process.env.PORTAL_URL || "http://localhost:5173";

test("histórico privado, período, filtro e sequência após correção", async ({
  page,
  request,
}) => {
  const email = crypto.randomUUID() + "@example.org",
    password = "somente para testes 444";
  const api = page.request;
  const post = (path: string, data: object) =>
    api.post(url + "/api/" + path, { data });
  const zone = await page.evaluate(
    () => Intl.DateTimeFormat().resolvedOptions().timeZone,
  );
  const query = { period: "week", zone };
  const path = url + "/api/habits/history";
  expect((await request.post(path, { data: query })).status()).toBe(401);
  expect(
    (
      await post("register", { email, password, confirmation: password })
    ).status(),
  ).toBe(200);
  expect((await post("login", { email, password })).status()).toBe(200);
  expect(
    (await post("habits/history", { ...query, accountId: 1 })).status(),
  ).toBe(400);
  const empty = await (await post("habits/history", query)).json();
  expect(empty.current.percent).toBeNull();
  expect(empty.days.at(-1).date).toBe(empty.today);
  const created = await (
    await post("habits/create", {
      zone,
      date: empty.today,
      name: "Reflexão",
      unit: "check",
      pillar: "faith",
      target: 1,
    })
  ).json();
  expect(created.streak).toBe(0);
  await page.goto(url);
  await page.getByRole("button", { name: "Concluir Reflexão" }).click();
  await expect(page.getByText("1 dia seguido", { exact: true })).toBeVisible();
  await page.getByRole("link", { name: "Histórico" }).click();
  const stats = page.locator(".stats");
  await expect(stats).toContainText("100%");
  await expect(stats).toContainText("Sem base");
  await expect(page.locator(".detail-panel")).toContainText("Reflexão");
  await page.getByRole("button", { name: "Mês", exact: true }).click();
  await expect(page.locator(".day-grid button")).toHaveCount(
    Number(empty.today.slice(-2)),
  );
  await page.setViewportSize({ width: 360, height: 760 });
  const filter = page.getByLabel("Filtrar por pilar");
  await filter.selectOption("water");
  await expect(stats).toContainText("Nenhuma meta");
  await expect(stats).toContainText("1 dia");
  await page.getByRole("button", { name: "Período anterior" }).click();
  await expect(
    page.getByRole("button", { name: "Voltar para hoje" }),
  ).toBeVisible();
  await page.locator(".day-grid button").first().click();
  await expect(page.locator(".detail-panel h2")).toHaveText(/^1 de /);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  await page.route("**/api/habits/history", (r) => r.fulfill({ status: 503 }), {
    times: 1,
  });
  await page.getByRole("button", { name: "Voltar para hoje" }).click();
  await expect(page.getByRole("alert")).toContainText("Não foi possível");
  await page.getByRole("button", { name: "Tentar novamente" }).click();
  await expect(stats).toContainText("1 dia");
  await page.getByRole("link", { name: "Hoje", exact: true }).click();
  await page.getByRole("button", { name: "Desmarcar Reflexão" }).click();
  await expect(
    page.getByText("0 dias seguidos", { exact: true }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Histórico" }).click();
  await expect(stats).toContainText("0 dias");
  await expect(page.locator(".detail-panel")).toContainText("Não concluído");
});
