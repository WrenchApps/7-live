# Tarefas 001
## Preparação
- [x] T001 Configurar serviços locais em compose.yaml e backend/entrypoint/web/config.yaml
## Fundação
- [x] T002 Definir persistência em backend/business/identity/migrations/001.sql e contrato em specs/001-acesso/contracts/openapi.yaml
## P1 — validar dez cadastros repetidos
- [x] T003 [US1] Implementar cadastro único em backend/business/identity/internal/usecases/register/handler.go
- [x] T004 [P] [US1] Criar formulário e validação em web/src/App.tsx
## P2 — entrar, sair e voltar
- [x] T005 [US2] Implementar entrada e sessão em backend/business/identity/internal/controllers/http.go
- [x] T006 [US2] Proteger a área pessoal em web/src/App.tsx
## Validação
- [x] T007 Verificar persistência em backend/business/identity/internal/infra/repositories/store_test.go
- [x] T008 Validar navegação em web/tests/access.spec.ts e atualizar specs/001-acesso/quickstart.md
## Dependências e estratégia
Preparação e fundação antes das histórias. T003 e T004 podem avançar em paralelo. Validar P1 antes da aceitação de P2. Concluir com a verificação integrada.
