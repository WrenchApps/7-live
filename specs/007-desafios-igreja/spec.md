# Especificação funcional — Desafios coletivos por igreja

**Identificador** `007-desafios-igreja` · **Criada em** 2026-12-21 · **Estado** Rascunho · **Entrega** Fase 3

Como organizador, quero convidar minha comunidade para um desafio. Como participante, quero acompanhar meu progresso em privado.

## Cenários de uso e testes

### História 1 — Publicar um desafio (P1)

A igreja precisa divulgar uma atividade com prazo comum.

**Teste independente.** Usar um organizador autorizado para uma igreja fictícia.

1. Dado um modelo de sete dias, quando publico para 10 de maio futuro, então recebo convite com nome da igreja, regras e período de 10 a 16 de maio.
2. Dado uma conta sem autorização, quando tento publicar para outra igreja, então a operação é recusada e nenhum convite é gerado.

### História 2 — Aderir voluntariamente (P2)

Cada pessoa decide se quer participar, independentemente do perfil.

**Teste independente.** Abrir o convite com uma conta sem igreja cadastrada.

1. Dado convite válido antes do início, quando escolho um hábito compatível e confirmo, então vejo minha inscrição e as datas comuns.
2. Dado inscrição confirmada, quando desisto antes do início, então saio da atividade sem perder meus hábitos pessoais.

### História 3 — Acompanhar sem expor participantes (P3)

O organizador precisa acompanhar adesões sem consultar a rotina pessoal.

**Teste independente.** Inscrever duas contas e registrar um hábito em apenas uma.

1. Dado duas inscrições ativas, quando o organizador consulta a atividade, então vê duas adesões e nenhuma lista nominal, meta ou frequência.
2. Dado uma meta cumprida apenas pela primeira conta, quando cada pessoa abre a atividade no primeiro dia, então somente a primeira vê um dia cumprido.

### Casos de borda

- Convite inválido ou início já alcançado bloqueia novas inscrições. Reabrir o convite com inscrição existente mostra a participação sem duplicá-la.
- Desistência durante o desafio interrompe a contagem e remove a adesão do total ativo. Ao encerrar, o organizador vê o total final sem desistentes.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Oferecer publicação ao organizador e exibir igreja, pilar, datas, fuso, convite e total de adesões. Mostrar ao participante as regras de privacidade antes de confirmar e permitir saída.
- **FR-002** Backend · BFF web — Verificar permissão por igreja em toda publicação e consulta administrativa. Entregar progresso e medalhas apenas ao próprio participante, inclusive quando o organizador também participa.
- **FR-003** Backend · domínio — Exigir data futura e adotar o fuso da igreja para abrir e fechar inscrições. Usar as datas de calendário publicadas para selecionar os registros locais de cada participante.
- **FR-004** Backend · domínio — Aceitar no máximo uma inscrição por conta e campanha. Nunca inscrever pelo perfil. Conceder participação no início a inscritos ativos e concluir após o último dia local de cada participante conforme a regra individual.

### Entidades principais

- Campanha — igreja promotora, organizador autorizado, modelo, datas, fuso e convite.
- Inscrição privada — participante, campanha, hábito e situação. O total conta inscrições sem desistência.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** Duas adesões e uma desistência deixam uma adesão no resumo.
- **SC-002** Em todos os testes com organizador ou outro participante, nenhum registro individual de terceiros fica visível.
- **SC-003** Nenhum dos convites inválidos, repetidos ou fora do prazo cria uma inscrição adicional.

## Premissas e dependências

Reutiliza o catálogo e as regras de contagem e medalhas de [desafios individuais](../006-desafios-individuais/spec.md). Pressupõe organizadores previamente autorizados por igreja. A concessão desse papel, rankings e relatórios de saúde ficam fora do escopo. O convite pode ser encaminhado e não comprova vínculo religioso.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.
