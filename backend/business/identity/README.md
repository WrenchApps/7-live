# Identidade

O serviço atende exclusivamente ao BFF. A inicialização em cmd/api conecta as portas dos quatro casos de uso ao PostgreSQL. O serviço exige DATABASE_URL e SESSION_TTL (duração Go). O cookie usa Secure por padrão.

Veja o [contrato público](../../../specs/001-acesso/contracts/openapi.yaml) e o [guia de testes](../../../specs/001-acesso/quickstart.md).
