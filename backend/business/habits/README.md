# Hábitos

Aplicação interna do 7 Lives para a tela Hoje. A conta é obtida pela sessão vigente no PostgreSQL. O servidor calcula a data no fuso informado pelo navegador e recusa escritas de telas desatualizadas. Quantidades representam o total diário. A edição da meta e o arquivamento têm efeito no dia seguinte.

Consulte o [contrato do BFF](../../../specs/003-habitos/contracts/openapi.yaml) e o [roteiro de validação](../../../specs/003-habitos/quickstart.md).

O [histórico](../../../specs/004-historico/contracts/openapi.yaml) usa o alvo vigente em cada data. O percentual considera todas as metas do período, inclusive as que ficaram sem registro. Uma data sem meta não entra no denominador. A sequência atual sempre considera todos os pilares.
