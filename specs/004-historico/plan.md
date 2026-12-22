# Plano 004 — Histórico e evolução

## Resumo
Entregar consulta semanal e mensal, comparação por pilar e sequência geral. O calendário é somente leitura.

## Contexto técnico
Portal React e TypeScript, BFF GoWrench, módulo Go de hábitos e PostgreSQL. Sem migração. A [consulta](contracts/openapi.yaml) usa o fuso do navegador e a conta da sessão.

## Constitution Check
Antes e após o desenho, os dados permanecem privados e limitados à finalidade de acompanhar a rotina. O cálculo usa regras de domínio e interfaces locais. Usar exemplos fictícios e testar também falhas de autorização, datas e intervalos vazios.

## Estrutura
web/src/History.tsx, backend/business/habits/internal e a rota permitida em web/default.conf. Ver [dados](data-model.md), [decisões](research.md) e [validação](quickstart.md).

## Complexidade
Sem exceções. O mesmo cálculo de sequência atende às duas telas.
