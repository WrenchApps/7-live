import { test, expect } from "vitest";
import { validate } from "./validation";

test("aceita caixa mista e espaços externos", () => {
  expect(validate(" TESTE@example.org ", "senha")).toEqual({});
});
test("indica campos inválidos antes do envio", () => {
  expect(Object.keys(validate("invalido", "curta", "outra"))).toEqual([
    "email",
    "password",
    "confirmation",
  ]);
});
