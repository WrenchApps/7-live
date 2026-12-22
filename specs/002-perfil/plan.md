# Plano 002 — Perfil e preferências

## Resumo
Entregar uma área privada editável depois do login, com nome e dados opcionais. Persistir as preferências pessoais sem disparar notificações.

## Contexto técnico
Portal React/TypeScript e Tailwind, BFF GoWrench da spec 001, módulo Go de identidade e PostgreSQL. Contrato em [OpenAPI](contracts/openapi.yaml).

## Constitution Check
Antes e após o desenho, a solução reutiliza a sessão, dispensa novos serviços de negócio e mantém as validações no domínio. A consulta e a gravação têm handlers separados. Apenas o titular pode acessar seus dados. Usar dados fictícios nos testes e validar isolamento.

## Estrutura
- web/src/Profile.tsx e web/src/profile.css para edição e retorno de erros.
- backend/business/identity/internal para domínio, casos de uso, controle HTTP e persistência.
- web/default.conf permite a rota no proxy existente.
- [Pesquisa](research.md), [dados](data-model.md) e [validação](quickstart.md).

## Complexidade
Sem exceções. Não há cadastro de igrejas, criação de hábitos, questionário ou Android nesta entrega.
