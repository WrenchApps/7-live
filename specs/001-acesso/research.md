# Decisões da entrega
- GoWrench em modo proxy com encaminhamento explícito de Cookie e Set-Cookie. Evita duplicar o serviço de identidade.
- Sessão opaca revogável em vez de token autocontido. Guardar somente o resumo do identificador aleatório. Prazo absoluto de uma hora, sem renovação automática.
- Senha de 15 a 128 caracteres, com espaços permitidos. Usar Argon2id com sal aleatório. O cadastro responde da mesma forma em duplicidade e sucesso.
- A unicidade é garantida no banco para cobrir corridas entre requisições. A interface usa mensagens genéricas em falhas de autenticação.
