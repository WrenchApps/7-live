# Tarefas 003
## Preparação
- [x] T001 Integrar compose.yaml, backend/entrypoint/web/config.yaml e web/default.conf
## Fundação
- [x] T002 Definir backend/business/habits/migrations/003.sql e internal/domain/habit.go no mesmo módulo
## P1 — primeira meta
- [x] T003 [US1] Consultar e criar hábitos em backend/business/habits/internal/usecases e internal/infra/repositories
- [x] T004 [P] [US1] Criar tela vazia e formulário em web/src/Today.tsx
## P2 — corrigir o total
- [x] T005 [US2] Gravar valor absoluto no módulo habits em internal/usecases/handlers.go e refletir o resumo em web/src/Today.tsx
## P3 — amanhã
- [x] T006 [US3] Agendar meta e arquivamento em backend/business/habits/internal/usecases e web/src/Today.tsx
## Validação
- [x] T007 Verificar datas e isolamento em backend/business/habits/internal/infra/repositories/store_test.go
- [x] T008 Validar as três histórias em web/tests/habits.spec.ts e regressões anteriores
## Dependências
Preparação e fundação precedem as três histórias. Interface e handlers podem avançar em paralelo após o contrato. Verificar primeiro criação, depois 50/100/50 e vigência futura.
