# Entrypoint do portal web

Este BFF deve usar o [GoWrench](https://github.com/WrenchApps/GoWrench), conforme a [decisão 007](../../../docs/decisoes.md).

Projeto em Go que expõe a API REST do [portal web](../../../web/). Adapta as requisições e respostas do portal aos casos de uso da [camada de negócio](../../business/).

O Compose compila a revisão do GoWrench fixada na raiz. O [manifesto](config.yaml) encaminha o cookie ao serviço de identidade e devolve Set-Cookie ao navegador. O servidor do portal limita as rotas públicas aos contratos de [acesso](../../../specs/001-acesso/contracts/openapi.yaml) e [perfil](../../../specs/002-perfil/contracts/openapi.yaml). Mantenha o BFF e a aplicação de negócio na rede interna.
