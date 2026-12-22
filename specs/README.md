# Funcionalidades do portal web

Cada rascunho cobre a jornada no portal, o BFF web e as regras de negócio. As prioridades P1, P2 e P3 ordenam as histórias dentro de cada funcionalidade. As fases abaixo são uma proposta de entrega.

| Entrega | Especificação | Qualidade |
| --- | --- | --- |
| MVP | [001 — Cadastro e autenticação](001-acesso/spec.md) | [Revisão](001-acesso/checklists/requirements.md) |
| MVP | [002 — Perfil e preferências](002-perfil/spec.md) | [Revisão](002-perfil/checklists/requirements.md) |
| MVP | [003 — Hábitos e metas diárias](003-habitos/spec.md) | [Revisão](003-habitos/checklists/requirements.md) |
| MVP | [004 — Histórico e evolução](004-historico/spec.md) | [Revisão](004-historico/checklists/requirements.md) |
| Fase 2 | [005 — Avaliação inicial dos oito pilares](005-avaliacao/spec.md) | [Revisão](005-avaliacao/checklists/requirements.md) |
| Fase 2 | [006 — Desafios individuais](006-desafios-individuais/spec.md) | [Revisão](006-desafios-individuais/checklists/requirements.md) |
| Fase 3 | [007 — Desafios coletivos por igreja](007-desafios-igreja/spec.md) | [Revisão](007-desafios-igreja/checklists/requirements.md) |

Comece pelo acesso. Perfil e hábitos podem avançar em paralelo depois dele. O histórico usa os registros de hábitos. A avaliação é opcional e independe dos desafios.

Ao planejar, aplique a [constituição](../.specify/memory/constitution.md) e o [guia da Business Layer](../docs/arquitetura-business.md). Para cada operação do portal, identifique a alteração no contrato OpenAPI do BFF web com GoWrench e o caso de uso responsável. Os contratos detalhados pertencem ao plano.
