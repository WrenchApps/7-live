# Especificação funcional — Hábitos e metas diárias

**Identificador** `003-habitos` · **Criada em** 2026-12-21 · **Estado** Implementada e validada localmente · **Entrega** MVP

Quero escolher hábitos e conferir em uma única tela o que já consegui cumprir hoje.

## Cenários de uso e testes

### História 1 — Definir uma meta (P1)

Uma meta pessoal torna possível acompanhar o dia desde o primeiro acesso.

**Teste independente.** Criar uma meta de oito copos e outra de oração.

1. Dado uma lista vazia, quando abro Hoje, então vejo uma ação para criar meu primeiro hábito.
2. Dado um hábito novo, quando informo nome, pilar e meta de oito copos, então vejo zero de oito e a opção de registrar o total.

### História 2 — Registrar e corrigir o dia (P2)

Quero corrigir um engano sem somar o mesmo registro duas vezes.

**Teste independente.** Usar duas metas ativas e alternar uma conclusão.

1. Dado água em cinco de oito e oração concluída, quando consulto Hoje, então vejo 50% das metas cumpridas.
2. Dado as mesmas duas metas, quando salvo oito copos duas vezes, então vejo oito copos e 100%.
3. Dado duas metas cumpridas, quando desmarco oração, então o total volta a 50% e persiste ao reabrir.

### História 3 — Ajustar a rotina (P3)

Mudanças futuras devem preservar o que já fiz.

**Teste independente.** Editar uma meta e avançar a data.

1. Dado uma meta de oito cumprida hoje, quando altero a meta para dez, então hoje permanece cumprida e amanhã começa em zero de dez.
2. Dado um hábito ativo, quando arquivo o hábito, então ele sai da lista amanhã e permanece no histórico.

### Casos de borda

- Recusar metas não positivas, valores negativos e datas diferentes de hoje. Aceitar total acima da meta sem ultrapassar 100% de conclusão.
- Na virada do dia, recusar envio de tela desatualizada e solicitar atualização. Sem metas, mostrar lista vazia, sem percentual.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Oferecer nome, um dos oito pilares, conclusão sim/não ou quantidade inteira com unidade (copos, minutos ou porções). Permitir salvar o total, corrigir, editar a meta e arquivar.
- **FR-002** Portal web — Mostrar totais por hábito, resumo do dia e sequência definida em [histórico](../004-historico/spec.md) quando disponível. Sinalizar falhas sem confirmar gravação.
- **FR-003** Backend · BFF web — Reunir metas e totais da data para o titular da sessão. Recusar leitura ou escrita de hábitos alheios.
- **FR-004** Backend · domínio — Criar metas válidas a partir de hoje. Alterações de alvo e arquivamento valem no dia seguinte. Preservar pilar, unidade e metas anteriores.
- **FR-005** Backend · domínio — Manter um total por hábito e dia. Substituir o valor na correção. Considerar cumprida a ação marcada ou a quantidade que alcança o alvo.
- **FR-006** Backend · domínio — Calcular o percentual de metas ativas cumpridas, com arredondamento ao inteiro mais próximo, meio ponto para cima.

### Entidades principais

- Hábito — titular, nome, pilar, tipo e unidade.
- Meta — alvo e intervalo de vigência.
- Registro diário — hábito, data local e total ou marcação.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** O cenário de duas metas reproduz 50%, 100% e 50% nessa ordem.
- **SC-002** Repetir o mesmo envio dez vezes produz um único total diário.
- **SC-003** Em todas as trocas de meta testadas, datas anteriores mantêm seu resultado.

## Premissas e dependências

Requer [acesso](../001-acesso/spec.md). O dia segue o fuso informado pelo navegador e conserva a data original do registro. O usuário define suas metas. Não há recomendações clínicas, sensores ou lançamentos retroativos.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.
