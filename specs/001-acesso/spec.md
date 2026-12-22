# Especificação funcional — Cadastro e autenticação

**Identificador** `001-acesso` · **Criada em** 2026-12-21 · **Estado** Implementada e validada localmente · **Entrega** MVP

Quero criar uma conta e voltar ao meu espaço privado em outro momento.

## Cenários de uso e testes

### História 1 — Criar minha conta (P1)

O cadastro abre o acesso sem exigir informações sobre saúde ou religião.

**Teste independente.** Usar um endereço fictício novo e depois tentar cadastrá-lo novamente.

1. Dado um endereço disponível, quando informo e-mail válido e confirmo a mesma senha, então recebo confirmação do cadastro e posso entrar.
2. Dado uma conta existente, quando repito o cadastro com espaços externos ou letras maiúsculas no e-mail, então a conta original permanece intacta e vejo orientação para entrar sem confirmação de existência.

### História 2 — Entrar e sair (P2)

Preciso poder encerrar o acesso em um computador compartilhado.

**Teste independente.** Com uma conta existente, entrar, sair e voltar pelo navegador.

1. Dado um cadastro válido, quando entro com a senha correta, então vejo meu espaço pessoal.
2. Dado uma sessão encerrada, quando volto à página privada, então vejo a tela de entrada sem conteúdo pessoal.
3. Dado uma senha incorreta, quando tento entrar, então vejo o mesmo aviso de credenciais inválidas usado para endereço desconhecido.

### Casos de borda

- E-mail malformado ou senhas divergentes impedem o envio e mostram o campo a corrigir.
- Se a sessão expirar, qualquer nova operação privada exige nova entrada e não altera dados.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Oferecer cadastro, entrada e saída por teclado, com campos identificados e mensagens junto aos erros.
- **FR-002** Portal web — Ocultar conteúdo privado após saída ou expiração.
- **FR-003** Backend · BFF web — Aceitar cadastro e entrada sem sessão. Para operações privadas, identificar a conta pela sessão e rejeitar acessos sem sessão válida. Nunca devolver senhas.
- **FR-004** Backend · domínio — Manter um cadastro por endereço após remover espaços externos e ignorar diferenças de caixa, inclusive em envios simultâneos.
- **FR-005** Backend · domínio — Validar as credenciais e invalidar a sessão atual na saída.

### Entidades principais

- Conta — identidade única, e-mail e credencial privada.
- Sessão — acesso temporário de uma conta, com início e encerramento.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** Em dez tentativas repetidas com variações do mesmo e-mail, existe exatamente uma conta.
- **SC-002** Em todos os testes de saída ou expiração, nenhuma página privada exibe dados ao voltar.

## Premissas e dependências

Primeira entrega, sem dependência de perfil. Adotamos e-mail e senha como hipótese inicial. Acesso social, recuperação de senha e confirmação por e-mail ficam fora desta versão.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.
