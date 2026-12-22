import { test, expect } from "@playwright/test";

const url = process.env.PORTAL_URL || "http://localhost:5173";

test("Hoje: criar, corrigir, editar e arquivar", async ({ page }) => {
  const email = crypto.randomUUID() + "@example.org";
  const password = "somente para testes 333";
  const api = page.request;
  expect(
    (
      await api.post(url + "/api/register", {
        data: { email, password, confirmation: password },
      })
    ).status(),
  ).toBe(200);
  expect(
    (
      await api.post(url + "/api/login", { data: { email, password } })
    ).status(),
  ).toBe(200);
  await page.goto(url);
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  const dialog = page.getByRole("dialog");
  await button("Criar primeiro hábito").click();
  await expect(page.getByText("0%")).toHaveCount(0);
  await page.getByLabel("Nome do hábito").fill("Hidratação");
  await page.getByLabel("Pilar").selectOption("water");
  await page.getByLabel("Como acompanhar").selectOption("cups");
  await page.getByLabel("Meta diária").fill("8");
  await button("Criar hábito").click();
  await expect(page.getByText("0 de 8 copos")).toBeVisible();
  await button("Novo hábito").click();
  await page.getByLabel("Nome do hábito").fill("Oração");
  await page.getByLabel("Pilar").selectOption("faith");
  await button("Criar hábito").click();
  await expect(dialog).not.toBeVisible();
  async function record(total: number) {
    await button("Registrar total de Hidratação").click();
    await page.getByLabel("Total em copos").fill(String(total));
    await button("Salvar").click();
    await expect(dialog).not.toBeVisible();
  }
  await record(5);
  await button("Concluir Oração").click();
  await expect(page.getByText("50%", { exact: true })).toBeVisible();
  await record(8);
  await record(8);
  await expect(page.getByText("100%", { exact: true })).toBeVisible();
  await button("Desmarcar Oração").click();
  await expect(page.getByText("50%", { exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByText("50%", { exact: true })).toBeVisible();
  await page.setViewportSize({ width: 360, height: 740 });
  await button("Editar meta de Hidratação").click();
  await page.getByLabel("Nova meta em copos").fill("10");
  await button("Salvar").click();
  await expect(page.getByText("Amanhã: 10 copos")).toBeVisible();
  await expect(page.getByText("8 de 8 copos")).toBeVisible();
  await button("Arquivar Oração").click();
  await button("Arquivar").click();
  await expect(page.getByText("Arquivado a partir de amanhã")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  await page.route(
    "**/api/habits/record",
    (route) => route.fulfill({ status: 409, json: {} }),
    { times: 1 },
  );
  await button("Concluir Oração").click();
  await expect(page.getByRole("alert")).toContainText("Atualize");
  await button("Atualizar").click();
  await expect(button("Concluir Oração")).toBeEnabled();
  await page.getByRole("link", { name: "Perfil" }).click();
  await expect(page.getByLabel("Nome", { exact: true })).toBeVisible();
});
