# Especificação funcional — Avaliação inicial dos oito pilares

**Identificador** `005-avaliacao` · **Criada em** 2026-12-21 · **Estado** Rascunho · **Entrega** Fase 2

Quero refletir sobre meus hábitos e escolher onde começar, sem receber diagnóstico ou julgamento.

## Cenários de uso e testes

### História 1 — Responder no meu ritmo (P1)

Cada pessoa escolhe quais aspectos da rotina deseja registrar.

**Teste independente.** Usar uma conta nova e responder só ao primeiro item.

1. Dado uma conta sem avaliação, quando escolho pular tudo, então posso continuar usando o portal sem salvar respostas.
2. Dado uma resposta e sete itens pulados, quando concluo, então vejo um pilar respondido e sete sem resposta.

### História 2 — Rever meu panorama (P2)

Quero identificar um hábito menos frequente e poder mudar minhas respostas.

**Teste independente.** Salvar dois valores diferentes e abrir novamente.

1. Dado água em cinco dias e caminhada em dois, quando concluo, então vejo exercício físico antes de água na lista por frequência crescente.
2. Dado uma avaliação salva, quando substituo dois por seis e confirmo, então ao reabrir vejo água antes de exercício físico e somente a avaliação mais recente.

### Casos de borda

- Recusar números fracionários ou fora de zero a sete. Diferenciar zero de item pulado. Em empate, manter a ordem do questionário.
- Cancelar edição preserva o último resultado. Sem nenhuma resposta, não substituir uma avaliação existente.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Perguntar em quantos dos últimos sete dias completos a pessoa praticou cada ação. Permitir voltar, pular, revisar e confirmar.
- **FR-002** Portal web — Apresentar oito itens nesta ordem — alimentação (comer frutas), água (seguir a própria rotina de hidratação), luz solar (passar tempo à luz do dia), exercício físico (praticar atividade física), ar puro (frequentar ambiente ao ar livre), descanso (sentir-se descansado ao acordar), temperança (praticar moderação em um hábito escolhido) e confiança em Deus (reservar tempo para oração ou reflexão).
- **FR-003** Portal web — Mostrar as frequências em dias, separar itens sem resposta e convidar à reflexão sem classificar a saúde ou a fé.
- **FR-004** Backend · BFF web — Restringir leitura e alteração ao titular. Não disponibilizar respostas a líderes, igrejas ou participantes de desafios.
- **FR-005** Backend · domínio — Validar uma resposta opcional por pilar. Substituir o conjunto anterior somente na confirmação válida. Ordenar itens respondidos por frequência crescente.

### Entidades principais

- Avaliação privada — titular, data de conclusão e respostas da última reflexão.
- Resposta — pilar e número de dias, usado apenas no panorama pessoal.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** Todas as oito perguntas podem ser puladas sem bloquear o portal.
- **SC-002** Com uma resposta igual a zero e sete omissões, o panorama mostra exatamente um valor numérico de frequência.
- **SC-003** Nenhum cenário de avaliação produz classificação clínica ou exposição a outra conta.

## Premissas e dependências

Requer [acesso](../001-acesso/spec.md). É opcional e independente do perfil. O panorama descreve respostas pessoais. Não há pontuação clínica, ranking, prescrição nem criação automática de metas.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.
