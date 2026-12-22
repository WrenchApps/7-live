# Validar hábitos
Execute `docker compose up -d --build` na raiz e abra http://localhost:5173. Entre em uma conta fictícia. Em Hoje crie uma meta de oito copos e uma de oração com marcação simples. Salve cinco copos e marque oração. Confira 50%. Salve oito duas vezes e confira 100%. Desmarque oração e recarregue. Confira 50%. Altere a meta para dez e arquive oração. As alterações devem aparecer como previstas para amanhã.

Execute `docker compose run --rm test-habits`, `docker compose run --rm test-identity` e `docker compose run --rm --build e2e`. O teste do repositório usa datas controladas para simular a virada sem mudar o relógio da máquina.

Se o BFF já estava em execução antes da atualização, rode `docker compose up -d --force-recreate --no-deps bff web` para recarregar as rotas do GoWrench e o endereço interno do proxy.

## Resultado da validação local
Os testes de domínio, handlers, controle HTTP, PostgreSQL e go vet passaram. No Chromium, os cinco cenários de acesso, hábitos e perfil passaram. A sequência de dias consecutivos depende da spec 004.
