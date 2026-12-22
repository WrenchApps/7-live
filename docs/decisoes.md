# Histórico de decisões do 7 Lives

## 001 — Organização do monorepo

O aplicativo de saúde para a comunidade adventista e seu backend compartilham o mesmo repositório. O app Android fica em [android/](../android/) e os serviços ficam em [backend/](../backend/).

## 002 — Especificações com GitHub Spec Kit

Usamos o GitHub Spec Kit com o Codex. Cada funcionalidade tem uma especificação em português em `specs/`, compartilhada pelo app e pelo backend quando envolver os dois componentes.

## 003 — Linguagem do backend

O backend do 7 Lives será desenvolvido em Go (Golang).

## 004 — Portal web

O 7 Lives também terá um portal web. A estrutura da decisão 001 passa a incluir [web/](../web/) para manter o frontend do portal separado do aplicativo Android e do backend em Go.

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

## 008 — Arquitetura interna das aplicações de negócio

Cada aplicação em `backend/business/` terá um módulo Go próprio. Adotamos Clean Architecture para orientar as dependências, Vertical Slice para organizar os casos de uso e DDD para modelar o domínio. Cada caso de uso terá um handler e definirá as interfaces pequenas de que precisar. A infraestrutura implementará essas interfaces e o bootstrap injetará as dependências por construtores.

Essa organização permite testar as regras e os casos de uso sem banco de dados ou serviços externos. O [guia técnico da Business Layer](arquitetura-business.md) detalha a estrutura, as restrições e os testes. Os BFFs continuam seguindo a decisão 007.

## 009 — Simplicidade em primeiro lugar

Em todo o projeto, escolha a solução mais simples que atenda aos requisitos atuais e seja fácil de entender, testar e manter. Só adicione camadas, abstrações ou dependências quando houver uma necessidade concreta.

## 010 — Portal web primeiro

O primeiro ciclo prioriza o portal web e o backend. Cada [especificação](../specs/README.md) cobre a experiência no portal, as responsabilidades do BFF web e as regras de negócio. O aplicativo Android fica para um ciclo posterior.

## 011 — Pull requests prontos para revisão

Ao concluir cada ajuste, o Codex deve validar e publicar as mudanças da tarefa, abrir um PR para `main` se ainda não houver um para o ajuste e enviar o link ao usuário. Se já existir um PR aberto para o mesmo trabalho, atualize-o e envie o mesmo link. Essa autorização dispensa nova confirmação para o envio e a abertura do PR. O merge continua sendo uma decisão separada.

Abra os pull requests do 7 Lives prontos para revisão por padrão. Use o modo rascunho (Draft) apenas quando solicitado explicitamente.

## 012 — Nome do projeto

O nome público passa a ser **7 Lives** para permitir a escolha de um domínio disponível. O repositório fica em [WrenchApps/7-lives](https://github.com/WrenchApps/7-lives) e o pacote web usa o identificador `seven-lives`.
