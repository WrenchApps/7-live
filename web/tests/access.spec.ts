import { test, expect } from "@playwright/test";

const url = process.env.PORTAL_URL || "http://localhost:5173";
const password = "somente para testes 123";
test("cadastro, duplicidade, entrada, retorno e saída", async ({ page }) => {
  const email = "pessoa" + Date.now() + "@example.org";
  await page.goto(url);
  await page.getByRole("button", { name: "Criar conta" }).click();
  await page.locator("#email").fill("erro");
  await page.locator("#password").fill(password);
  await page.locator("#confirmation").fill("outro");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Digite um e-mail válido.")).toBeVisible();
  await expect(page.getByText("As senhas precisam ser iguais.")).toBeVisible();
  await page.locator("#email").fill(email);
  await page.locator("#confirmation").fill(password);
  await page.keyboard.press("Enter");
  await expect(page.getByRole("status")).toContainText("Cadastro processado");
  const duplicate = await page.request.post(url + "/api/register", {
    data: {
      email: " " + email.toUpperCase() + " ",
      password: password + "x",
      confirmation: password + "x",
    },
  });
  expect(duplicate.status()).toBe(200);
  await page.locator("#email").fill(email);
  await page.locator("#password").fill(password + "x");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("alert")).toHaveText(
    "E-mail ou senha inválidos.",
  );
  await page.locator("#password").fill(password);
  await page.keyboard.press("Enter");
  await expect(page.getByText(email)).toBeVisible();
  await page.goto(url + "/espaco");
  await expect(page.getByText(email)).toBeVisible();
  const cookie = (await page.context().cookies(url + "/api/session")).find(
    (c) => c.name === "seven_session",
  );
  expect(cookie?.httpOnly).toBe(true);
  await page.getByRole("button", { name: "Sair" }).click();
  await expect(page.getByRole("status")).toContainText("Você saiu");
  await page.goBack();
  await expect(page.getByRole("button", { name: "Entrar" })).toBeEnabled();
  await expect(page.getByText(email)).toHaveCount(0);
  const old = await page.request.get(url + "/api/session", {
    headers: { Cookie: "seven_session=" + cookie?.value },
  });
  expect(old.status()).toBe(401);
});

test("expiração oculta dados mesmo sem interação em tela pequena", async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 740 });
  const email = "movel@example.org";
  await page.route("**/api/profile", (route) =>
    route.fulfill({
      json: {
        name: "Ana",
        birthDate: "",
        church: "",
        district: "",
        goals: [],
        reminders: false,
      },
    }),
  );
  await page.route("**/api/session", (route) =>
    route.fulfill({
      json: { email, expiresAt: new Date(Date.now() + 1500).toISOString() },
    }),
  );
  await page.goto(url + "/#perfil");
  await expect(page.getByText(email)).toBeVisible();
  await expect(
    page.getByText("Sua sessão expirou. Entre novamente."),
  ).toBeVisible();
  await expect(page.getByText(email)).toHaveCount(0);
  await expect(page.getByText("Olá, Ana!")).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
});
