# Orientações para o Codex

Este monorepo reúne o projeto de um aplicativo de saúde para a comunidade adventista.

- Priorize a simplicidade nas especificações, nos planos e no código (decisão 009). Escolha a solução mais simples que atenda aos requisitos atuais. Evite abstrações e dependências para cenários hipotéticos.
- Considere o aplicativo Android (`android/`), o portal web (`web/`) e o backend (`backend/`) ao identificar os componentes afetados por uma funcionalidade.
- Siga a decisão 005 em `docs/decisoes.md` ao planejar e implementar funcionalidades. Use Kotlin com Jetpack Compose no Android e TypeScript com React e Vite no portal.
- Siga a decisão 006 no backend em Go com PostgreSQL. Organize as aplicações por domínio em `backend/business/`. Mantenha as regras de negócio independentes dos projetos em `backend/entrypoint/android/` e `backend/entrypoint/web/`. Ao alterar uma API REST, atualize o contrato OpenAPI correspondente.
- Aplique a decisão 007 ao especificar, planejar e implementar qualquer BFF em `backend/entrypoint/`. O uso do [GoWrench](https://github.com/WrenchApps/GoWrench) é obrigatório para todos os BFFs atuais e futuros.
- Ao especificar, planejar ou implementar aplicações em `backend/business/`, siga a decisão 008 e consulte [o guia de arquitetura](docs/arquitetura-business.md). Crie um handler por caso de uso e injete dependências por interfaces definidas pelo consumidor.
- Escreva as especificações em português do Brasil usando o GitHub Spec Kit.
- Antes de implementar uma funcionalidade, consulte a especificação em `specs/`. Se ela ainda não existir, comece pelo fluxo de especificação do Spec Kit.
- Acrescente cada decisão confirmada ao histórico em `docs/decisoes.md`. Quando uma decisão mudar, indique qual entrada anterior ela substitui. Atualize também a especificação da funcionalidade afetada, se houver.
- Ao concluir um ajuste, valide as mudanças, faça commit apenas dos arquivos da tarefa e envie a branch ao GitHub. Se já houver um PR aberto para o mesmo ajuste, atualize-o. Caso contrário, abra um PR para `main` sem pedir nova confirmação. Envie o link na resposta final. Respeite instruções explícitas para manter o trabalho local ou usar outra branch de destino.
- Abra os pull requests prontos para revisão por padrão. Use rascunho (Draft) somente se o usuário pedir explicitamente (decisão 011).
- Use dados fictícios nos exemplos e testes. Não inclua informações pessoais de saúde no repositório.
