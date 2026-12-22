# Especificação funcional — Desafios individuais

**Identificador** `006-desafios-individuais` · **Criada em** 2026-12-21 · **Estado** Rascunho · **Entrega** Fase 2

Quero assumir um compromisso por tempo definido e acompanhar meu avanço sem repetir lançamentos.

## Cenários de uso e testes

### História 1 — Começar um desafio (P1)

Quero conhecer as condições antes de participar.

**Teste independente.** Escolher hidratação com um hábito de água já ativo.

1. Dado um hábito compatível, quando confirmo adesão em 10 de maio, então vejo o período de 10 a 16 de maio e uma medalha de participação.
2. Dado nenhum hábito do pilar, quando seleciono o desafio, então recebo opção de criar um hábito antes de aderir.

### História 2 — Acompanhar e concluir (P2)

Quero aproveitar meus registros diários e receber um resultado final.

**Teste independente.** Simular sete datas com o hábito escolhido.

1. Dado seis dias cumpridos, quando completo o sétimo, então vejo 7 de 7 aguardando fechamento.
2. Dado sete dias cumpridos, quando termina o último dia, então recebo uma única medalha de conclusão.
3. Dado uma data sem conclusão, quando o período termina, então vejo 6 de 7 e mantenho apenas a medalha de participação.

### Casos de borda

- Repetir adesão durante uma participação ativa deve abrir a mesma participação. Corrigir hoje antes do fechamento pode reduzir o total.
- Arquivar o hábito mantém os dias cumpridos. Datas sem meta não contam como sucesso e não prorrogam o prazo.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Mostrar pilar, duração, condição de conclusão, hábito escolhido, datas, progresso, situação e medalhas. Exibir a possibilidade de desistir com confirmação.
- **FR-002** Backend · BFF web — Apresentar catálogo e participações do titular. Recusar vinculação de hábito de outra pessoa ou pilar.
- **FR-003** Backend · domínio — Iniciar na data local da adesão. Contar no máximo uma conclusão por dia segundo a meta vigente do hábito vinculado, incluindo o registro anterior à adesão no mesmo dia.
- **FR-004** Backend · domínio — Encerrar após o último dia. Conceder a medalha de conclusão uma vez se todos os dias forem cumpridos. Desistência encerra a participação, preserva a medalha de participação e impede a de conclusão.

### Entidades principais

- Desafio — título, pilar, duração e condição.
- Participação — titular, hábito escolhido, período, dias cumpridos e situação.
- Medalha — reconhecimento por participação ou conclusão.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** Sete registros em datas distintas podem concluir o desafio de hidratação sem nenhum lançamento adicional.
- **SC-002** Dez registros no mesmo dia valem no máximo um dia.
- **SC-003** Nos testes de desistência ou de dia perdido, nenhuma medalha de conclusão é entregue.

## Premissas e dependências

Requer [hábitos](../003-habitos/spec.md). O catálogo inicial proposto contém hidratação (água, 7 dias), caminhada (exercício físico, 21), alimentação (30) e reflexão (confiança em Deus, 40). Cada pessoa escolhe um hábito correspondente. A medalha é privada e simbólica.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.
