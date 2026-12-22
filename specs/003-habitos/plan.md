# Plano 003 — Hábitos e metas diárias

## Resumo
Hoje reúne hábitos, progresso e correções. Perfil continua disponível no menu. Sem registro retroativo. A sequência depende da spec 004.
## Contexto técnico
React e TypeScript no portal, GoWrench no BFF web, módulo Go de hábitos e PostgreSQL. Ver [contrato](contracts/openapi.yaml), [modelo](data-model.md) e [validação](quickstart.md).
## Constitution Check
Antes e após o desenho, o domínio independe da interface e os handlers recebem portas pequenas. A sessão restringe a conta. Somente o titular vê os registros. Usar dados fictícios nos testes e não registrar corpos de requisição.
## Estrutura
web/src/Today.tsx, backend/entrypoint/web/config.yaml e backend/business/habits com domínio, casos de uso, repositório e controladores.
## Complexidade
Sem exceções. A versão da meta é necessária para preservar o passado. [Escolhas](research.md).
