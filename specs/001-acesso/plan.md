# Plano 001 — Acesso web
## Resumo
Entregar cadastro, entrada, consulta e saída na mesma origem. O portal envia JSON ao BFF GoWrench. Somente a aplicação de identidade acessa o PostgreSQL.
## Contexto técnico
React, TypeScript, Vite, Tailwind, componentes no padrão shadcn/ui, Go e PostgreSQL 17. Docker Compose para execução local. Sem perfil ou Android.
## Constitution Check
Antes e após desenho: uma aplicação, um BFF, quatro operações e nenhum dado de saúde. Regras no domínio, portas locais e injeção manual. Usar dados fictícios, testes de concorrência, sessão e navegação. Sem exceções.
## Estrutura
web/ contém o portal, backend/entrypoint/web/ configura o BFF e backend/business/identity/ concentra a identidade. Ver [contrato](contracts/openapi.yaml), [modelo](data-model.md), [decisões](research.md) e [execução](quickstart.md).
## Validação
P1 cria uma conta única. P2 verifica credenciais e revogação. Validar integração nos contêineres e navegação no Chromium.
