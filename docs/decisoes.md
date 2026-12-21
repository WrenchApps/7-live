# Histórico de decisões do 7-live

## 001 — Organização do monorepo

O aplicativo de saúde para a comunidade adventista e seu backend compartilham o mesmo repositório. O app Android fica em [android/](../android/) e os serviços ficam em [backend/](../backend/).

## 002 — Especificações com GitHub Spec Kit

Usamos o GitHub Spec Kit com o Codex. Cada funcionalidade tem uma especificação em português em `specs/`, compartilhada pelo app e pelo backend quando envolver os dois componentes.

## 003 — Linguagem do backend

O backend do 7-live será desenvolvido em Go (Golang).

## 004 — Portal web

O 7-live também terá um portal web. A estrutura da decisão 001 passa a incluir [web/](../web/) para manter o frontend do portal separado do aplicativo Android e do backend em Go.

## 005 — Tecnologias dos aplicativos e arquitetura compartilhada

O aplicativo Android será nativo, em Kotlin com Jetpack Compose e Material 3, para facilitar a integração com recursos do dispositivo. Usaremos MVVM, Retrofit para HTTP, Room para persistência local, Hilt para injeção de dependências e Kotlin Coroutines com Flow para operações assíncronas e fluxos de dados.

O portal usará TypeScript com React e Vite. A interface combinará Tailwind CSS e shadcn/ui. Usaremos React Router para navegação, TanStack Query para consultas e cache, React Hook Form e Zod para formulários e validação, Vitest para testes automatizados e Playwright para testes de ponta a ponta.

A proposta inicial de uma API única foi substituída pela decisão 006. Permanecem Go, REST, JSON, OpenAPI, PostgreSQL e a centralização das regras de negócio no backend.

## 006 — Aplicações de negócio e entradas por cliente

O backend terá duas camadas. Esta decisão substitui apenas a parte da decisão 005 que previa uma API única para os dois clientes.

- **Business Layer** (`backend/business/`) reúne as aplicações de negócio organizadas por domínio. Cada aplicação concentra as regras, as validações de domínio e os casos de uso que os clientes compartilham.
- **Entrypoint Layer** (`backend/entrypoint/`) reúne os projetos que atendem cada cliente. O projeto `android/` atenderá o aplicativo Android e o projeto `web/` atenderá o portal. Cada um receberá requisições REST, acionará os casos de uso necessários e adaptará as respostas JSON ao seu cliente.

Assim, os formatos de entrada e saída podem evoluir por cliente sem duplicar regras de negócio. A camada de negócio independe dos projetos de entrada. A divisão em pastas deixa em aberto como as aplicações serão implantadas.

## 007 — GoWrench obrigatório nos BFFs

Toda aplicação BFF (Backend for Frontend) da camada de entrada deve usar o [GoWrench](https://github.com/WrenchApps/GoWrench). A decisão abrange os BFFs do Android e do portal web e qualquer BFF futuro. A obrigatoriedade não se estende às aplicações de negócio.

A versão e a forma de integração serão definidas posteriormente, considerando a documentação do GoWrench.
