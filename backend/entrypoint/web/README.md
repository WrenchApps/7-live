# Entrypoint do portal web

Este BFF deve usar o [GoWrench](https://github.com/WrenchApps/GoWrench), conforme a [decisão 007](../../../docs/decisoes.md).

Projeto em Go que expõe a API REST do [portal web](../../../web/). Adapta as requisições e respostas do portal aos casos de uso da [camada de negócio](../../business/).

O Compose compila a revisão do GoWrench fixada na raiz. O [manifesto](config.yaml) encaminha o cookie ao serviço correspondente. A rota específica de [hábitos](../../../specs/003-habitos/contracts/openapi.yaml) vem antes da rota geral de [acesso](../../../specs/001-acesso/contracts/openapi.yaml) e [perfil](../../../specs/002-perfil/contracts/openapi.yaml). O servidor do portal limita as rotas públicas a esses contratos. Mantenha o BFF e as aplicações de negócio na rede interna.

A consulta de [histórico e evolução](../../../specs/004-historico/contracts/openapi.yaml) usa a mesma rota de hábitos e só lê dados da conta autenticada.
