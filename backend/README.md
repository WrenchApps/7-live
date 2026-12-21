# Backend

O backend em Go usa PostgreSQL e se divide em duas camadas, conforme as [decisões 005 e 006](../docs/decisoes.md).

| Camada | Pasta | Responsabilidade |
| --- | --- | --- |
| Business Layer | [business/](business/) | Aplicações de negócio organizadas por domínio |
| Entrypoint Layer | [entrypoint/android/](entrypoint/android/) | API REST do aplicativo Android |
| Entrypoint Layer | [entrypoint/web/](entrypoint/web/) | API REST do portal web |

Todos os BFFs da camada de entrada devem usar o [GoWrench](https://github.com/WrenchApps/GoWrench), conforme a [decisão 007](../docs/decisoes.md).

Os projetos de entrada recebem e devolvem JSON conforme seus contratos OpenAPI. Se uma regra valer para os dois clientes, implemente-a uma vez no domínio responsável.
