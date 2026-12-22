# Tarefas 002
## Preparação
- [x] T001 Definir contrato em specs/002-perfil/contracts/openapi.yaml e publicar a rota em web/default.conf
## Fundação
- [x] T002 Aplicar backend/business/identity/migrations/002.sql pelo compose.yaml
## História 1 — nome e opcionais
- [x] T003 [US1] Validar dados em backend/business/identity/internal/domain/profile.go
- [x] T004 [US1] Implementar consulta e gravação em backend/business/identity/internal/usecases e internal/infra/repositories/profile.go
- [x] T005 [US1] Conectar backend/business/identity/internal/controllers/http.go ao bootstrap em cmd/api/main.go
- [x] T006 [P] [US1] Exibir perfil em web/src/Profile.tsx após autenticação e testar salvamento apenas com nome
## História 2 — preferências
- [x] T007 [US2] Implementar pilares e lembretes em web/src/Profile.tsx e backend/business/identity/internal/domain/profile.go
- [x] T008 [US2] Testar persistência após nova sessão em web/tests/profile.spec.ts
## Verificação
- [x] T009 Validar isolamento, erros, navegação e regressões pela rotina de specs/002-perfil/quickstart.md
## Ordem
Após fundação, interface e handlers podem avançar em paralelo pelo contrato. Verificar primeiro nome e depois preferências.
