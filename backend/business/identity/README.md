# Identidade

O serviço atende exclusivamente ao BFF. A inicialização em cmd/api conecta as portas dos casos de uso de acesso e perfil ao PostgreSQL. O serviço exige DATABASE_URL e SESSION_TTL (duração Go). O cookie usa Secure por padrão.

Veja o [contrato de acesso](../../../specs/001-acesso/contracts/openapi.yaml), o [contrato de perfil](../../../specs/002-perfil/contracts/openapi.yaml) e o [guia de testes](../../../specs/001-acesso/quickstart.md).
