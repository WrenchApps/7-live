# 7 Lives

Monorepo de um aplicativo de saúde para a comunidade adventista.

**Simplicidade em primeiro lugar.** Escolha a solução mais simples que atenda aos requisitos atuais e seja fácil de entender, testar e manter.

## Estrutura

Para testar o acesso local, execute `docker compose up --build -d` na raiz e abra [o portal](http://localhost:5173). Consulte o [guia de execução e testes](specs/001-acesso/quickstart.md).

- [android/](android/) — aplicativo nativo em Kotlin com Jetpack Compose.
- [web/](web/) — portal em TypeScript com React e Vite.
- [backend/](backend/) — aplicações de negócio em Go com PostgreSQL e APIs REST para Android e web.
- [Histórico de decisões](docs/decisoes.md) — decisões sobre o projeto e o desenvolvimento.

## Como trabalhar com as especificações

Usamos o [GitHub Spec Kit](https://github.com/github/spec-kit) com o Codex. As especificações ficam em `specs/` e são escritas em português do Brasil.

1. Consulte a [constituição](.specify/memory/constitution.md) e o [índice das especificações do portal](specs/README.md).
2. Para cada funcionalidade, use `$speckit-specify` e descreva quem vai usá-la, o que precisa fazer e qual resultado espera.
3. Revise a especificação e esclareça dúvidas com `$speckit-clarify`.
4. Gere o plano com `$speckit-plan` e as tarefas com `$speckit-tasks`.
5. Confira a consistência com `$speckit-analyze` antes de executar `$speckit-implement`.

## Ambiente local

As skills do Codex ficam em `.agents/skills/`. Para reproduzir a instalação da CLI em PowerShell com Python 3.12, execute na raiz do repositório

```powershell
py -3.12 -m venv .venv
.\.venv\Scripts\python.exe -m pip install https://github.com/github/spec-kit/archive/refs/tags/v1.5.1.zip
.\.venv\Scripts\specify.exe integration list
```

A integração padrão é `codex`. Os scripts do projeto usam PowerShell.
