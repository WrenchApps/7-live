# Especificação funcional — Histórico e evolução

**Identificador** `004-historico` · **Criada em** 2026-12-21 · **Estado** Implementada e validada localmente · **Entrega** MVP

Quero entender minha constância ao longo das semanas e dos meses, inclusive por pilar.

## Cenários de uso e testes

### História 1 — Consultar o calendário (P1)

Quero distinguir falta de registro de um dia sem metas.

**Teste independente.** Montar uma semana com metas em apenas três dias.

1. Dado três dias com duas metas cada e resultados de duas, uma e zero conclusões, quando abro a semana encerrada, então vejo 3 de 6 (50%) e quatro dias sem metas.
2. Dado um dia com uma conclusão de duas, quando seleciono a data, então vejo o alvo e o resultado de cada hábito vigente.

### História 2 — Comparar períodos e pilares (P2)

Quero identificar onde minha rotina mudou.

**Teste independente.** Comparar dois meses completos com metas de água.

1. Dado 75% de cumprimento em maio e 50% em abril, quando filtro água em maio, então vejo aumento de 25 pontos percentuais.
2. Dado nenhuma meta no período anterior, quando consulto a comparação, então vejo ausência de base em vez de variação numérica.

### História 3 — Ver a sequência atual (P3)

Um dia ainda em curso não deve quebrar a sequência antes da hora.

**Teste independente.** Simular dois dias completos seguidos de hoje em andamento.

1. Dado dois dias anteriores completos, quando ainda não concluí hoje, então vejo dois dias consecutivos.
2. Dado os mesmos dois dias, quando completo todas as metas de hoje, então a sequência passa a três.

### Casos de borda

- Período em curso inclui hoje, sinalizado como parcial. Comparar até o mesmo número de dias do período anterior, limitado à duração dele.
- Sem metas no intervalo, mostrar estado vazio. Uma data passada sem metas interrompe a sequência, mas não reduz o percentual.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Oferecer navegação semanal e mensal, calendário com rótulos de texto, detalhe diário e filtro por pilar. Exibir a sequência geral separada dos filtros.
- **FR-002** Backend · BFF web — Retornar somente dados do titular, incluindo intervalo, comparação e sequência. Distinguir erro de consulta de ausência de dados e permitir nova tentativa.
- **FR-003** Backend · domínio — Somar conclusões e metas vigentes por data e pilar até hoje. Dividir as somas e comparar percentuais exibidos em pontos percentuais. Datas futuras não entram.
- **FR-004** Backend · domínio — Contar dias consecutivos com todas as metas cumpridas e ao menos uma meta, terminando hoje se completo ou ontem nos demais casos. Recalcular após correções.

### Entidades principais

- Período — intervalo de datas e filtro opcional.
- Resumo — metas previstas, cumpridas, percentual, diferença e sequência geral derivados dos registros.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** O calendário de teste apresenta exatamente 3/6 e 50%.
- **SC-002** As comparações de 75% e 50% exibem +25 pontos percentuais.
- **SC-003** Desfazer a última conclusão de hoje no cenário de três dias restaura a sequência de dois.

## Premissas e dependências

Requer [hábitos](../003-habitos/spec.md) e suas regras de data e arredondamento. Semana de segunda a domingo e mês civil. A consulta não permite editar o passado.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.
