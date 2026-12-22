# Validar perfil
Na raiz, use `docker compose up -d --build`. A migração idempotente também atende volumes criados pela spec 001. Abra http://localhost:5173, registre uma conta fictícia, entre e salve só o nome. Selecione dois objetivos, ative lembretes e salve. Saia e entre novamente. Confira a saudação e as escolhas. Limpe os opcionais, desative os lembretes e verifique que os objetivos continuam marcados.

Execute `docker compose run --rm test-identity` e `docker compose run --build --rm e2e` após subir a aplicação. Os testes criam contas fictícias no banco local.
