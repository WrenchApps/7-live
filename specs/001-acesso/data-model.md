# Modelo
Conta privada: identificador, e-mail normalizado único e credencial derivada com sal próprio. Sem dados de perfil. A tentativa duplicada não altera a conta.
Sessão: resumo único do segredo, conta obrigatória, criação e expiração. Uma conta admite várias sessões. A leitura exige prazo vigente. A saída remove a sessão atual. Registros expirados podem ser removidos na próxima entrada.
