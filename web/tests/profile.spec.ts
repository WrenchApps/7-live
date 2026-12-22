import { test, expect, type APIRequestContext } from "@playwright/test";
const url = process.env.PORTAL_URL || "http://localhost:5173";
const password = "somente para testes 222";

async function enter(api: APIRequestContext) {
  const email = crypto.randomUUID() + "@example.org";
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
  return email;
}

test("perfil opcional, preferências e remoção após entrar novamente", async ({
  page,
}) => {
  const email = await enter(page.request);
  await page.goto(url + "/#perfil");
  const save = page.getByRole("button", { name: "Salvar alterações" });
  const reminders = page.getByRole("switch");
  const name = page.getByLabel("Nome", { exact: true });
  await expect(reminders).not.toBeChecked();
  const pillars = page.getByRole("group", { name: "Pilares" });
  await expect(pillars.getByRole("button", { pressed: false })).toHaveCount(8);
  await name.fill("   ");
  await save.click();
  await expect(page.getByRole("alert")).toContainText("Informe seu nome");
  await name.fill("Ana");
  await save.click();
  await expect(page.getByText("Olá, Ana!")).toBeVisible();
  await page.locator("#church").fill("Comunidade de Teste");
  await page.locator("#district").fill("Distrito de Teste");
  await page.locator("#birthDate").fill("2000-02-29");
  await page.getByRole("button", { name: "Água" }).click();
  await page.getByRole("button", { name: "Descanso" }).click();
  await reminders.check();
  await page.route("**/api/profile", (r) => r.fulfill({ status: 503 }), {
    times: 1,
  });
  await save.click();
  await expect(page.getByRole("alert")).toContainText(
    "Não foi possível salvar",
  );
  await expect(page.locator("#church")).toHaveValue("Comunidade de Teste");
  await save.click();
  await expect(page.getByRole("status")).toContainText("Perfil salvo");
  await page.getByRole("button", { name: "Sair" }).click();
  await page.locator("#email").fill(email);
  await page.locator("#password").fill(password);
  await page.getByRole("button", { name: "Entrar" }).click();
  await expect(reminders).toBeChecked();
  await expect(page.locator("#district")).toHaveValue("Distrito de Teste");
  await expect(page.locator("#birthDate")).toHaveValue("2000-02-29");
  await expect(pillars.getByRole("button", { pressed: true })).toHaveCount(2);
  await page.setViewportSize({ width: 360, height: 740 });
  for (const id of ["church", "district", "birthDate"])
    await page.locator("#" + id).fill("");
  await reminders.uncheck();
  await save.click();
  await expect(page.getByRole("status")).toContainText("Perfil salvo");
  await page.reload();
  await expect(reminders).not.toBeChecked();
  for (const id of ["church", "district", "birthDate"])
    await expect(page.locator("#" + id)).toHaveValue("");
  await expect(pillars.getByRole("button", { pressed: true })).toHaveCount(2);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
});

test("apenas a sessão determina o perfil e erros não alteram dados", async ({
  page,
  request,
}) => {
  const path = url + "/api/profile";
  const a = page.request,
    b = request;
  expect((await a.get(path)).status()).toBe(401);
  expect((await a.patch(path, { data: { name: "Ana" } })).status()).toBe(401);
  const email = await enter(a);
  const saved = {
    name: "Ana",
    birthDate: "2000-01-02",
    church: "Teste",
    district: "Teste",
    goals: ["water"],
    reminders: true,
  };
  expect((await a.patch(path, { data: saved })).status()).toBe(200);
  await enter(b);
  expect((await (await b.get(path)).json()).name).toBe("");
  expect((await b.get(path + "?email=" + email)).status()).toBe(400);
  expect((await b.patch(path, { data: { name: "Bia", email } })).status()).toBe(
    400,
  );
  expect((await b.patch(path, { data: { name: "Bia" } })).status()).toBe(200);
  for (const change of [
    { name: "  " },
    { birthDate: "2099-11-11" },
    { birthDate: "2001-02-29" },
    { goals: ["unknown"] },
  ]) {
    expect(
      (await a.patch(path, { data: { name: "Alterado", ...change } })).status(),
    ).toBe(400);
  }
  expect(await (await a.get(path)).json()).toEqual(saved);
  expect(
    await (
      await a.patch(path, { data: { name: "Ana", reminders: false } })
    ).json(),
  ).toEqual({ ...saved, reminders: false });
  expect((await (await b.get(path)).json()).name).toBe("Bia");
});
