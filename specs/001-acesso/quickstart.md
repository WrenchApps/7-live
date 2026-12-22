# Acesso web local

Com Docker Desktop em modo Linux e Docker Compose, execute na raiz do monorepo

```sh
docker compose up --build -d
docker compose ps
```

Abra [o portal](http://localhost:5173). Na primeira execução o Docker baixa o código do GoWrench na revisão fixada, compila o BFF e inicializa o PostgreSQL. A migração de criação roda apenas em um volume vazio.

## Roteiro manual

1. Escolha **Criar conta**. Use um endereço fictício novo de example.org e uma senha de teste com 15 a 128 caracteres. Tente confirmar com uma senha diferente e confira o erro junto ao campo.
2. Confirme corretamente. Repita o cadastro com e-mail em caixa alta e senha diferente. A mensagem de processamento deve ser a mesma.
3. Entre com a senha original. Atualize a página e confira o e-mail em **Meu espaço**.
4. Clique em **Sair**. Use Voltar e atualize a página. O e-mail da conta deve permanecer oculto.

## Validação automatizada

```sh
docker compose run --rm test-identity
docker compose run --build --rm e2e
```

A construção do portal executa Vitest, TypeScript e Vite. O primeiro comando acima testa domínio, handlers, persistência e concorrência com PostgreSQL e executa go vet. O segundo usa Chromium com o portal real, inclusive o BFF, e simula uma expiração curta no teste de tela pequena. Os testes de navegador criam contas fictícias no banco local.

Para experimentar a expiração real, defina `SESSION_TTL=30s` no ambiente do Compose e execute `docker compose up -d --force-recreate identity bff web`. Faça uma nova entrada e aguarde. Remova a variável e repita o comando para restaurar uma hora.

## Limites do ambiente

O Compose é exclusivo para desenvolvimento local. Usa HTTP no loopback, senha de banco de desenvolvimento e cookie sem Secure. Para publicar, configure HTTPS, credenciais próprias e COOKIE_SECURE=true. Não exponha o banco, o serviço interno ou o BFF diretamente. Não use dados reais de saúde.

Encerre com `docker compose down`. O volume de dados persiste.
