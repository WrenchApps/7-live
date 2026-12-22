# Verificação
Na raiz, execute `docker compose up --build -d`. Abra [Histórico](http://localhost:5173/#historico) com uma conta de teste. Crie hábitos em Hoje, registre uma conclusão e consulte a data. Troque período, selecione um dia e filtre um pilar. Confirme que a sequência não muda com o filtro. Corrija a conclusão em Hoje e volte ao histórico.

Execute `docker compose run --rm test-habits` e `docker compose run --build --rm e2e`. As datas dos testes de domínio e de integração são controladas, sem alterar o relógio do sistema.

## Resultados locais
Os testes Go com PostgreSQL e go vet passaram. Os cenários cobrem 3/6 (50%), aumento de 25 pontos percentuais, virada do ano, fevereiro bissexto, isolamento por conta e sequência de 2 para 3 e de volta para 2 dias. Os seis cenários Playwright passaram no Chromium. Os testes usam um navegador por vez e um intervalo de 80 ms entre ações para respeitar o limite por IP do portal.
