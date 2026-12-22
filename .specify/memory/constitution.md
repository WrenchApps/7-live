<!--
Sync Impact Report
Versão inicial: modelo sem versão → 1.0.0
Princípios introduzidos: I. Simplicidade, II. Especificações, III. Domínio,
IV. Entradas por cliente, V. Privacidade, VI. Testes.
Princípios anteriores alterados ou renomeados: nenhum.
Seções adicionadas: princípios, tecnologias, fluxo de revisão e governança.
Seções removidas: nenhuma. Pendências: nenhuma.
-->

# Constituição do 7-live

O 7-live é um aplicativo de saúde para a comunidade adventista. Esta constituição
orienta as decisões de produto e engenharia no Android, no portal web e no backend.

## Princípios fundamentais

### I. Simplicidade em primeiro lugar

Escolha a solução mais simples que atenda aos requisitos atuais e seja fácil de entender,
testar e manter. Antes de criar uma camada, dependência ou abstração, identifique o
problema concreto que ela resolve. Crie apenas as partes da arquitetura necessárias
ao caso de uso. Uma possibilidade futura, por si só, não justifica complexidade hoje.

### II. Uma especificação por funcionalidade

Antes de implementar, crie ou atualize a especificação em português do Brasil em
`specs/` com o GitHub Spec Kit. Descreva quem usa a funcionalidade, o resultado esperado
e os critérios de aceitação verificáveis. Quando a mudança envolver vários componentes,
use a mesma especificação e indique as diferenças entre os clientes.

### III. Regras de negócio independentes dos clientes

Organize as aplicações de `backend/business/` por domínio, com um módulo Go por aplicação.
Mantenha as invariantes no domínio e a coordenação em um handler por caso de uso.
O mesmo comportamento de negócio deve ter uma única implementação para Android e web.

Controllers e consumers chamam os casos de uso. Os handlers dependem do domínio e de
interfaces pequenas definidas pelo consumidor. Eles não importam controllers, consumers
ou infraestrutura concreta. O bootstrap injeta as implementações por construtores.
Assim, os casos de uso podem ser testados sem banco de dados ou serviços externos.

### IV. Uma entrada por cliente

Cada cliente tem seu próprio BFF em `backend/entrypoint/`. Todos os BFFs, atuais e
futuros, devem usar [GoWrench](https://github.com/WrenchApps/GoWrench). Os projetos
`android/` e `web/` dessa camada adaptam as requisições e respostas aos respectivos
clientes e delegam as regras às aplicações de negócio. Toda alteração de uma API REST
deve incluir a atualização do contrato OpenAPI correspondente. Use JSON nas trocas.

### V. Privacidade dos dados de saúde

Use dados fictícios em testes, exemplos e demonstrações. Não inclua dados pessoais de
saúde no repositório, inclusive em capturas de tela, registros de execução e arquivos
de teste. Ao especificar uma funcionalidade que trate esses dados, identifique quais
dados são necessários, para qual finalidade e quem pode acessá-los.

### VI. Testes orientados ao comportamento

Verifique os critérios de aceitação nos componentes afetados. Cubra as regras de domínio
e os handlers com testes unitários próximos à implementação. Teste as integrações de
repositórios e clientes externos, incluindo os mapeamentos de dados. Quando uma regra
puder rejeitar uma operação, teste também a rejeição e seus efeitos sobre os dados.

## Tecnologias e limites do monorepo

- **Android** — `android/` usa Kotlin, Jetpack Compose, Material 3 e MVVM.
- **Portal web** — `web/` usa TypeScript, React e Vite, com Tailwind CSS e shadcn/ui.
- **Backend** — `backend/` usa Go e PostgreSQL. A organização interna das aplicações
  de negócio segue o [guia de arquitetura](../../docs/arquitetura-business.md).

O [histórico de decisões](../../docs/decisoes.md) detalha as escolhas técnicas.
A decisão 006 substitui a API única prevista na decisão 005. A decisão 007 exige
GoWrench nos BFFs e a decisão 008 rege as aplicações de negócio.

## Fluxo de desenvolvimento e revisão

1. Especifique o comportamento e esclareça dúvidas que afetem os critérios de aceitação.
2. No plano do Spec Kit, use a seção `Constitution Check` para verificar a simplicidade
   da solução, os limites entre componentes, os contratos afetados, o tratamento de
   dados e os testes previstos. Repita a verificação após o desenho técnico.
3. Divida o plano em tarefas ligadas aos critérios de aceitação. Inclua as mudanças
   necessárias nos contratos, testes e documentação.
4. Antes de concluir, compare a implementação com a especificação e esta constituição.
   Registre os testes executados, os resultados e qualquer lacuna de verificação.

## Governança

Esta constituição prevalece sobre planos e convenções locais conflitantes. Se uma
proposta contrariar um princípio, ajuste a solução ou proponha uma emenda antes de
adotar a mudança. Uma justificativa no plano, sozinha, não altera a constituição.

Para emendar, descreva a mudança, a motivação, os componentes afetados e a migração
necessária. Após confirmação do responsável pelo projeto, registre a decisão em
`docs/decisoes.md`, identifique o que ela substitui e atualize a constituição, a data
da alteração e os documentos afetados. Preserve a data de ratificação original.

Use versionamento semântico. Incremente **MAJOR** ao remover ou redefinir um princípio
de modo incompatível, **MINOR** ao acrescentar princípios ou ampliar orientações
compatíveis e **PATCH** ao esclarecer o texto sem mudar as regras.

**Version**: 1.0.0 | **Ratified**: 2026-12-21 | **Last Amended**: 2026-12-21
