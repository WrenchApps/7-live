# Tarefas 004
## Preparação
- [x] T001 Publicar specs/004-historico/contracts/openapi.yaml e permitir a rota em web/default.conf
## Fundação
- [x] T002 Ler intervalos privados em backend/business/habits/internal/infra/repositories/store.go
## P1 — Calendário
- [x] T003 [US1] Implementar consulta em backend/business/habits/internal/usecases/history.go e conectar o controlador
- [x] T004 [P] [US1] Criar calendário, seleção diária e estados de falha em web/src/History.tsx
## P2 — Comparação
- [x] T005 [US2] Calcular períodos e diferenças em backend/business/habits/internal/domain/history.go e exibir filtros no portal
## P3 — Sequência
- [x] T006 [US3] Calcular dias completos sem filtro e exibir em web/src/Today.tsx e web/src/History.tsx
## Validação
- [x] T007 Validar intervalos e correções em backend/business/habits/internal/usecases/history_test.go
- [x] T008 Validar portal e regressões com web/tests/history.spec.ts
## Ordem
Após o contrato, avançar interface e persistência em paralelo. Verificar o calendário antes dos comparativos, a sequência após correções e as regressões por último.
